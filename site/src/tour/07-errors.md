---
title: Errors are values
section: Basics
ref: Error Handling | error-handling
---
`throw` raises an error. `catch(...)` runs an expression and gives back its value, or the error it raised, which you can then inspect like any other value: its message, its kind, the line it came from.

```evie
package main imports("io")

fn divide(a, b) {
    if b == 0 {
        throw error("division by zero", {kind: "math"})
    }
    return a / b
}

fn main() {
    io.println(divide(10, 4))

    result := catch(divide(1, 0))
    if result is error {
        io.println("caught:", result.message, "| kind:", result.kind, "| line:", result.line)
    }
}
```

## Your turn
- Call `divide(1, 0)` without the `catch` and run it. An error nobody catches shows where it was thrown and who called.
- Put it back, then catch a block instead: `failure := catch { ... }` is `nil` when nothing went wrong.

```evie solution
package main imports("io")

fn divide(a, b) {
    if b == 0 {
        throw error("division by zero", {kind: "math"})
    }
    return a / b
}

fn main() {
    failure := catch {
        io.println(divide(10, 4))
        io.println(divide(1, 0))
        io.println("never printed")
    }
    io.println("the block failed with:", failure.message)
}
```
