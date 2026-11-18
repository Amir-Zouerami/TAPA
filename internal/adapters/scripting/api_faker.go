package scripting

import (
	"time"

	"github.com/dop251/goja"

	"github.com/Amir-Zouerami/TAPA/internal/adapters/scripting/faker"
)

// bindFakerAPI adds Tapa.faker: generated test data (names, addresses, numbers, dates and more),
// English by default with Persian under Tapa.faker.fa and Iran-specific helpers in
// Tapa.faker.iran. The generators run in one shared runtime (see package faker); each script
// only gets thin wrappers, so scripts that never use faker pay almost nothing. Each script has
// its own session, so seeding in one script cannot affect another.
func bindFakerAPI(vm *goja.Runtime, tapaObj *goja.Object) {
	sess := faker.Shared().NewSession()

	_ = tapaObj.Set("faker", buildFakerTree(vm, sess, faker.DefaultLocale, true))
}

func buildFakerTree(vm *goja.Runtime, sess *faker.Session, locale string, withLocales bool) *goja.Object {
	f := scriptFuncs{vm: vm}
	cat := faker.LoadCatalog()
	root := vm.NewObject()

	for module, methods := range cat.Modules {
		mod := vm.NewObject()

		for _, method := range methods {
			_ = mod.Set(method, func(call goja.FunctionCall) goja.Value {
				args := make([]any, len(call.Arguments))
				for i, a := range call.Arguments {
					args[i] = a.Export()
				}

				out, err := sess.Call(locale, module, method, args)
				if err != nil {
					f.fail("%s", err.Error())
				}

				return fakerResult(vm, out)
			})
		}

		_ = root.Set(module, mod)
	}

	_ = root.Set("seed", func(call goja.FunctionCall) goja.Value {
		if err := sess.Seed(locale, call.Argument(0).ToInteger()); err != nil {
			f.fail("%s", err.Error())
		}

		return goja.Undefined()
	})

	if withLocales {
		for _, code := range cat.Locales {
			if code != locale {
				_ = root.Set(code, buildFakerTree(vm, sess, code, false))
			}
		}
	}

	return root
}

// fakerResult converts a generator result into a script value (dates become JavaScript dates).
func fakerResult(vm *goja.Runtime, v any) goja.Value {
	if t, ok := v.(time.Time); ok {
		date, err := vm.New(vm.Get("Date"), vm.ToValue(t.UnixMilli()))
		if err != nil {
			return goja.Undefined()
		}

		return date
	}

	return vm.ToValue(v)
}
