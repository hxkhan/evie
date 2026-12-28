---
title: Shared state, no locks
section: Concurrency
ref: Shared State | concurrency-go-await-task#shared-state
---
Two tasks add to the same counter 500 times each, and the answer is always 1000. Only one task runs at a time, and a task hands over only when it waits, so nothing can cut in between reading `counter` and writing it.

```evie
package main imports("io", "time")

var counter := 0

fn worker(n) {
    var i := 0
    while i < n {
        current := counter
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
- Break it. Put `time.wait(0)` between reading `current` and writing `counter`, so each task hands over in the middle. What does it print now, and why?

```evie solution
package main imports("io", "time")

var counter := 0

fn worker(n) {
    var i := 0
    while i < n {
        current := counter
        time.wait(0) // the other task runs here and reads the same value
        counter = current + 1
        i += 1
    }
}

fn main() {
    await.all(go worker(500), go worker(500))
    io.println(counter, "- half the additions were lost")
}
```
