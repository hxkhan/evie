Evie uses two distinct operators for declaration vs reassignment:
- `:=` always creates a **new binding**.
- `=` always **reassigns** an existing mutable binding.

### Safe by Default (Immutable Bindings)
When you declare a binding with `:=` alone, it is **immutable** (like `const` in JavaScript or `let` in Rust):

```evie error
name := "John"
name = "Jane"        // an error, found before the program runs
io.println(name)
```

What is fixed is the binding, not the value it names. An array or object bound without `var` can still change; it just cannot be swapped for another:

```evie
items := [1, 2, 3]
items.push(4)        // allowed: the same array, with one more element
io.println(items)
```

### Explicit Mutability (`var`)
To make a binding reassignable, prefix it with `var`:

```evie
var counter := 0
counter = counter + 1
counter += 5          // compound assignment
io.println(counter)   // 6
```

### Why This Design?
Most developers default to the shortest keyword (e.g. `var` in JS). In Evie, the path of least resistance (`x := 10`) gives you safety and immutability by default. When mutability is needed, `var x := 10` is an intentional, visible choice.
