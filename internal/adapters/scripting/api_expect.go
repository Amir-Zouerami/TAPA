package scripting

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/dop251/goja"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting/expectengine"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

const maxDisplayChars = 200

// display renders a value for an assertion message, bounded so a huge response cannot flood the log.
func display(v any) string {
	var text string

	switch x := v.(type) {
	case string:
		text = strconv.Quote(x)
	default:
		raw, err := json.Marshal(x)
		if err != nil {
			text = fmt.Sprint(x)
		} else {
			text = string(raw)
		}
	}

	if len(text) > maxDisplayChars {
		return text[:maxDisplayChars] + "…"
	}

	return text
}

// compileJSPattern turns a JavaScript RegExp (its source and flags) into a Go regular expression.
// Go's RE2 engine runs the match, so a hostile pattern can never cause catastrophic backtracking;
// the price is that look-ahead and back-references are not supported and are reported as errors.
func compileJSPattern(source, flags string) (*regexp.Regexp, error) {
	prefix := ""

	for _, f := range flags {
		if strings.ContainsRune("ims", f) {
			prefix += string(f)
		}
	}

	pattern := source
	if prefix != "" {
		pattern = "(?" + prefix + ")" + pattern
	}

	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("this pattern is not supported by the safe regex engine (no look-ahead or back-references): %w", err)
	}

	return re, nil
}

// maxReportChars bounds every text stored in a test result so one huge response cannot bloat history.
const maxReportChars = 4000

func clip(text string) string {
	runes := []rune(text)
	if len(runes) <= maxReportChars {
		return text
	}

	return string(runes[:maxReportChars]) + "…"
}

// testReporter records Tapa.test results, including tests that return a promise.
type testReporter struct {
	vm           *goja.Runtime
	engine       *expectengine.Engine
	assertions   *[]domain.AssertionResult
	pending      map[int]struct{}
	activeIdx    int
	softFailures map[int][]goja.Value
}

func (t *testReporter) recordSoftFailure(thrown goja.Value) {
	if t.activeIdx >= 0 {
		t.softFailures[t.activeIdx] = append(t.softFailures[t.activeIdx], thrown)
		return
	}

	// Inside an async test callback after an await, activeIdx is -1; if exactly one test is
	// pending, attribute the soft failure to it instead of dropping it silently.
	if len(t.pending) == 1 {
		for idx := range t.pending {
			t.softFailures[idx] = append(t.softFailures[idx], thrown)
			return
		}
	}

	panic(t.vm.NewGoError(errors.New("expect.soft failed outside an active test: " + thrown.String())))
}

func (t *testReporter) pass(idx int) {
	delete(t.pending, idx)
	if errs := t.softFailures[idx]; len(errs) > 0 {
		delete(t.softFailures, idx)
		if len(errs) == 1 {
			t.fail(idx, errs[0])
			return
		}
		parts := make([]string, 0, len(errs))
		for _, e := range errs {
			parts = append(parts, e.String())
		}
		t.failText(idx, clip(fmt.Sprintf("%d soft assertions failed:\n- %s", len(errs), strings.Join(parts, "\n- "))))
		return
	}

	(*t.assertions)[idx].Passed = true
	(*t.assertions)[idx].Error = ""
}

func (t *testReporter) fail(idx int, thrown goja.Value) {
	delete(t.pending, idx)

	f := expectengine.Failure{Message: thrown.String()}
	if t.engine != nil {
		f = t.engine.Describe(thrown)
	}

	msg := f.Message
	if f.Name != "" && f.Name != "AssertionError" && f.Name != "Error" {
		msg = f.Name + ": " + msg
	}

	r := &(*t.assertions)[idx]
	r.Passed = false
	r.Error = clip(msg)
	r.Expected = clip(f.Expected)
	r.Actual = clip(f.Actual)
	r.Diff = clip(f.Diff)
}

func (t *testReporter) failText(idx int, text string) {
	delete(t.pending, idx)

	r := &(*t.assertions)[idx]
	r.Passed = false
	r.Error = text
}

// thenable returns the object's then function when v looks like a promise.
func thenable(v goja.Value) (*goja.Object, goja.Callable) {
	obj, ok := v.(*goja.Object)
	if !ok {
		return nil, nil
	}

	then, ok := goja.AssertFunction(obj.Get("then"))
	if !ok {
		return nil, nil
	}

	return obj, then
}

