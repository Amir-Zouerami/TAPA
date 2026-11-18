// Package scripting runs user JavaScript (pre-request and post-response scripts) in a goja VM.
//
// # Sandbox model
//
// The VM exposes only console, Tapa.env, Tapa.request and Tapa.response: no require, fetch,
// file system or timers. On top of that every run is bounded:
//
//   - script size, console entry count and console bytes are capped;
//   - the JS call stack depth is capped (goja SetMaxCallStackSize);
//   - a wall-clock budget interrupts the VM between instructions;
//   - a watchdog interrupts the VM when process heap grows past a soft limit;
//   - String.prototype.repeat/padStart/padEnd refuse to build absurdly large strings;
//   - the VM runs in its own goroutine and the caller stops waiting after a hard deadline.
//
// Residual risk: goja checks interrupts only between VM instructions, so a single native call
// (a catastrophic-backtracking RegExp, a huge single allocation) cannot be stopped. When that
// happens the caller gets a timeout error and the VM goroutine is abandoned: it works on its own
// private copies of the inputs and never writes to shared state, so it cannot corrupt anything,
// but it keeps burning a CPU core (and memory) until the native call finishes. To keep a hostile
// script from stacking abandoned VMs, new runs are refused once maxAbandonedVMs are still running.
package scripting

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"runtime/metrics"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/dop251/goja"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting/faker"
	"github.com/Amir-Zouerami/TAPA/internal/domain"
	"github.com/Amir-Zouerami/TAPA/internal/ports"
)

// Limits bounds what a single script run may consume.
type Limits struct {
	MaxDuration     time.Duration // wall-clock budget before the VM is interrupted
	HardAbortGrace  time.Duration // extra time after the budget before the VM is abandoned
	MaxScriptBytes  int           // maximum script source length
	MaxLogEntries   int           // maximum console entries kept
	MaxLogBytes     int           // maximum total console bytes kept
	MaxCallStack    int           // maximum JS call depth
	MaxStringBytes  int           // largest string repeat/pad may build
	MaxArrayLength  int           // largest array a script may allocate or loop over natively
	MaxBufferBytes  int           // largest ArrayBuffer / typed array a script may allocate
	MaxHeapGrowthMB int           // soft process-heap growth limit while the script runs
}

// DefaultLimits returns the limits used by NewGojaRunner.
func DefaultLimits() Limits {
	return Limits{
		MaxDuration:     2 * time.Second,
		HardAbortGrace:  1 * time.Second,
		MaxScriptBytes:  256 * 1024,
		MaxLogEntries:   1000,
		MaxLogBytes:     256 * 1024,
		MaxCallStack:    1000,
		MaxStringBytes:  16 * 1024 * 1024,
		MaxArrayLength:  1_000_000,
		MaxBufferBytes:  32 * 1024 * 1024,
		MaxHeapGrowthMB: 512,
	}
}

// maxAbandonedVMs caps VMs that ignored their interrupt and are still running in the background.
const maxAbandonedVMs = 4

var abandonedVMs atomic.Int32

// GojaRunner executes pre-request and post-response JavaScript in an isolated goja VM.
type GojaRunner struct {
	limits Limits

	// exec performs requests made from scripts (Tapa.sendRequest); nil disables them.
	exec ports.RequestExecutor
}

// WithExecutor lets scripts send requests through exec (Tapa.sendRequest, pm.sendRequest).
func (r *GojaRunner) WithExecutor(exec ports.RequestExecutor) *GojaRunner {
	r.exec = exec

	return r
}

// NewGojaRunner creates a sandboxed JavaScript script runner with DefaultLimits.
func NewGojaRunner() *GojaRunner {
	faker.Install()

	return &GojaRunner{limits: DefaultLimits()}
}

// NewGojaRunnerWithLimits creates a runner with explicit limits (zero fields fall back to defaults).
func NewGojaRunnerWithLimits(l Limits) *GojaRunner {
	faker.Install()

	d := DefaultLimits()
	if l.MaxDuration > 0 {
		d.MaxDuration = l.MaxDuration
	}

	if l.HardAbortGrace > 0 {
		d.HardAbortGrace = l.HardAbortGrace
	}

	if l.MaxScriptBytes > 0 {
		d.MaxScriptBytes = l.MaxScriptBytes
	}

	if l.MaxLogEntries > 0 {
		d.MaxLogEntries = l.MaxLogEntries
	}

	if l.MaxLogBytes > 0 {
		d.MaxLogBytes = l.MaxLogBytes
	}

	if l.MaxCallStack > 0 {
		d.MaxCallStack = l.MaxCallStack
	}

	if l.MaxStringBytes > 0 {
		d.MaxStringBytes = l.MaxStringBytes
	}

	if l.MaxArrayLength > 0 {
		d.MaxArrayLength = l.MaxArrayLength
	}

	if l.MaxBufferBytes > 0 {
		d.MaxBufferBytes = l.MaxBufferBytes
	}

	if l.MaxHeapGrowthMB > 0 {
		d.MaxHeapGrowthMB = l.MaxHeapGrowthMB
	}

	return &GojaRunner{limits: d}
}

