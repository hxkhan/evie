Functions in Evie are first-class values and can be passed around, returned, and stored.

### Function Declarations
```evie
fn add(a, b) {
    return a + b
}

io.println(add(2, 3))   // 5
```

### Anonymous & Arrow Functions
Short single-expression functions can use the arrow `=>` syntax:

```go
// a function written in place, with a block
square := fn(x) {
    return x * x
}

// the arrow form returns the expression after it
double := fn(x) => x * 2

io.println(square(4), double(4))   // 16 8

// which suits functions that are handed to other functions
io.println([1, 2, 3, 4].filter(fn(x) => x % 2 == 0))   // [2, 4]
```

### Variadic Functions (`...args`)
Functions can accept a variable number of trailing arguments:

```go
fn log(prefix, ...messages) {
    for msg in messages {
        io.println(prefix, msg)
    }
}

log("[INFO]", "Server started", "Listening on :8080")
```

### Closures
Functions capture bindings from enclosing scopes by reference:

```go
fn createCounter(initial) {
    var count := initial
    return fn() {
        count += 1
        return count
    }
}

counter := createCounter(10)
io.println(counter())   // 11
io.println(counter())   // 12

// each call makes a count of its own
other := createCounter(100)
io.println(other(), counter())   // 101 13
```