// installSoftAndPoll attaches Tapa.expect.soft and Tapa.expect.poll on top of the bundled expect.
func installSoftAndPoll(vm *goja.Runtime, expectVal goja.Value, rep *testReporter) error {
	obj, ok := expectVal.(*goja.Object)
	if !ok {
		return errors.New("expect is not an object")
	}

	recordSoft := vm.ToValue(func(call goja.FunctionCall) goja.Value {
		rep.recordSoftFailure(call.Argument(0))
		return goja.Undefined()
	})

	const helperJS = `(function(expect, recordSoft) {
		function wrapSoft(target) {
			return new Proxy(target, {
				get(t, prop, receiver) {
					const val = Reflect.get(t, prop, receiver);
					if (typeof val === 'function') {
						return function(...args) {
							try {
								const out = val.apply(t, args);
								return out === t ? wrapSoft(out) : out;
							} catch (err) {
								recordSoft(err);
								return undefined;
							}
						};
					}
					if (val && typeof val === 'object') {
						return wrapSoft(val);
					}
					return val;
				}
			});
		}

		expect.soft = function(value, message) {
			return wrapSoft(expect(value, message));
		};

		expect.poll = function(fn, options) {
			const maxAttempts = Math.min(Math.max(Number(options && options.attempts) || 10, 1), 100);
			const timeoutMs = options && options.timeout ? Math.min(Math.max(Number(options.timeout), 1), 5000) : 0;
			function makePollChain(modifiers) {
				return new Proxy({}, {
					get(_t, prop) {
						if (prop === 'not' || prop === 'resolves' || prop === 'rejects') {
							return makePollChain(modifiers.concat(prop));
						}
						return function(...args) {
							const deadline = timeoutMs > 0 ? Date.now() + timeoutMs : 0;
							let lastErr;
							for (let i = 0; i < maxAttempts; i++) {
								try {
									let target = expect(fn());
									for (const mod of modifiers) target = target[mod];
									target[prop](...args);
									return Promise.resolve();
								} catch (err) {
									lastErr = err;
									if (deadline > 0 && Date.now() >= deadline) {
										break;
									}
								}
							}
							return Promise.reject(lastErr);
						};
					}
				});
			}
			return makePollChain([]);
		};
	})`

	val, err := vm.RunString(helperJS)
	if err != nil {
		return fmt.Errorf("install expect.soft/poll: %w", err)
	}
	fn, ok := goja.AssertFunction(val)
	if !ok {
		return errors.New("install expect.soft/poll: helper is not callable")
	}
	if _, err := fn(goja.Undefined(), obj, recordSoft); err != nil {
		return fmt.Errorf("install expect.soft/poll: %w", err)
	}

	return nil
}

// bindTestAPI adds Tapa.test and Tapa.expect. The returned function must run after the script
// (and the promise jobs it queued) finished; it marks tests that never completed as failed.
func bindTestAPI(vm *goja.Runtime, tapaObj *goja.Object, assertions *[]domain.AssertionResult) (finish func()) {
	rep := &testReporter{
		vm:           vm,
		assertions:   assertions,
		pending:      map[int]struct{}{},
		activeIdx:    -1,
		softFailures: map[int][]goja.Value{},
	}

	engine, err := expectengine.Install(vm, expectengine.Host{
		RegexTest: func(pattern, flags, text string) (bool, error) {
			re, err := compileJSPattern(pattern, flags)
			if err != nil {
				return false, err
			}

			return re.MatchString(text), nil
		},
		SchemaProblems: func(value any, schema map[string]any) []string {
			return validateSchema(value, schema, "$")
		},
	})
	if err != nil {
		// Never expected (the bundle is tested), but a broken engine must fail loudly in the
		// script rather than pass tests silently.
		_ = tapaObj.Set("expect", func(goja.FunctionCall) goja.Value {
			panic(vm.NewGoError(err))
		})
	} else {
		rep.engine = engine
		expectVal := engine.Expect()
		if installErr := installSoftAndPoll(vm, expectVal, rep); installErr != nil {
			_ = tapaObj.Set("expect", func(goja.FunctionCall) goja.Value {
				panic(vm.NewGoError(installErr))
			})
		} else {
			_ = tapaObj.Set("expect", expectVal)
		}
	}

	_ = tapaObj.Set("test", func(call goja.FunctionCall) goja.Value {
		name := call.Argument(0).String()
		*assertions = append(*assertions, domain.AssertionResult{Name: name})
		idx := len(*assertions) - 1

		fn, ok := goja.AssertFunction(call.Argument(1))
		if !ok {
			rep.failText(idx, "test callback must be a function")

			return goja.Undefined()
		}

		prevActive := rep.activeIdx
		rep.activeIdx = idx
		res, err := fn(goja.Undefined())
		rep.activeIdx = prevActive
		if err != nil {
			var interrupted *goja.InterruptedError
			if errors.As(err, &interrupted) {
				panic(err) // the script ran out of time; do not keep going
			}

			var exc *goja.Exception
			if errors.As(err, &exc) {
				rep.fail(idx, exc.Value())
			} else {
				rep.failText(idx, err.Error())
			}

			return goja.Undefined()
		}

		obj, then := thenable(res)
		if then == nil {
			rep.pass(idx)

			return goja.Undefined()
		}

		rep.pending[idx] = struct{}{}

		onOK := vm.ToValue(func(goja.FunctionCall) goja.Value {
			rep.pass(idx)

			return goja.Undefined()
		})
		onFail := vm.ToValue(func(c goja.FunctionCall) goja.Value {
			rep.fail(idx, c.Argument(0))

			return goja.Undefined()
		})

		if _, err := then(obj, onOK, onFail); err != nil {
			rep.failText(idx, err.Error())
		}

		return goja.Undefined()
	})

	return func() {
		for idx := range rep.pending {
			rep.failText(idx, "the test never finished: it waits for something that cannot complete here (only promises that settle right away are supported)")
		}
	}
}