// consoleLog collects console output within the configured count and byte budget.
type consoleLog struct {
	entries   []string
	bytes     int
	maxEntry  int
	maxBytes  int
	truncated bool
}

func (c *consoleLog) add(line string) {
	if c.truncated {
		return
	}

	if len(c.entries) >= c.maxEntry || c.bytes+len(line) > c.maxBytes {
		c.truncated = true
		c.entries = append(c.entries, "[console output truncated]")
		return
	}

	c.entries = append(c.entries, line)
	c.bytes += len(line)
}

// runResult is what a sandboxed run hands back to its caller.
type runResult struct {
	err error
}

// RunPreRequest executes a pre-request script and returns any updated environment variables and console logs.
// Scripts that modify the request are handled by RunPreRequestScript; this keeps the original
// ScriptRunner contract for callers that only need the variables.
func (r *GojaRunner) RunPreRequest(
	ctx context.Context,
	script string,
	req domain.Request,
	env map[string]string,
) (map[string]string, []string, error) {
	res, err := r.RunPreRequestScript(ctx, script, req, env)

	return res.EnvUpdates, res.Logs, err
}

// RunPreRequestScript executes a pre-request script. Besides environment updates and logs it returns
// the request as the script left it (headers, URL, method, body and query parameters can be
// changed through Tapa.request), so scripts can sign or rewrite the outgoing request.
func (r *GojaRunner) RunPreRequestScript(
	ctx context.Context,
	script string,
	req domain.Request,
	env map[string]string,
) (ports.PreRequestResult, error) {
	unchanged := ports.PreRequestResult{Request: req}

	if strings.TrimSpace(script) == "" {
		return unchanged, nil
	}

	if err := r.checkScriptSize(script); err != nil {
		return unchanged, err
	}

	// Private copies: the VM goroutine may outlive this call if it has to be abandoned.
	var (
		envCopy    = copyEnv(env)
		state      = &requestState{req: cloneRequestForScript(req)}
		logs       = &consoleLog{maxEntry: r.limits.MaxLogEntries, maxBytes: r.limits.MaxLogBytes}
		envUpdates = make(map[string]string)
	)

	res, err := r.runSandboxed(ctx, func(vm *goja.Runtime) runResult {
		bindConsole(vm, logs)

		tapaObj := vm.NewObject()
		bindEnvAPI(vm, tapaObj, envCopy, envUpdates)
		bindRequestAPI(vm, tapaObj, state)
		bindCryptoAPI(vm, tapaObj)
		bindEncodingAPI(vm, tapaObj)
		bindFakerAPI(vm, tapaObj)
		bindLogAlias(vm, tapaObj)
		bindSendAPI(ctx, vm, tapaObj, r.exec)
		_ = vm.Set("Tapa", tapaObj)
		runPMPrelude(vm)

		_, runErr := vm.RunString(script)

		return runResult{err: runErr}
	})
	if err != nil {
		// The VM was abandoned; its private state is never read.
		return ports.PreRequestResult{Request: req, EnvUpdates: map[string]string{}}, err
	}

	result := ports.PreRequestResult{Request: state.req, EnvUpdates: envUpdates, Logs: logs.entries}
	if res.err != nil {
		// A failing script must not half-apply its edits to the request.
		result.Request = req
	}

	return result, res.err
}

