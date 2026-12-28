Evie is designed to embed seamlessly in Go applications with bidirectional marshaling:

```go
package main

import (
    "fmt"
    "github.com/hxkhan/evie"
    "github.com/hxkhan/evie/vm"
)

type OrderResult struct {
    Total   float64 `json:"total"`
    Message string  `json:"message"`
}

func main() {
    // 1. An engine; the prelude holds symbols every script sees without an import
    eng := evie.New()
    defer eng.Close()
    eng.SetStatic("calculateTax", vm.BoxGoFunc(vm.Func1(func(subtotal float64) float64 {
        return subtotal * 0.15
    })))

    // 2. Load a script
    _, err := eng.Eval(`package main
    fn processOrder(price) {
        tax := calculateTax(price)
        return { total: price + tax, message: "Order processed successfully" }
    }`)
    if err != nil {
        panic(err)
    }

    // 3. Call it with Go arguments and unmarshal the result into a struct
    val, err := eng.Call("main.processOrder", 100.0)
    if err != nil {
        panic(err)
    }
    var res OrderResult
    if err := val.Unmarshal(&res); err != nil {
        panic(err)
    }
    fmt.Printf("Total: $%.2f, Status: %s\n", res.Total, res.Message)
    // Output: Total: $115.00, Status: Order processed successfully

    // 4. One-line quick evaluation
    ans, err := evie.Eval("return [1, 2, 3].map(fn(x) => x * 10)")
    if err != nil {
        panic(err)
    }
    fmt.Println(ans) // [10, 20, 30]
}
```

The pieces, from most to least convenient:

