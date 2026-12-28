---
title: Functions and closures
section: Basics
ref: Functions & Closures | functions-closures
---
`fn` declares a function. A function is a value too: `fn(x) => x * 2` is one written in place, with `=>` returning what follows it.

A function remembers the bindings around it. Each call of `makeCounter` makes a new `count`, and the function it returns keeps counting on it.

```evie
package main imports("io")

fn makeCounter(start) {
    var count := start
    return fn() {
        count += 1
        return count
    }
}

fn main() {
    double := fn(x) => x * 2
    next := makeCounter(10)

    io.println(double(21))
    io.println(next(), next(), next())
}
```

## Your turn
- Make a second counter that starts at 100, and show the two do not share a count.
- Add a `square` function in the arrow form and print `square(12)`.

```evie solution
package main imports("io")

fn makeCounter(start) {
    var count := start
    return fn() {
        count += 1
        return count
    }
}

fn main() {
    square := fn(x) => x * x
    next := makeCounter(10)
    other := makeCounter(100)

    io.println(square(12))
    io.println(next(), other(), next(), other())
}
```