// RunTestScript executes post-response assertions and returns logs, assertion results, and env updates.
func (r *GojaRunner) RunTestScript(
	ctx context.Context,
	script string,
	res domain.ExecutionResult,
	env map[string]string,
) domain.ScriptOutput {
	out := domain.ScriptOutput{
		ConsoleLogs: make([]string, 0),
		Assertions:  make([]domain.AssertionResult, 0),
		EnvUpdates:  make(map[string]string),
	}

	if strings.TrimSpace(script) == "" {
		return out
	}

	if err := r.checkScriptSize(script); err != nil {
		out.ScriptError = err.Error()
		return out
	}

	// Private copies of everything the VM goroutine reads or writes.
	envCopy := copyEnv(env)
	snap := snapshotResponse(res)

	var (
		logs       = &consoleLog{maxEntry: r.limits.MaxLogEntries, maxBytes: r.limits.MaxLogBytes}
		envUpdates = make(map[string]string)
		assertions = make([]domain.AssertionResult, 0)
	)

	run, err := r.runSandboxed(ctx, func(vm *goja.Runtime) runResult {
		bindConsole(vm, logs)
		tapaObj := vm.NewObject()
		bindEnvAPI(vm, tapaObj, envCopy, envUpdates)
		bindResponse(vm, tapaObj, snap)
		bindCryptoAPI(vm, tapaObj)
		bindEncodingAPI(vm, tapaObj)
		bindFakerAPI(vm, tapaObj)
		finishTests := bindTestAPI(vm, tapaObj, &assertions)
		bindLogAlias(vm, tapaObj)
		bindSendAPI(ctx, vm, tapaObj, r.exec)
		_ = vm.Set("Tapa", tapaObj)
		runPMPrelude(vm)

		_, runErr := vm.RunString(script)
		finishTests()

		return runResult{err: runErr}
	})
	if err != nil {
		out.ScriptError = err.Error()
		return out
	}

	out.ConsoleLogs = logs.entries
	out.Assertions = assertions
	out.EnvUpdates = envUpdates
	if run.err != nil {
		out.ScriptError = run.err.Error()
	}

	return out
}

func (r *GojaRunner) checkScriptSize(script string) error {
	if len(script) > r.limits.MaxScriptBytes {
		return fmt.Errorf("script is %d bytes; the limit is %d", len(script), r.limits.MaxScriptBytes)
	}

	return nil
}

// runSandboxed builds a limited VM and runs body on it in a separate goroutine. It returns when
// body finishes, or with an error when the hard deadline passes and the VM has to be abandoned.
func (r *GojaRunner) runSandboxed(ctx context.Context, body func(vm *goja.Runtime) runResult) (runResult, error) {
	if abandonedVMs.Load() >= maxAbandonedVMs {
		return runResult{}, errors.New("script engine is busy: earlier scripts are still running after a timeout")
	}

	vm := goja.New()
	vm.SetMaxCallStackSize(r.limits.MaxCallStack)
	installStringGuards(vm, r.limits.MaxStringBytes)
	installCollectionGuards(vm, r.limits.MaxArrayLength, r.limits.MaxBufferBytes)

	stopWatch := watchLimits(ctx, vm, r.limits)
	defer stopWatch()

	var abandoned atomic.Bool
	done := make(chan runResult, 1)

	go func() {
		res := body(vm)
		if abandoned.Load() {
			abandonedVMs.Add(-1)
			return
		}

		done <- res
	}()

	hard := time.NewTimer(r.limits.MaxDuration + r.limits.HardAbortGrace)
	defer hard.Stop()

	var ctxDone <-chan struct{} = ctx.Done()
	for {
		select {
		case res := <-done:
			return res, nil

		case <-ctxDone:
			// Caller cancelled: the AfterFunc interrupt is already firing; allow a short grace.
			ctxDone = nil
			hard.Reset(r.limits.HardAbortGrace)

		case <-hard.C:
			abandonedVMs.Add(1)
			abandoned.Store(true)

			// The goroutine may have finished between the timer firing and the flag being set.
			select {
			case res := <-done:
				abandonedVMs.Add(-1)
				return res, nil
			default:
			}

			return runResult{}, errors.New("script did not stop after its time limit and was abandoned (a native call such as a catastrophic regular expression cannot be interrupted)")
		}
	}
}

// watchLimits interrupts the VM on timeout, cancellation or heap growth. The returned func stops the watchers.
func watchLimits(ctx context.Context, vm *goja.Runtime, l Limits) func() {
	timer := time.AfterFunc(l.MaxDuration, func() {
		vm.Interrupt("script execution timed out")
	})
	stopCtx := context.AfterFunc(ctx, func() {
		vm.Interrupt("script cancelled")
	})

	stopHeap := make(chan struct{})
	go watchHeap(vm, int64(l.MaxHeapGrowthMB)<<20, stopHeap)

	return func() {
		timer.Stop()
		stopCtx()
		close(stopHeap)
	}
}

