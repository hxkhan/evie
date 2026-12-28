# The Evie Programming Language

[![Go Reference](https://pkg.go.dev/badge/github.com/hxkhan/evie.svg)](https://pkg.go.dev/github.com/hxkhan/evie)
[![CI](https://github.com/hxkhan/evie/actions/workflows/ci.yml/badge.svg)](https://github.com/hxkhan/evie/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/hxkhan/evie/graph/badge.svg)](https://app.codecov.io/gh/hxkhan/evie)

Evie is a small, fast scripting language for Go programs. It is dynamically typed, written in pure Go with no cgo and no dependencies, and a Go program can embed it in a few lines.

**[Website](https://hxkhan.github.io/evie/)** · **[Try it in your browser](https://hxkhan.github.io/evie/play/)** · **[Language guide](https://hxkhan.github.io/evie/docs/)**

<a href="https://hxkhan.github.io/evie/play/#code=cGFja2FnZSBtYWluIGltcG9ydHMoImlvIiwgInRpbWUiKQoKZm4gZmV0Y2gobmFtZSkgewogICAgdGltZS53YWl0KDEwMCkKICAgIHJldHVybiBge25hbWV9IGlzIHJlYWR5YAp9CgpmbiBtYWluKCkgewogICAgdXNlcnMgOj0gZ28gZmV0Y2goInVzZXJzIikKICAgIG9yZGVycyA6PSBnbyBmZXRjaCgib3JkZXJzIikKICAgIGZvciBsaW5lIGluIGF3YWl0LmFsbCh1c2Vycywgb3JkZXJzKSB7CiAgICAgICAgaW8ucHJpbnRsbihsaW5lKQogICAgfQp9">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="./docs/images/example-dark.png">
    <img src="./docs/images/example-light.png" width="600" alt="An Evie program that starts two tasks with go, awaits both with await.all and prints what they return">
  </picture>
</a>

Click the code to run it in your browser.

## Why Evie

- **Fast.** The fastest language a Go program can embed: 3 to 10 times faster than Kavun, gopher-lua, Tengo, Starlark, goja and Yaegi, and on par with Lua 5.4, which is written in C.
- **Safe by default.** `x := 1` can never change; `var x := 1` can. Errors underline the exact code, with a hint and did-you-mean suggestions.
- **Concurrency without locks.** `go` starts a task and `await` waits for it. Only one task runs at a time and tasks hand over only when they wait, so shared state needs no locks.
- **Familiar.** Classes with inheritance, closures, `for ... in`, `switch`, and errors you can `catch` and tell apart by kind.
- **Made to embed.** Call Go from scripts and scripts from Go, unmarshal results into structs, lend Go types to scripts with their own operators, confine file access, and stop runaway scripts with a context.
- **Tooling.** A REPL, a [VS Code extension](https://marketplace.visualstudio.com/items?itemName=hxkhan.evie-lang) with live errors, completion and go to definition, and a playground that runs in the browser.

## Install

```bash
go install github.com/hxkhan/evie/evie@latest
evie            # start the REPL
evie hello.ev   # run a file
```

[Getting started](./docs/getting-started.md) covers the rest of the command line and the editor extension.

## Embed it in Go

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

The [embedding guide](https://hxkhan.github.io/evie/docs/go-host-embedding/) covers natives, marshaling, host types, sandboxing and interrupts.

## Performance

Geometric mean over the 8 programs of the [cross-language suite](./benchmarks/compare), where every program must print the same checksum in every language:

| Runtime | Written in | Time | vs Evie |
| :- | :- | -: | -: |
| **Evie** | Go | **53.2 ms** | **1.00x** |
| Lua 5.4 | C | 54.4 ms | 1.02x |
| QuickJS | C | 79.7 ms | 1.50x |
| Python 3 | C | 109.2 ms | 2.05x |
| V8 `--jitless` | C++ | 115.4 ms | 2.17x |
| Wren | C | 151.8 ms | 2.86x |
| Kavun | Go | 159.9 ms | 3.01x |
| gopher-lua | Go | 229.8 ms | 4.32x |
| Tengo | Go | 236.2 ms | 4.44x |
| Starlark | Go | 321.9 ms | 6.05x |
| goja | Go | 332.7 ms | 6.26x |
| Yaegi | Go | 550.4 ms | 10.35x |

The [suite's README](./benchmarks/compare) has the numbers for each program and how they were measured.

## License

Licensed under the [Apache License, Version 2.0](./LICENSE). See [NOTICE](./NOTICE) for attribution details.
