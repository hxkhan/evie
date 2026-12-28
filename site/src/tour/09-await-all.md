---
title: Waiting for several
section: Concurrency
ref: await.all, await.any, await.race, await.timeout | concurrency-go-await-task#multi-task-concurrency-await-all-await-any-await-race-await-timeout
ref: Task Methods | concurrency-go-await-task#task-methods
---
`await.all` waits for every task and gives you their results in the order you passed them.

Run it. **orders** finishes first, yet **users** is still printed first.

```evie
package main imports("io", "time")

fn fetch(name, ms) {
    time.wait(ms)
    return `{name} ready after {ms}ms`
}

fn main() {
    users := go fetch("users", 120)
    orders := go fetch("orders", 80)
    for line in await.all(users, orders) {
        io.println(line)
    }
}
```

## Your turn
- Print `await.race(users, orders)` in place of the loop. Who wins?
- Give up on `users` after 100 ms with `await.timeout(users, 100)`, and `catch` the error it throws.

```evie solution
package main imports("io", "time")

fn fetch(name, ms) {
    time.wait(ms)
    return `{name} ready after {ms}ms`
}

fn main() {
    users := go fetch("users", 120)
    orders := go fetch("orders", 80)
    io.println("first:", await.race(users, orders))

    slow := catch(await.timeout(users, 20))
    if slow is error {
        io.println("gave up:", slow.message)
    }
}
```
