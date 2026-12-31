// Package os is Evie's operating system package: the program's arguments,
// environment variables, the platform's name and exit.
package os

import (
	"fmt"
	"os"
	"runtime"

	"github.com/hxkhan/evie/vm"
)

// ExitError is the cause of the error a run ends with when a script calls
// exit. The script and its tasks have stopped; the host decides what the code
// means, and the evie command ends with it.
type ExitError struct {
	Code int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("the script exited with code %d", e.Code)
}

// Construct builds the os package with no arguments and the environment of
// the process
func Construct() *vm.Package {
	return ConstructWith(nil, os.LookupEnv)
}

// ConstructWith builds an os package whose args are the given ones and whose
// env asks lookup; a nil lookup means no variable is set
func ConstructWith(args []string, lookup func(name string) (string, bool)) *vm.Package {
	pkg := vm.NewPackage("os")

	values := make([]vm.Value, len(args))
	for i, arg := range args {
		values[i] = vm.BoxString(arg)
	}
	pkg.Set("args", vm.BoxArray(vm.NewArray(values...)))
	pkg.Set("platform", vm.BoxString(runtime.GOOS))

	pkg.Func("env", 1, func(c vm.Call) (vm.Value, error) {
		name, err := c.String(0)
		if err != nil {
			return vm.Value{}, err
		}
		if lookup != nil {
			if value, ok := lookup(name); ok {
				return vm.BoxString(value), nil
			}
		}
		return vm.Value{}, nil
	})

	pkg.Variadic("exit", 0, func(c vm.Call) (vm.Value, error) {
		code := 0
		switch c.Len() {
		case 0:
		case 1:
			var err error
			if code, err = c.Int(0); err != nil {
				return vm.Value{}, err
			}
			if code < 0 || code > 255 {
				return vm.Value{}, vm.Errorf(vm.KindValue, "exit: the code must be from 0 to 255, got %d", code)
			}
		default:
			return vm.Value{}, vm.Errorf(vm.KindType, "exit takes 0 or 1 arguments, got %d", c.Len())
		}
		return vm.Value{}, c.Stop(&ExitError{Code: code})
	})

	pkg.Document("args", "args", "The arguments the program was started with, as an array of strings.")
	pkg.Document("platform", "platform", "The name of the operating system, such as \"linux\", \"windows\" or \"darwin\".")
	pkg.Document("env", "env(name)", "The value of an environment variable, or nil when it is not set.")
	pkg.Document("exit", "exit(code?)", "Stops the program and all its tasks with an exit code, 0 when left out.")
	return pkg
}
