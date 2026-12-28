# Getting started

## Prerequisites
- Go 1.27+ installed ([go.dev/doc/install](https://go.dev/doc/install))

## Install or Build
```bash
# Install the CLI directly with Go
go install github.com/hxkhan/evie/evie@latest

# Or clone and build from source
git clone https://github.com/hxkhan/evie.git
cd evie
go build ./evie

# Start an interactive REPL (multi-line input, persistent state, :help for commands)
./evie

# Run an example
./evie ./examples/fib.ev

# Ctrl+C stops a running script with an error that shows where it was; press it again to exit at once

# Run code without a file; the standard packages it names are imported for it
./evie -e 'math.sqrt(2)'
./evie -e 'for w in "go evie go".fields() { io.println(w.toUpper()) }'

# Inspect compiled packages, globals, classes, slots, escapes and closure captures without running main
./evie -dump ./examples/captures.ev

# Report syntax and compile errors without running anything; exit status 1 when there are any
./evie -check ./examples/fib.ev

# Print how long a program took, parsing and compiling included
./evie -t ./examples/go.ev

# Print the version (also -v), or the commit the binary was built from
./evie --version
```

## Editor Support
The [VS Code extension](https://marketplace.visualstudio.com/items?itemName=hxkhan.evie-lang) shows errors as you type, and offers go to definition, find all references, hover, completion and an outline. Its analysis is Evie's own compiler, compiled to WebAssembly, so it needs nothing else installed. Install it by searching for **Evie Programming Language** in the Extensions view, or from the command line:

```bash
code --install-extension hxkhan.evie-lang
```

Its source is in [extensions/vscode](../extensions/vscode). Other tools can use the [analysis](https://pkg.go.dev/github.com/hxkhan/evie/analysis) package directly.

## Run Tests
```bash
go test ./...
go vet ./...
```
