### If / Else
Like Go, parentheses around conditions are optional, but `{ ... }` blocks are strictly required:

```evie
score := 84
var grade := ""

if score >= 90 {
    grade = "A"
} else if score >= 80 {
    grade = "B"
} else {
    grade = "C"
}
io.println(grade)   // B
```

### While Loops
```go
var x := 5
while x > 0 {
    io.println(x)
    x -= 1
}
```

### For Loops (`for ... in`)
Evie features a unified `for ... in` loop supporting both single-element and indexed iteration across arrays, objects, strings, and buffers:

```go
// 1. Array iteration
for item in ["apple", "banana", "cherry"] {
    io.println(item)
}

// 2. Array iteration with index
for i, item in ["apple", "banana", "cherry"] {
    io.println(i, item) // 0 apple, 1 banana, 2 cherry
}

// 3. Object key iteration
for key in { a: 1, b: 2 } {
    io.println(key)
}

// 4. Object key & value iteration
for key, val in { a: 10, b: 20 } {
    io.println(key, "=", val)
}

// 5. String iteration (characters)
for ch in "Evie" {
    io.println(ch)
}

// 6. Break and Continue
for n in [1, 2, 3, 4, 5] {
    if n == 2 {
        continue
    }
    if n == 4 {
        break
    }
    io.println(n)
}
```

### Switch Statements
Evie supports multi-branch matching with `switch`:

A `switch` on a value runs the first case that lists it:

```evie
day := "saturday"

switch day {
case "monday", "tuesday", "wednesday", "thursday", "friday":
    io.println("weekday")
case "saturday", "sunday":
    io.println("weekend")
default:
    io.println("not a day")
}
```

Without a value, it runs the first case that is true:

```evie
score := 84

switch {
case score >= 90:
    io.println("A")
case score >= 80:
    io.println("B")
default:
    io.println("F")
}
```

`break` leaves the switch early:

```evie
mode := 1

switch mode {
case 1:
    io.println("setting up")
    break
    io.println("never printed")
}
io.println("done")
```

- Cases do not fall through by default.
- Multiple comma-separated values match if any value matches (`case 1, 2, 3:`).
- `break` inside a case exits the switch immediately without breaking enclosing loops.
- `case` blocks have their own lexical scopes, allowing local variable declarations.

### Statements and Lines
A statement ends where its line ends, and needs no `;`. A long expression goes on to the next line when the line ends with an operator, or the next one starts with a `.`:

```evie
names := ["ada", "grace", "linus"]

total := 1 +
    2 +
    3
shout := names
    .map(fn(n) => n.upper())
    .join(" ")

io.println(total, shout)   // 6 ADA GRACE LINUS
```

A line that starts with `(`, `[`, `+` or `-` is a new statement and never carries on the line above.

Two statements may share a line only with a `;` between them, as in `a := 1; b := 2`.

Every statement has to do something: declare, assign, call, or steer the program. One that is only a value is a syntax error, because it is nearly always a slip, such as `==` where `=` was meant or a call without its `()`:

```evie error
var ready := false
ready == true   // meant: ready = true
io.println(ready)
```

The last line of a snippet without `fn main` is the exception: its value is what the snippet gives.

