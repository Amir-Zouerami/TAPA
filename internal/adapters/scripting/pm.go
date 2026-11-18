package scripting

import (
	_ "embed"
	"sync"

	"github.com/dop251/goja"
)

//go:embed pm_prelude.js
var pmPreludeSource string

var (
	pmPreludeOnce    sync.Once
	pmPreludeProgram *goja.Program
	pmPreludeErr     error
)

// runPMPrelude installs the Postman compatibility globals (pm, postman, tests, ...) in vm. The
// prelude is compiled once and reused; it must run after Tapa is defined.
func runPMPrelude(vm *goja.Runtime) {
	pmPreludeOnce.Do(func() {
		pmPreludeProgram, pmPreludeErr = goja.Compile("pm_prelude.js", pmPreludeSource, true)
	})

	if pmPreludeErr != nil {
		panic(vm.NewGoError(pmPreludeErr))
	}

	if _, err := vm.RunProgram(pmPreludeProgram); err != nil {
		panic(vm.NewGoError(err))
	}
}
