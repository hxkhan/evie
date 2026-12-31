Evie is dynamically typed with a lightweight set of built-in types:

| Type | Description | Example |
| :--- | :--- | :--- |
| `number` | 64-bit IEEE-754 floating point | `42`, `3.14`, `-0.5`, `1e6`, `2.5e-3` |
| `bool` | Boolean | `true`, `false` |
| `string` | UTF-8 string | `"hello"`, `` `hi {name}` ``, `r"\d+"` |
| `buffer` | Raw mutable byte slice | `buffer("hi")`, `fs.readFile("data.bin")` |
| `array` | Dynamic ordered collection | `[1, 2, "three"]` |
| `object` | Key-value map that keeps its keys in the order they were added | `{ name: "Alice", age: 30 }` |
| `nil` | Represents absence of value | `nil` |
| `function` | First-class callable / closure | `fn(x) => x * 2` |
| `class` | User-defined class instance | `Person("Bob", 25)` |
| `task` | Asynchronous concurrent task | `go fetchData()` |
| `error` | Runtime or user exception | `error("failed")` |

### Strings & Templates (Interpolation)
Strings are UTF-8 and operate on Unicode characters (runes) for indexing, slicing, iteration, and `.len()`:

```go
word := "café"
io.println(word.len())   // 4
io.println(word[3])      // é
io.println(word[-1])     // é: a negative position counts from the end
io.println(word[1:4])    // afé
```

Backtick strings support inline expression interpolation using `{...}`:

```go
name := "Evie"
version := 0.1
greeting := `Welcome to {name} v{version}!`
io.println(greeting) // "Welcome to Evie v0.1!"
```

### Escapes
Both kinds of string decode `\n` (newline), `\t` (tab), `\r`, `\0`, `\\` (a backslash) and `\"`. Templates also accept `` \` ``, `\{` and `\}` for a literal backtick or brace. Any other escape is a syntax error that points at it, so a Windows path is written `"C:\\Users"`, or as a raw string:

```go
io.println("one\ttwo\nthree")
io.println(`braces: \{literal\}, value: {1 + 1}, 100%`)
```

### Raw Strings
An `r` right before the opening quote makes a raw string. Nothing in it is an escape: a backslash is a backslash, and the string ends at the next `"`. That suits text that is full of backslashes, such as a pattern for the `regex` package or a Windows path:

```go
io.println(r"\d+\.\d+")           // \d+\.\d+
io.println(r"C:\Users\ada")       // C:\Users\ada
io.println(r"\n".len())           // 2: a backslash and an n
```

A raw string cannot hold a `"`. Text with both quotes and backslashes is written as an ordinary string, with `\"` and `\\`.

### Arrays
Arrays are zero-indexed, dynamic lists supporting negative indexing, slicing, and element assignment:

```go
fruits := ["apple", "banana", "cherry", "date"]

io.println(fruits[0])     // apple
io.println(fruits[-1])    // date: a negative position counts from the end

// slicing also works on strings and buffers
io.println(fruits[1:3])   // ["banana", "cherry"]
io.println(fruits[:2])    // ["apple", "banana"]
io.println(fruits[-2:])   // ["cherry", "date"]

// an element can be replaced
list := [10, 20, 30]
list[1] = 99
io.println(list)          // [10, 99, 30]
```

### Objects
Objects are flexible hash maps with string keys:

```go
user := {
    name: "Alice",
    age: 30,
    role: "admin"
}

// Field access and subscript access are interchangeable:
io.println(user.name)       // "Alice"
io.println(user["age"])     // 30

// Mutation:
var config := { debug: false }
config["debug"] = true
config["env"] = "production"
```
