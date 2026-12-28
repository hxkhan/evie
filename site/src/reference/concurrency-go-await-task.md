Evie provides built-in cooperative concurrency inspired by Go goroutines and JavaScript async/await.

Every example on this page runs. Under its output, a program that starts tasks draws **who ran when**: a lane for each task, with a bar wherever it was running.

### Spawning Tasks (`go`)
Use the `go` keyword followed by a function call to run it concurrently:

```evie run
package main imports("io", "time")

fn fetch(name) {
    time.wait(50)   // stands in for a request
    return `{name} loaded`
}

fn main() {
    task := go fetch("profile")
    io.println("started, and carrying on")

    // a function written in place can be started the same way
    inline := go fn() {
        return fetch("settings")
    }()

    io.println(await task)
    io.println(await inline)
}
```

### Awaiting Tasks (`await`)
`await` pauses the current fiber until the task completes and unwraps the result:

```evie run
package main imports("io", "time")

fn slow() {
    time.wait(30)
    return 42
}

fn main() {
    task := go slow()
    io.println(await task)   // waits, then 42
    io.println(await task)   // at once: a task remembers its result
    io.println(await 7)      // not a task, so it is just 7
}
```
- Awaiting the same task again gives the remembered result without running anything twice.
- Awaiting a value that is not a task gives the value back.

### Multi-Task Concurrency (`await.all`, `await.any`, `await.race`, `await.timeout`)
```evie run
package main imports("io", "time")

fn fetch(name, ms) {
    time.wait(ms)
    return name
}

fn main() {
    a := go fetch("a", 60)
    b := go fetch("b", 20)

    // every result, in the order the tasks were passed; an array works too
    io.println(await.all(a, b))

    // the first to succeed; failures are passed over unless all fail
    io.println(await.any(go fetch("slow", 40), go fetch("fast", 10)))

    // the first to settle, whether it succeeded or failed
    io.println(await.race(go fetch("slow", 40), go fetch("fast", 10)))

    // a deadline in milliseconds: the task is cancelled and an error thrown
    late := catch(await.timeout(go fetch("late", 200), 30))
    io.println(late.kind)
}
```

### Task Methods
```evie run
package main imports("io", "time")

fn work() {
    time.wait(20)
    return "finished"
}

fn main() {
    t := go work()
    io.println(t.done())     // false: still running (also isDone)
    io.println(t.await())    // the method form of await
    io.println(t.done())     // true
    io.println(t.result())   // its result, or nil
    io.println(t.error())    // its error, or nil

    stuck := go time.wait(10000)
    stuck.cancel()           // asks the task to stop
    io.println(catch(await stuck).kind)
}
```

### Shared State
Only one fiber of an instance executes Evie code at a time. The rule for when it hands over is short: **a fiber yields only when it waits**. That happens in exactly three places:

- it **awaits** a task, in any form (`await t`, `await.all`, `await.any`, `await.race`, `await.timeout`, `t.await()`);
- it **finishes**, by returning or throwing;
- it calls a function that **waits on the outside world**: `time.wait`, `io.prompt`, `io.readln` and the `fs` functions that touch the disk. The Standard Library tables mark these **yields**; no other standard function yields. A Go host can add its own (see `Blocking` under Go Host Embedding).

Nothing else hands over: arithmetic, assignments, method calls, `go` itself, `io.println`, `json`, `math`. A call to one of your own functions yields only if it reaches one of the three places, as a helper that calls `time.wait` does. Between those points a fiber runs uninterrupted, so shared variables, arrays, objects and classes never need locks:

```evie run
package main imports("io")

var counter := 0

fn worker(n) {
    var left := n
    while left > 0 {
        counter += 1 // never lost: no other fiber runs until this one awaits
        left -= 1
    }
}

fn main() {
    await.all(go worker(500), go worker(500))
    io.println(counter) // always 1000
}
```

- **No data races**: a script cannot corrupt memory or crash the host by sharing values between tasks.
- **Cooperative handover**: a task spawned with `go` starts running when the current fiber yields: it awaits, finishes, or calls a function that waits.
- **First come, first served**: fibers take turns in the order they became ready. Tasks start in the order they were spawned, and a fiber that yields goes behind every fiber already waiting, so `time.wait(0)` lets all of them run before it continues.
- **Parallelism across instances**: to use several cores, a host runs several `vm.Instance`s. Each has its own heap; nothing is shared between them.

### Atomic Blocks
A wait can hide inside any call, so a check and the update that depends on it can be split by other tasks when a function in between waits. `atomic { ... }` keeps every other task out until the block ends, even while it waits: `time.wait`, `io.readln` and the `fs` functions inside it wait without handing over, the way a synchronous call would.

```go
package main imports("io", "time")

var balance := 100

fn audit() { time.wait(10) } // stands in for writing a log entry

fn withdraw(amount) {
    atomic {
        if balance >= amount {
            audit() // waits, but no other withdrawal gets in
            balance -= amount
            return true
        }
    }
    return false
}

fn main() {
    results := await.all([1, 2, 3, 4, 5].map(fn(_) => go withdraw(30)))
    io.println(results.filter(fn(ok) => ok).len(), "of 5 went through, leaving", balance) // 3 of 5, leaving 10
}
```

- **Every other task waits**: tasks that are ready, and tasks started with `go` inside the block, run once it ends. Keep blocks short, since a long wait inside one holds up the whole instance.
- **No awaiting tasks**: a task could never finish while the block keeps it out, so `await` written inside the block is a compile error, and awaiting a task in a function called from it raises an error. Await the task after the block.
- **Any way out ends it**: `return`, `break`, `continue` and errors all end the block, and blocks nest.
- **Stopping still works**: `Interrupt` and context deadlines stop a wait inside the block as anywhere else.
