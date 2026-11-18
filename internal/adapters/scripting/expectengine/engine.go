// Package expectengine loads Vitest's assertion engine (@vitest/expect on chai) into a script
// VM, so Tapa.expect behaves like the expect() people already know from Jest and Vitest:
// the same matchers, readable messages and diffs, asymmetric matchers and promise helpers.
//
// The bundle is compiled once per process; each script run only pays for running it (a few
// milliseconds). Two matchers are answered by the host so they stay safe: toMatch with a
// RegExp (linear-time engine) and toMatchSchema.
package expectengine

import (
	_ "embed"
	"errors"
	"fmt"
	"sync"

	"github.com/dop251/goja"
)

//go:embed bundle.js
var source string

var (
	compileOnce sync.Once
	program     *goja.Program
	compileErr  error
)

func compiled() (*goja.Program, error) {
	compileOnce.Do(func() {
		program, compileErr = goja.Compile("expect-engine.js", source, false)
	})

	return program, compileErr
}

// Host supplies the matchers the engine delegates to Go.
type Host struct {
	// RegexTest reports whether text matches the pattern (JavaScript source and flags) using a
	// linear-time engine.
	RegexTest func(pattern, flags, text string) (bool, error)
	// SchemaProblems validates value against a JSON Schema and lists what does not match.
	SchemaProblems func(value any, schema map[string]any) []string
}

// Engine is the assertion engine installed in one VM.
type Engine struct {
	vm       *goja.Runtime
	expect   goja.Value
	describe goja.Callable
}

// Failure is a failed assertion in plain text.
type Failure struct {
	Name     string
	Message  string
	Expected string
	Actual   string
	Diff     string
}

// Install runs the bundle on vm and returns the engine. The expect function is also available to
// scripts as Engine.Expect().
func Install(vm *goja.Runtime, host Host) (*Engine, error) {
	prog, err := compiled()
	if err != nil {
		return nil, fmt.Errorf("assertion engine failed to compile: %w", err)
	}

	_ = vm.Set("__hostRegexTest", func(call goja.FunctionCall) goja.Value {
		ok, err := host.RegexTest(call.Argument(0).String(), call.Argument(1).String(), call.Argument(2).String())
		if err != nil {
			panic(vm.NewTypeError(err.Error()))
		}

		return vm.ToValue(ok)
	})

	_ = vm.Set("__hostSchemaProblems", func(call goja.FunctionCall) goja.Value {
		schema, _ := call.Argument(1).Export().(map[string]any)
		if schema == nil {
			panic(vm.NewTypeError("toMatchSchema needs a schema object"))
		}

		problems := host.SchemaProblems(call.Argument(0).Export(), schema)
		items := make([]any, len(problems))
		for i, p := range problems {
			items[i] = p
		}

		return vm.NewArray(items...)
	})

	if _, err := vm.RunProgram(prog); err != nil {
		return nil, fmt.Errorf("assertion engine failed to start: %w", err)
	}

	expect := vm.Get("__tapaExpect")
	describe, ok := goja.AssertFunction(vm.Get("__describeFailure"))

	if expect == nil || goja.IsUndefined(expect) || !ok {
		return nil, errors.New("assertion engine did not define expect")
	}

	// The globals were only a hand-over; scripts reach the engine through Tapa.expect.
	for _, name := range []string{"__tapaExpect", "__describeFailure"} {
		_ = vm.GlobalObject().Delete(name)
	}

	return &Engine{vm: vm, expect: expect, describe: describe}, nil
}

// Expect returns the expect function to expose to scripts.
func (e *Engine) Expect() goja.Value { return e.expect }

// Describe turns a value thrown by a failed assertion (or any error) into plain text.
func (e *Engine) Describe(thrown goja.Value) Failure {
	out, err := e.describe(goja.Undefined(), thrown)
	if err != nil {
		return Failure{Message: thrown.String()}
	}

	obj := out.ToObject(e.vm)
	str := func(name string) string {
		v := obj.Get(name)
		if v == nil || goja.IsUndefined(v) {
			return ""
		}

		return v.String()
	}

	return Failure{
		Name:     str("name"),
		Message:  str("message"),
		Expected: str("expected"),
		Actual:   str("actual"),
		Diff:     str("diff"),
	}
}