// watchHeap polls process heap usage and interrupts the VM when it has grown by more than limit
// bytes since the script started. It is a soft guard: the heap is process-wide, so unrelated
// allocations count too, and a single huge native allocation can still overshoot between polls.
func watchHeap(vm *goja.Runtime, limit int64, stop <-chan struct{}) {
	sample := []metrics.Sample{{Name: "/memory/classes/heap/objects:bytes"}}
	read := func() int64 {
		metrics.Read(sample)
		if sample[0].Value.Kind() != metrics.KindUint64 {
			return 0
		}

		return int64(sample[0].Value.Uint64())
	}

	baseline := read()
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if read()-baseline > limit {
				vm.Interrupt("script exceeded the memory limit")
				return
			}
		}
	}
}

// installStringGuards makes the String builders that can allocate gigabytes in one native call
// refuse sizes above maxBytes, since the interrupt cannot stop a single call.
func installStringGuards(vm *goja.Runtime, maxBytes int) {
	strProto := vm.Get("String").ToObject(vm).Get("prototype").ToObject(vm)

	if orig, ok := goja.AssertFunction(strProto.Get("repeat")); ok {
		_ = strProto.Set("repeat", func(call goja.FunctionCall) goja.Value {
			s := call.This.String()
			n := call.Argument(0).ToFloat()
			if !math.IsNaN(n) && n > 0 && float64(len(s))*n > float64(maxBytes) {
				panic(vm.NewTypeError("Invalid string length"))
			}

			v, err := orig(call.This, call.Arguments...)
			if err != nil {
				panic(err)
			}

			return v
		})
	}

	for _, name := range []string{"padStart", "padEnd"} {
		orig, ok := goja.AssertFunction(strProto.Get(name))
		if !ok {
			continue
		}

		_ = strProto.Set(name, func(call goja.FunctionCall) goja.Value {
			if n := call.Argument(0).ToFloat(); n > float64(maxBytes) {
				panic(vm.NewTypeError("Invalid string length"))
			}

			v, err := orig(call.This, call.Arguments...)
			if err != nil {
				panic(err)
			}

			return v
		})
	}
}

func copyEnv(env map[string]string) map[string]string {
	out := make(map[string]string, len(env))
	for k, v := range env {
		out[k] = v
	}

	return out
}

// responseSnapshot is the read-only view of an ExecutionResult handed to scripts.
type responseSnapshot struct {
	status     int
	statusText string
	timeMs     float64
	size       int64
	body       string
	headers    map[string]string
}

func snapshotResponse(res domain.ExecutionResult) responseSnapshot {
	headers := make(map[string]string, len(res.Headers))
	for _, h := range res.Headers {
		key := strings.ToLower(h.Key)
		if prev, ok := headers[key]; ok {
			// Multi-valued headers are joined as HTTP allows (RFC 9110 5.3).
			headers[key] = prev + ", " + h.Value
			continue
		}

		headers[key] = h.Value
	}

	return responseSnapshot{
		status:     res.StatusCode,
		statusText: res.StatusText,
		timeMs:     res.Timing.TotalMs,
		size:       res.SizeBytes,
		body:       res.Body,
		headers:    headers,
	}
}

func bindResponse(vm *goja.Runtime, tapaObj *goja.Object, snap responseSnapshot) {
	_ = tapaObj.Set("response", newResponseObject(vm, snap))
}

// newResponseObject builds the script-facing response (status, headers, json(), text()).
func newResponseObject(vm *goja.Runtime, snap responseSnapshot) *goja.Object {
	respObj := vm.NewObject()
	_ = respObj.Set("status", snap.status)
	_ = respObj.Set("statusText", snap.statusText)
	_ = respObj.Set("time", snap.timeMs)
	_ = respObj.Set("size", snap.size)
	_ = respObj.Set("body", snap.body)
	_ = respObj.Set("headers", snap.headers)
	// Parsed by the script engine's own JSON.parse, so the result is made of ordinary JavaScript
	// objects and arrays (assertion helpers and deep comparisons rely on that).
	parse, _ := goja.AssertFunction(vm.Get("JSON").ToObject(vm).Get("parse"))
	_ = respObj.Set("json", func() goja.Value {
		parsed, err := parse(goja.Undefined(), vm.ToValue(snap.body))
		if err != nil {
			panic(vm.NewGoError(fmt.Errorf("response.json() failed: %w", err)))
		}

		return parsed
	})

	_ = respObj.Set("text", func() string { return snap.body })

	return respObj
}

