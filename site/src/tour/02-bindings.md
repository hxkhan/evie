---
title: Bindings that stay put
section: Basics
expect: error
ref: Bindings & Mutability | bindings-mutability
---
This program fails, on purpose. A name bound with `:=` can never be given another value, so a reader of your code never has to wonder whether it changed.

Run it and read the error. It underlines the exact code and says how to fix it.

```evie
package main imports("io")

fn main() {
    total := 10
    total = total + 5
    io.println(total)
}
```

## Your turn
- Do what the error suggests, so the program prints 15.
- Shorten line 5 to `total += 5`.

```evie solution
package main imports("io")

fn main() {
    var total := 10
    total += 5
    io.println(total)
}
```
