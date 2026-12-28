---
title: Calling it from Go
section: Embedding
ref: Go Host Embedding | go-host-embedding
ref: Standard Library | standard-library
---
Evie is made to live inside a Go program. The host lends Go functions to scripts as a package, loads a script, and calls its functions. Values convert on the way in and out.

This is the one step that does not run here, because the host is Go. It is a complete program: `go run` it.

That is the tour. The reference has every rule, and the playground is there for anything you want to try.

```go
package main

import (
    "fmt"

    "github.com/hxkhan/evie"
    "github.com/hxkhan/evie/vm"
)

func main() {
    // a package of Go functions that scripts can import
    api := vm.NewPackage("api")
    api.Native("double", vm.Func1(func(n int) int { return n * 2 }))

    eng := evie.New(evie.Options{Packages: []*vm.Package{api}})
    defer eng.Close()

    _, err := eng.Eval(`package main imports("api")
        fn compute(n) {
            return api.double(n) + 1
        }`)
    if err != nil {
        panic(err)
    }

    val, err := eng.Call("main.compute", 20)
    if err != nil {
        panic(err)
    }
    fmt.Println(val) // 41
}
```
