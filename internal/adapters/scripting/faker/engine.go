// Package faker runs the bundled @faker-js/faker (English and Persian) plus TAPA's Iran helpers
// inside goja. One shared, mutex-guarded runtime serves both {{$faker.*}} variables and
// Tapa.faker in scripts, so generated data and its seeding behave the same everywhere.
package faker

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/dop251/goja"

	"github.com/Amir-Zouerami/TAPA/internal/domain"
)

//go:embed bundle.js
var bundleSource string

//go:embed catalog.json
var catalogSource []byte

const (
	// DefaultLocale is used when a generator name carries no locale prefix.
	DefaultLocale = "en"

	callTimeout = 2 * time.Second
	// maxNumericArg bounds numbers handed to generators (string lengths, counts) so one call
	// cannot allocate an unbounded amount of memory before the timeout can stop it.
	maxNumericArg = 100000
	maxArgDepth   = 6
)

// Catalog lists every generator, grouped by module, for scripts and autocomplete.
type Catalog struct {
	Locales []string            `json:"locales"`
	Modules map[string][]string `json:"modules"`
}

var (
	catalogOnce sync.Once
	catalog     Catalog
)

// LoadCatalog returns the generator catalog embedded at build time.
func LoadCatalog() Catalog {
	catalogOnce.Do(func() {
		if err := json.Unmarshal(catalogSource, &catalog); err != nil {
			panic(fmt.Sprintf("faker: embedded catalog is invalid: %v", err))
		}
	})

	return catalog
}

// Engine owns the goja runtime that holds the faker instances.
type Engine struct {
	mu        sync.Mutex
	vm        *goja.Runtime
	instances map[string]*goja.Object
	loadErr   error
	loaded    bool
}

var (
	sharedOnce sync.Once
	shared     *Engine
)

// Shared returns the process-wide engine. The bundle is loaded lazily on first use.
func Shared() *Engine {
	sharedOnce.Do(func() { shared = &Engine{instances: map[string]*goja.Object{}} })

	return shared
}

func (e *Engine) load() error {
	if e.loaded {
		return e.loadErr
	}

	e.loaded = true
	e.vm = goja.New()

	if _, err := e.vm.RunString(bundleSource); err != nil {
		e.loadErr = fmt.Errorf("load faker bundle: %w", err)
	}

	return e.loadErr
}

func (e *Engine) instance(locale string) (*goja.Object, error) {
	if err := e.load(); err != nil {
		return nil, err
	}

	if inst, ok := e.instances[locale]; ok {
		return inst, nil
	}

	inst, err := e.create(locale)
	if err != nil {
		return nil, err
	}

	e.instances[locale] = inst

	return inst, nil
}

// create builds a new, independent faker instance (with its own random state) for the locale.
func (e *Engine) create(locale string) (*goja.Object, error) {
	if err := e.load(); err != nil {
		return nil, err
	}

	create, ok := goja.AssertFunction(e.vm.Get("__faker").ToObject(e.vm).Get("create"))
	if !ok {
		return nil, errors.New("faker bundle has no create function")
	}

	v, err := create(goja.Undefined(), e.vm.ToValue(locale))
	if err != nil {
		return nil, fmt.Errorf("unsupported faker locale %q", locale)
	}

	return v.ToObject(e.vm), nil
}

// Call runs faker.<module>.<method>(...args) for the locale and returns the Go form of the result
// (time.Time for dates). Callbacks and very large numbers are rejected.
func (e *Engine) Call(locale, module, method string, args []any) (any, error) {
	return e.call(nil, locale, module, method, args)
}