| need | use |
| :-- | :-- |
| expose a Go function | `vm.Func0`..`Func3` and the `E` variants for `(R, error)`; `vm.Reflect` for any other signature |
| full control of arguments and errors | `pkg.Func(name, arity, func(c vm.Call) (vm.Value, error))`; mark it `Blocking` if it sleeps or waits on I/O, and watch `c.Context()` so it wakes when the script is stopped; inside `atomic` it runs without handing over, so it must not wait for the instance itself |
| a group of functions scripts import by name | `vm.NewPackage("name")` passed in `evie.Options.Packages`; `pkg.Document(name, "f(x)", "what it does")` describes a member for editors, which `pkg.Describe(name)` reads back |
| check a program without running it | `eng.Check(b)` or `evie.Check(b)` compile a bundle and its imports and report their compile errors, up to ten per package; nothing runs |
| learn what every name refers to, for an editor | `evie.Options.OnName` receives a `vm.NameEvent` for each name the compiler declares or resolves: its kind and where it is declared, across files |
| sandbox stdlib, filesystem imports, or I/O per engine | `evie.Options.FS` (`embed.FS` / `io/fs.FS`; confines imports, and `fs` reads only from it and cannot write), `Options.Stdlib` (allowlist), `Options.NoStdlib`, `Options.Stdin`, `Options.Stdout` |
| parse a multi-file program once and run in many engines | `evie.ParseFile(fsys, path)`, `ParseProject(fsys, dir)` (a nil `fsys` is the OS) or `ParseSource(name, src)` → `*evie.Bundle`, then `eng.RunBundle(ctx, b)` or `eng.LoadBundle(ctx, b)` |
| symbols visible without an import | `eng.SetStatic` or `evie.Options.Prelude` |
| lend a Go value to scripts as it is | `vm.NewHostType[T]("Name")` with `Method`, `Constructor`, `Wrap`, and operators, fields, subscripts and loops: see [Host types](#host-types) |
| a native whose work takes a while | return `c.Async(func(ctx context.Context) (vm.Value, error) { ... })` (lifecycle-bound task) |
| call a script function | `eng.Call("pkg.fn", goArgs...)`, or `value.Call(evieArgs...)` on a value from `eng.Lookup("pkg.fn")` |
| run a file or a project directory | `eng.RunFile`, `eng.RunProject`, or `evie.RunFile` for a one-off |
| read a result | `AsFloat64`, `AsString`, `AsArray`, `AsObject` and the other `As` methods, `Field(name)` / `ClassName()` on objects and class instances, `ToGo`, `Unmarshal(&target)`, `json.Marshal(val)` |
| compare values the way the language does | `a.Equals(b)`, `v.IsTruthy()` |
| show an error | `evie.Format(err, colors)` renders it the way the `evie` command does |
| raise an error scripts can tell apart | return `vm.Errorf(vm.KindNotFound, "no user %d", id).With("id", vm.BoxNumber(id))` from a native; a plain Go error works too and takes its kind from what it wraps, as `"notFound"` from `fs.ErrNotExist` and `"timeout"` from `context.DeadlineExceeded` |
| read an error a script raised | `errors.As(err, &e)` with `e *vm.Error`, then `e.Kind()`, `e.Field(name)`, `e.FieldNames()` and `e.CauseValue()`; `errors.Is` sees through the causes a script gave |
| stop a runaway script | `eng.Interrupt()`, or a context: `eng.RunFileContext`, `EvalContext`, `CallContext`, `RunBundle(ctx, b)` |
| limit how deep scripts recurse | `evie.Options.MaxCallDepth` (default 10,000); a call past it raises a catchable `"stackOverflow"` error, so runaway recursion cannot crash the host |
| finish with an engine | `eng.Wait()` lets background tasks finish; `eng.Close()` stops them, waits, and makes later calls return `evie.ErrClosed` |

A stopped script fails at its next loop iteration or call, or as soon as it wakes from an `await`, `time.sleep` or a blocking native that watches `c.Context()`. The error says where it stopped, its cause is `vm.ErrInterrupted` or the context's cause, and `catch` lets it pass. A context stops only the run it was given and the tasks that run started; `Interrupt` stops everything the instance is running, and the instance stays usable afterwards.

```go
ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
defer cancel()
if _, err := eng.RunFileContext(ctx, "main.ev"); errors.Is(err, context.DeadlineExceeded) {
    fmt.Print(evie.Format(err, false)) // error[timeout]: context deadline exceeded, at the loop it was in
}
```

### Host types

A host type lends Go values of type `T` to scripts as they are: a vector, a decimal, a file handle. Register it once, at package level, and bind `Vec.Box()` under its name so scripts can construct values and test them with `is`.

```go
type vec struct{ X, Y float64 }

var Vec = vm.NewHostType[vec]("Vec")

func init() {
    Vec.Constructor(2, func(c vm.Call) (vec, error) {
        x, err := c.Number(0)
        if err != nil {
            return vec{}, err
        }
        y, err := c.Number(1)
        return vec{x, y}, err
    })
    Vec.String(func(v vec) string { return fmt.Sprintf("Vec(%g, %g)", v.X, v.Y) })

    // a field is where it lives in the Go value; assigning a non-number is an error
    vm.Field(Vec, "x", func(v *vec) *float64 { return &v.X })
    vm.Field(Vec, "y", func(v *vec) *float64 { return &v.Y })

    // a method gets the value scripts hold as *vec, so it can change it;
    // its arguments start at 1, and c.This() is the receiver as a value
    Vec.Method("scale", 1, func(v *vec, c vm.Call) (vm.Value, error) {
        k, err := c.Number(1)
        v.X, v.Y = v.X*k, v.Y*k
        return c.This(), err
    })
    Vec.Method("dot", 1, func(a *vec, c vm.Call) (vm.Value, error) {
        b, err := vm.Arg[vec](c, 1) // an argument of a host type
        return vm.BoxNumber(a.X*b.X + a.Y*b.Y), err
    })

    Vec.Binary(vm.OpAdd, func(a, b vec) (vec, error) { return vec{a.X + b.X, a.Y + b.Y}, nil })
    Vec.Neg(func(v vec) (vec, error) { return vec{-v.X, -v.Y}, nil })
    Vec.Compare(func(a, b vec) int { return cmp.Compare(a.X, b.X) }) // < <= > >= and sort()

    Vec.Index(get, set)                                            // v[i] and v[i] = x
    Vec.Iterate(func(v vec) iter.Seq2[vm.Value, vm.Value] { ... }) // for i, x in v
}
```

```js
v := Vec(1, 2) + Vec(3, 4)   // Vec(4, 6)
v.x += 1                     // fields, and compound assignment through them
v.scale(2)                   // a method changes the value everyone holds
for i, x in v { ... }        // the pairs Iterate yields; `for x in v` binds the second
[Vec(3, 0), Vec(1, 0)].sort() // ordered by Compare
```

| hook | gives scripts |
| :-- | :-- |
| `Method(name, arity, fn)`, `VariadicMethod(name, min, fn)` | `v.name(...)`; the function gets the receiver as `*T` |
| `Constructor(arity, fn)` | `Vec(1, 2)`; the function returns a `T` |
| `vm.Field(Vec, name, at)` | `v.name` and `v.name = x` for a variable of the Go value that is a `float64`, `int`, `int64`, `string`, `bool`, `vm.Value` or another host type |
| `RawField(name, get, set)` | a field that is computed, or of any other type; a nil setter makes it read-only |
| `Binary(op, fn)` with `vm.OpAdd`, `OpSub`, `OpMul`, `OpDiv`, `OpMod` | `+ - * / %` between two values of the type, and their compound forms such as `+=` |
| `RawBinary(op, fn)` | the same operators for other operands, such as `v * 2` and `2 * v` |
| `Neg(fn)` | unary `-v` |
| `Compare(fn)` | `< <= > >=`, and `sort()` without a function |
| `String(fn)` | how a value prints; `<Vec>` by default |
| `Equals(fn)` | `==` and `!=`; by default values compare with Go's `==` when their type allows it, otherwise by identity |
| `Index(get, set)` | `v[key]` and, with a setter, `v[key] = x` |
| `Iterate(fn)` | `for k, x in v`, with a Go `iter.Seq2` |

`RawBinary` gets both operands as values, in the order they are written, and returns `errors.ErrUnsupported` for operands it does not handle: the other operand's type is asked next, and if neither takes them the script gets the usual error, as in "cannot apply '+' to a Vec and a string". A type can have both `Binary` and `RawBinary` for one operator; `Binary` is tried first.

```go
Vec.RawBinary(vm.OpMul, func(a, b vm.Value) (vm.Value, error) {
    v, ok := Vec.Unwrap(a)
    k, isNum := b.AsFloat64()
    if !ok || !isNum {
        return vm.Value{}, errors.ErrUnsupported
    }
    return Vec.Wrap(vec{v.X * k, v.Y * k}), nil
})
```

A wrapped value is shared like a class instance, so a method or a setter changes it for everyone who holds it. Hooks that only read get the value as `T`; methods and setters get `*T`, which points into the box, so a struct type can have methods that change it and settable fields without being a pointer. An error a hook returns is raised at the expression that used it. The hooks run only after numbers and strings have been tried, so they cost nothing to code that does not use them.
