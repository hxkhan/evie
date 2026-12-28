---
title: Starting a task
section: Concurrency
ref: Spawning Tasks | concurrency-go-await-task#spawning-tasks-go
ref: Awaiting Tasks | concurrency-go-await-task#awaiting-tasks-await
---
`go` in front of a call starts it as a task and returns at once with a handle. The program carries on, and `await` waits for the task and gives you what it returned.

```evie
package main imports("io", "time")

fn brew(drink, ms) {
    time.wait(ms)
    return `{drink} is ready`
}

fn main() {
    tea := go brew("tea", 200)
    io.println("ordered, doing other things meanwhile")
    io.println(await tea)
}
```

## Your turn
- Order a coffee that takes 100 ms as well, and await both. The whole program still takes about 200 ms: look at the time next to **Output**.
- Print `tea.done()` before and after the `await`.

```evie solution
package main imports("io", "time")

fn brew(drink, ms) {
    time.wait(ms)
    return `{drink} is ready`
}

fn main() {
    tea := go brew("tea", 200)
    coffee := go brew("coffee", 100)
    io.println("tea done yet:", tea.done())
    io.println(await coffee)
    io.println(await tea)
    io.println("tea done now:", tea.done())
}
```