// toFloat converts JS-exported numbers (and numeric strings) to float64.
func toFloat(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case int32:
		return float64(n), true
	case int64:
		return float64(n), true
	case float32:
		return float64(n), true
	case float64:
		return n, true
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
		return f, err == nil
	}

	return 0, false
}

// deepEqual compares structured values after normalising numeric representations through JSON.
func deepEqual(a, b any) bool {
	return reflect.DeepEqual(normalizeJSON(a), normalizeJSON(b))
}

func normalizeJSON(v any) any {
	raw, err := json.Marshal(v)
	if err != nil {
		return v
	}

	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return v
	}

	return out
}

func bindConsole(vm *goja.Runtime, logs *consoleLog) {
	logFn := func(args ...any) {
		if logs.truncated {
			return
		}

		parts := make([]string, 0, len(args))
		for _, a := range args {
			switch a.(type) {
			case map[string]any, []any:
				// Objects and arrays print as JSON, like a browser console, not as Go syntax.
				if raw, err := json.Marshal(a); err == nil {
					parts = append(parts, string(raw))
					continue
				}
			}

			parts = append(parts, fmt.Sprintf("%v", a))
		}

		logs.add(strings.Join(parts, " "))
	}

	consoleObj := vm.NewObject()
	for _, name := range []string{"log", "info", "warn", "error", "debug"} {
		_ = consoleObj.Set(name, logFn)
	}

	_ = vm.Set("console", consoleObj)
}

// bindLogAlias makes Tapa.log the same function as console.log.
func bindLogAlias(vm *goja.Runtime, tapaObj *goja.Object) {
	_ = tapaObj.Set("log", vm.Get("console").ToObject(vm).Get("log"))
}

func bindEnvAPI(vm *goja.Runtime, tapaObj *goja.Object, env map[string]string, updates map[string]string) {
	envObj := vm.NewObject()
	_ = envObj.Set("get", func(key string) string {
		if v, ok := updates[key]; ok {
			return v
		}

		return env[key]
	})
	_ = envObj.Set("set", func(key, val string) {
		updates[key] = val
	})
	// unset empties a variable; an empty value counts as not set.
	_ = envObj.Set("unset", func(key string) {
		updates[key] = ""
	})
	_ = envObj.Set("has", func(key string) bool {
		if v, ok := updates[key]; ok {
			return v != ""
		}

		return env[key] != ""
	})
	_ = envObj.Set("toObject", func() map[string]string {
		out := make(map[string]string, len(env)+len(updates))
		for k, v := range env {
			out[k] = v
		}

		for k, v := range updates {
			out[k] = v
		}

		for k, v := range out {
			if v == "" {
				delete(out, k)
			}
		}

		return out
	})
	// replaceIn resolves {{name}} placeholders from the current variables; unknown names stay as written.
	_ = envObj.Set("replaceIn", func(text string) string {
		lookup := func(name string) (string, bool) {
			if v, ok := updates[name]; ok && v != "" {
				return v, true
			}

			v, ok := env[name]

			return v, ok && v != ""
		}

		return placeholderPattern.ReplaceAllStringFunc(text, func(m string) string {
			name := strings.TrimSpace(m[2 : len(m)-2])
			if v, ok := lookup(name); ok {
				return v
			}

			return m
		})
	})

	_ = tapaObj.Set("env", envObj)
	// Tapa.variables is the same object under the name the documentation leads with.
	_ = tapaObj.Set("variables", envObj)
}

var placeholderPattern = regexp.MustCompile(`\{\{\s*[^{}]+?\s*\}\}`)

// nativeArrayMethods are the Array.prototype methods whose loop runs natively over `length`. The
// VM interrupt is only checked between JavaScript instructions, so a single call on an array of
// a billion holes can allocate or spin for minutes and cannot be stopped. Each is refused up front
// when the array is longer than the limit. Callback-driven methods (map, forEach, ...) are not
// listed: their callbacks run as JavaScript and stay interruptible.
var nativeArrayMethods = []string{
	"fill", "join", "toString", "toLocaleString", "reverse", "sort", "copyWithin",
	"concat", "slice", "splice", "flat", "includes", "indexOf", "lastIndexOf",
	"toReversed", "toSorted", "toSpliced", "with", "unshift",
}