// call runs a generator on the session's private instance for the locale when it has one (after
// a seed), otherwise on the shared instance.
func (e *Engine) call(sess *Session, locale, module, method string, args []any) (result any, err error) {
	if locale == "" {
		locale = DefaultLocale
	}

	if !known(module, method) {
		return nil, fmt.Errorf("unknown faker generator %q", module+"."+method)
	}

	for _, a := range args {
		if err := checkArg(module, method, "", a, 0); err != nil {
			return nil, err
		}
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	var inst *goja.Object
	if sess != nil {
		inst = sess.private[locale]
	}

	if inst == nil {
		inst, err = e.instance(locale)
		if err != nil {
			return nil, err
		}
	}

	timer := time.AfterFunc(callTimeout, func() { e.vm.Interrupt("faker call timed out") })
	defer func() {
		timer.Stop()
		e.vm.ClearInterrupt()

		if r := recover(); r != nil {
			result, err = nil, fmt.Errorf("faker.%s.%s failed: %v", module, method, r)
		}
	}()

	target := inst.Get(module)
	if target == nil || goja.IsUndefined(target) {
		return nil, fmt.Errorf("unknown faker module %q", module)
	}

	fn, ok := goja.AssertFunction(target.ToObject(e.vm).Get(method))
	if !ok {
		return nil, fmt.Errorf("unknown faker generator %q", module+"."+method)
	}

	jsArgs := make([]goja.Value, len(args))
	for i, a := range args {
		jsArgs[i] = e.toJS(a)
	}

	out, err := fn(target, jsArgs...)
	if err != nil {
		return nil, fmt.Errorf("faker.%s.%s: %w", module, method, err)
	}

	return e.fromJS(out), nil
}

// Session is one script run's view of the engine. A script that seeds gets its own private
// faker instance for that locale, so its seed neither changes what other scripts and
// {{$faker.*}} variables produce nor is changed by them. Scripts that never seed share the
// engine's instances.
type Session struct {
	e       *Engine
	private map[string]*goja.Object
}

// NewSession starts a session for one script run.
func (e *Engine) NewSession() *Session {
	return &Session{e: e, private: map[string]*goja.Object{}}
}

// Call runs a generator for the session (see Engine.Call).
func (s *Session) Call(locale, module, method string, args []any) (any, error) {
	return s.e.call(s, locale, module, method, args)
}

// Generate resolves a variable name for the session (see Engine.Generate).
func (s *Session) Generate(path string) (string, error) {
	locale, module, method, err := splitPath(path)
	if err != nil {
		return "", err
	}

	v, err := s.Call(locale, module, method, nil)
	if err != nil {
		return "", err
	}

	return stringify(v), nil
}

// Seed makes this session's output for the locale reproducible (the Iran helpers included).
func (s *Session) Seed(locale string, seed int64) error {
	if locale == "" {
		locale = DefaultLocale
	}

	s.e.mu.Lock()
	defer s.e.mu.Unlock()

	inst := s.private[locale]
	if inst == nil {
		var err error
		if inst, err = s.e.create(locale); err != nil {
			return err
		}

		s.private[locale] = inst
	}

	fn, ok := goja.AssertFunction(inst.Get("seed"))
	if !ok {
		return errors.New("faker instance has no seed function")
	}

	_, err := fn(inst, s.e.vm.ToValue(seed))

	return err
}

// Generate resolves a variable name such as "person.fullName" or "fa.person.fullName" to text.
func (e *Engine) Generate(path string) (string, error) {
	locale, module, method, err := splitPath(path)
	if err != nil {
		return "", err
	}

	v, err := e.Call(locale, module, method, nil)
	if err != nil {
		return "", err
	}

	return stringify(v), nil
}

func splitPath(path string) (locale, module, method string, err error) {
	parts := strings.Split(strings.TrimSpace(path), ".")
	if len(parts) == 3 {
		locale, parts = parts[0], parts[1:]
	}

	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", "", fmt.Errorf("use $faker.module.method, for example $faker.person.fullName (got %q)", path)
	}

	if locale != "" && !hasLocale(locale) {
		return "", "", "", fmt.Errorf("unsupported faker locale %q", locale)
	}

	return locale, parts[0], parts[1], nil
}

