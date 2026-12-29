Something that goes wrong is an `error` value. `throw` raises one, and `catch` turns one back into a value you can look at. Every error says what went wrong, what sort of failure it is, and where it happened.

### Throwing Errors
```evie error
fn divide(a, b) {
    if b == 0 {
        throw error("division by zero")
    }
    return a / b
}

io.println(divide(10, 4))   // 2.5
io.println(divide(1, 0))    // nobody catches this one
```

`error(message, fields)` also takes an object of fields. `kind` names the sort of failure, `cause` is the error this one was raised because of, and any other name is data the catcher can read:

```evie
fn connect(host) {
    throw error("cannot reach the server", {kind: "network", host: host, retries: 3})
}

e := catch(connect("db.local"))
io.println(e.message, "|", e.kind, "|", e.host, e.retries)
```

Throwing something that is not an error makes one: a string is the message, an object gives its fields as above (with `message` as the message), and any other value is kept as the field `value`. 

```evie
e := catch {
    throw {kind: "http", code: 404, message: "no such page"}
}
io.println(e is error, e.kind, e.code, e.message)
```

### Catching Errors
`catch(expr)` runs an expression and gives back its value, or the error it raised. `catch { ... }` does the same for a block of statements, and is `nil` when the block finishes without an error. A `return`, `break` or `continue` inside the block works as it would outside it.

```evie
fn divide(a, b) {
    if b == 0 {
        throw error("division by zero")
    }
    return a / b
}

result := catch(divide(10, 0))
if result is error {
    io.println("failed:", result.message, "at line", result.line)
}

var config := { theme: "light" }
failure := catch {
    text := fs.readText("app.json")   // there is no such file here
    config = json.decode(text)
}
io.println(failure.kind, "- keeping", config)
```

### What an Error Holds

| field | is |
| :-- | :-- |
| `message` | what went wrong |
| `kind` | the sort of failure, such as `"notFound"`; `"error"` unless one was given |
| `cause` | the error, or other value, this one was raised because of; `nil` when there is none |
| `file`, `line`, `column` | where it was thrown |
| `trace` | the functions that were running, from the innermost outwards, each with its position |
| any other | the fields it was given, as `e.path` above; `e.path?` tests for one |

Errors are values: they can be stored, passed around and thrown again. Throwing a caught error keeps its original position and trace.

### Kinds
The kind is how code tells failures apart, without depending on the wording of a message. Evie and its standard library use these:

| kind | for |
| :-- | :-- |
| `"type"` | a value of the wrong type, a call with the wrong number of arguments, a constant assigned |
| `"value"` | the right type but an unusable value, as in `number("two")` |
| `"range"` | an index outside an array, string or buffer |
| `"member"` | a field, key, method or package member that does not exist |
| `"notFound"`, `"exists"`, `"permission"`, `"io"` | the `fs` package: a missing file, one that already exists, access not allowed, any other failure; the error's `path` names the file |
| `"timeout"` | `await.timeout` that ran out of time |
| `"cancelled"` | a task that was cancelled |
| `"syntax"` | text that does not parse, for `json.decode` and `time.parse` |
| `"stackOverflow"` | too many calls running at once, almost always recursion that never stops; the limit is 10,000 unless the host sets another, and these pages set 500 |
| `"error"` | everything else, and errors made without a kind |

Your own kinds work the same way:

```go
fn load(path) {
    text := catch(fs.readText(path))
    if text is error {
        throw error("cannot load the config", {kind: "config", path: path, cause: text})
    }
    return json.decode(text)
}

e := catch(load("app.json"))
if e is error && e.cause.kind == "notFound" {
    io.println("no config at", e.path, "- using the defaults")
}
```

### Uncaught Errors
Uncaught errors reach the host with the same information. The `evie` command prints them with their kind, unless it is `"error"`, the offending line, the span underlined and labelled, related places, a hint when one applies, and the trace. Run this one:

```evie error
package main imports("io")

fn average(values) {
    var sum := 0
    for v in values {
        sum += v
    }
    return sum / values.len()
}

fn report(values) {
    io.println("average:", average(values))
}

fn main() {
    report([4, 8, "15"])
}
```

A Go host gets the same rendering from any error that implements `Diagnostic() *diag.Report`: `report.Render(diag.Colors)` for a terminal, `diag.Palette{}` for plain text, and `err.Error()` for the one-line form with the location in parentheses. The host also reads an error's kind, fields and cause, and gives errors its own (see Go Host Embedding).
