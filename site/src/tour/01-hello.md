---
title: Hello, Evie
section: Basics
ref: Packages & Imports | packages-imports
ref: Strings & Templates | data-types-literals#strings-templates-interpolation
---
A program is a `package main` with a `main` function, and `imports` lists the packages it uses. `:=` gives a value a name. A string in backticks fills in whatever stands between braces.

The editor on this page is the real interpreter. Press **Run**, or Ctrl+Enter.

```evie
package main imports("io")

fn main() {
    name := "world"
    io.println(`Hello, {name}!`)
    io.println("2 + 2 is", 2 + 2)
}
```

## Your turn
- Greet yourself in place of the world.
- Put a calculation between the braces, such as `{6 * 7}`.

```evie solution
package main imports("io")

fn main() {
    name := "Ada"
    io.println(`Hello, {name}! The answer is {6 * 7}.`)
    io.println("2 + 2 is", 2 + 2)
}
```
