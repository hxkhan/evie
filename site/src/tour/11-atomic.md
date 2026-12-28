---
title: Atomic blocks
section: Concurrency
ref: Atomic Blocks | concurrency-go-await-task#atomic-blocks
---
This is the broken counter from the last step: each task waits between reading and writing, so they overwrite each other and half the additions are lost.

`atomic { ... }` keeps every other task out until the block ends, even while it waits.

```evie
package main imports("io", "time")

var counter := 0

fn worker(n) {
    var i := 0
    while i < n {
        current := counter
        time.wait(0)
        counter = current + 1
        i += 1
    }
}

fn main() {
    await.all(go worker(500), go worker(500))
    io.println(counter)
}
```

## Your turn
- Wrap the three lines that read, wait and write in `atomic { }`, and get 1000 back.

```evie solution
package main imports("io", "time")

var counter := 0

fn worker(n) {
    var i := 0
    while i < n {
        atomic {
            current := counter
            time.wait(0)
            counter = current + 1
        }
        i += 1
    }
}

fn main() {
    await.all(go worker(500), go worker(500))
    io.println(counter)
}
```
