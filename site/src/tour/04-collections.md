---
title: Arrays and objects
section: Basics
ref: Arrays | data-types-literals#arrays
ref: Array Methods | built-in-collection-methods#array-methods
ref: Object Methods | built-in-collection-methods#object-methods
---
An array is a list you can index from either end and slice. An object maps names to values. Both come with the methods you would reach for: `map`, `filter`, `reduce`, `sort`, `keys`.

```evie
package main imports("io")

fn main() {
    scores := [72, 95, 88, 61]
    user := { name: "Ada", role: "admin" }

    io.println(scores[0], scores[-1], scores[1:3])
    io.println(scores.filter(fn(s) => s >= 80))
    io.println(scores.reduce(fn(sum, s) => sum + s, 0) / scores.len())
    io.println(`{user.name} is an {user.role}`, user.keys())
}
```

## Your turn
- Print the scores from highest to lowest. `sort` takes a function that says whether its first argument goes first.
- `user.email?` asks whether a field is there. Print it.

```evie solution
package main imports("io")

fn main() {
    scores := [72, 95, 88, 61]
    user := { name: "Ada", role: "admin" }

    io.println(scores.sort(fn(a, b) => a > b))
    io.println("has an email:", user.email?)
}
```