func hasLocale(code string) bool {
	for _, l := range LoadCatalog().Locales {
		if l == code {
			return true
		}
	}

	return false
}

func known(module, method string) bool {
	for _, m := range LoadCatalog().Modules[module] {
		if m == method {
			return true
		}
	}

	return false
}

// valueOnly lists generators whose numbers are bounds or ranges, never sizes: they return a single
// short value however large the numbers are, so they get a much higher limit.
var valueOnly = map[string]bool{
	"number":         true,
	"date":           true,
	"location":       true,
	"finance.amount": true,
	"commerce.price": true,
}

// maxValueArg is the limit for bounds in valueOnly generators (a JavaScript double stays exact to
// 2^53, so larger values only produce nonsense).
const maxValueArg = 1 << 53

// sizeKeys are option names that count digits or items even inside a valueOnly generator.
var sizeKeys = map[string]bool{"fractionDigits": true, "length": true, "count": true}

func checkArg(module, method, key string, v any, depth int) error {
	if depth > maxArgDepth {
		return errors.New("faker argument is nested too deeply")
	}

	switch x := v.(type) {
	case int:
		return checkNumber(module, method, key, float64(x))
	case int64:
		return checkNumber(module, method, key, float64(x))
	case float64:
		return checkNumber(module, method, key, x)
	case map[string]any:
		for k, item := range x {
			if err := checkArg(module, method, k, item, depth+1); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range x {
			if err := checkArg(module, method, key, item, depth+1); err != nil {
				return err
			}
		}
	case string, bool, nil, time.Time:
	default:
		return errors.New("faker arguments can be text, numbers, booleans, dates, arrays and objects; callbacks are not supported")
	}

	return nil
}

func checkNumber(module, method, key string, n float64) error {
	if math.IsNaN(n) {
		return errors.New("faker arguments must be numbers")
	}

	limit := float64(maxNumericArg)
	if (valueOnly[module] || valueOnly[module+"."+method]) && !sizeKeys[key] {
		limit = float64(maxValueArg)
	}

	if math.Abs(n) > limit {
		return fmt.Errorf("this faker argument is limited to numbers up to %d", int64(limit))
	}

	return nil
}

func (e *Engine) toJS(v any) goja.Value {
	switch x := v.(type) {
	case time.Time:
		date, err := e.vm.New(e.vm.Get("Date"), e.vm.ToValue(x.UnixMilli()))
		if err != nil {
			return goja.Undefined()
		}

		return date
	case map[string]any:
		obj := e.vm.NewObject()
		for k, item := range x {
			_ = obj.Set(k, e.toJS(item))
		}

		return obj
	case []any:
		items := make([]any, len(x))
		for i, item := range x {
			items[i] = e.toJS(item)
		}

		return e.vm.NewArray(items...)
	default:
		return e.vm.ToValue(v)
	}
}

func (e *Engine) fromJS(v goja.Value) any {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return nil
	}

	exported := v.Export()
	if t, ok := exported.(time.Time); ok {
		return t
	}

	return exported
}

func stringify(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case string:
		return x
	case time.Time:
		return x.UTC().Format(time.RFC3339)
	case bool, int, int64, float64:
		return fmt.Sprint(x)
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return fmt.Sprint(x)
		}

		return string(b)
	}
}

// Install registers {{$faker.*}} with the variable resolver. It is safe to call repeatedly.
func Install() {
	domain.SetGeneratorProvider(func(name string) (string, bool) {
		path, ok := strings.CutPrefix(name, "$faker.")
		if !ok {
			return "", false
		}

		out, err := Shared().Generate(path)
		if err != nil {
			return "", false
		}

		return out, true
	})
}

// ModuleNames returns the catalog's module names in order (used by tests and docs).
func ModuleNames() []string {
	names := make([]string, 0, len(LoadCatalog().Modules))
	for n := range LoadCatalog().Modules {
		names = append(names, n)
	}

	sort.Strings(names)

	return names
}