// installCollectionGuards refuses array and buffer sizes that a script could use to exhaust memory
// in one native call: huge array lengths reaching native loops, and huge ArrayBuffer / typed array /
// Array constructors. Limits are generous for real scripts (millions of elements, tens of MB).
func installCollectionGuards(vm *goja.Runtime, maxLen, maxBytes int) {
	arrayProto := vm.Get("Array").ToObject(vm).Get("prototype").ToObject(vm)

	for _, name := range nativeArrayMethods {
		orig, ok := goja.AssertFunction(arrayProto.Get(name))
		if !ok {
			continue
		}

		_ = arrayProto.Set(name, func(call goja.FunctionCall) goja.Value {
			guardArrayLike(vm, call.This, maxLen)

			for _, arg := range call.Arguments {
				guardArrayLike(vm, arg, maxLen) // concat / splice take arrays as arguments
			}

			v, err := orig(call.This, call.Arguments...)
			if err != nil {
				panic(err)
			}

			return v
		})
	}

	// Function.prototype.apply spreads an array-like into arguments, so Array.apply(null, {length: 1e9})
	// would allocate a billion argument slots in one native step.
	funcProto := vm.Get("Function").ToObject(vm).Get("prototype").ToObject(vm)
	if apply, ok := goja.AssertFunction(funcProto.Get("apply")); ok {
		_ = funcProto.Set("apply", func(call goja.FunctionCall) goja.Value {
			guardArrayLike(vm, call.Argument(1), maxLen)

			v, err := apply(call.This, call.Arguments...)
			if err != nil {
				panic(err)
			}

			return v
		})
	}

	// Constructors are wrapped (see sizeGuardPrelude) so `instanceof`, statics and subclassing keep working.
	_, err := vm.RunString(sizeGuardPrelude)
	if err != nil {
		panic(err)
	}

	guard, _ := goja.AssertFunction(vm.Get("__tapaGuardSizes"))
	if _, err := guard(goja.Undefined(), vm.ToValue(maxLen), vm.ToValue(maxBytes)); err != nil {
		panic(err)
	}

	_ = vm.GlobalObject().Delete("__tapaGuardSizes")
}

// guardArrayLike panics with a RangeError when v is an object whose `length` exceeds maxLen.
func guardArrayLike(vm *goja.Runtime, v goja.Value, maxLen int) {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return
	}

	obj, ok := v.(*goja.Object)
	if !ok {
		return
	}

	if n := obj.Get("length"); n != nil && !goja.IsUndefined(n) && n.ToFloat() > float64(maxLen) {
		panic(vm.NewGoError(errArrayTooLarge))
	}
}

var errArrayTooLarge = errors.New("RangeError: array is too large for a script (limit exceeded)")

// sizeGuardPrelude wraps the global constructors that take a size argument. The wrapper is an
// ordinary function sharing the original prototype (a Proxy would break `instanceof`, which goja
// only accepts on function objects), with the statics and species copied over.
const sizeGuardPrelude = `
function __tapaGuardSizes(maxLen, maxBytes) {
  'use strict';

  var wrap = function (name, limit, unitBytes) {
    var Native = globalThis[name];
    if (typeof Native !== 'function') return;

    var Guard = function () {
      var n = arguments[0];
      if (typeof n === 'number' && n * unitBytes > limit) {
        throw new RangeError('Invalid ' + name + ' length');
      }

      return new.target
        ? Reflect.construct(Native, arguments, new.target)
        : Reflect.apply(Native, this, arguments);
    };

    Object.getOwnPropertyNames(Native).concat(Object.getOwnPropertySymbols(Native)).forEach(function (key) {
      if (key === 'length' || key === 'name' || key === 'prototype' || key === 'arguments' || key === 'caller') return;
      Object.defineProperty(Guard, key, Object.getOwnPropertyDescriptor(Native, key));
    });

    Guard.prototype = Native.prototype;
    Object.defineProperty(Native.prototype, 'constructor', { value: Guard, writable: true, configurable: true });
    Object.defineProperty(Guard, 'name', { value: name, configurable: true });

    globalThis[name] = Guard;
  };

  wrap('Array', maxLen, 1);
  wrap('ArrayBuffer', maxBytes, 1);

  var typed = [
    ['Int8Array', 1], ['Uint8Array', 1], ['Uint8ClampedArray', 1],
    ['Int16Array', 2], ['Uint16Array', 2],
    ['Int32Array', 4], ['Uint32Array', 4], ['Float32Array', 4],
    ['Float64Array', 8], ['BigInt64Array', 8], ['BigUint64Array', 8]
  ];
  for (var i = 0; i < typed.length; i++) wrap(typed[i][0], maxBytes, typed[i][1]);
}
`
