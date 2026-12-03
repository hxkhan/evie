package evie_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/hxkhan/evie"
)

// atomic keeps every other task out until the block ends, even while the
// block waits, so a check and the update that depends on it cannot be split
func TestAtomicKeepsTasksOut(t *testing.T) {
	bank := `
	package main imports("time")
	var balance := 100
	fn pause() { time.wait(5) }
	fn withdraw(amount) {
		atomic {
			if balance >= amount {
				pause()
				balance -= amount
				return true
			}
		}
		return false
	}
	fn main() {
		results := await.all([1, 2, 3, 4, 5].map(fn(_) => go withdraw(30)))
		return [results.filter(fn(ok) => ok).len(), balance]
	}
	`
	if got := run(t, bank).String(); got != "[3, 10]" {
		t.Fatalf("withdrawals and balance: %s", got)
	}

	// a waiting task gets in only after the block, and nested blocks end together
	order := `
	package main imports("time", "io")
	var log := []
	fn other() { log.push("other") }
	fn main() {
		go other()
		atomic {
			log.push("a")
			time.wait(10)
			atomic { time.wait(0) }
			log.push("b")
		}
		time.wait(0)
		return log
	}
	`
	if got := run(t, order).String(); got != `["a", "b", "other"]` {
		t.Fatalf("ran in order %s", got)
	}
}

// leaving the block any way at all ends it, so later waits hand over again
func TestAtomicEndsOnEveryExit(t *testing.T) {
	code := `
	package main imports("time")
	var log := []
	fn other(name) { log.push(name) }
	fn returns() {
		atomic { return 1 }
	}
	fn main() {
		for i in [1, 2, 3] {
			atomic {
				if i == 1 { continue }
				if i == 2 { break }
			}
		}
		go other("after break")
		time.wait(0)

		catch { atomic { throw error("out") } }
		go other("after throw")
		time.wait(0)

		returns()
		go other("after return")
		time.wait(0)
		return log
	}
	`
	if got := run(t, code).String(); got != `["after break", "after throw", "after return"]` {
		t.Fatalf("log %s", got)
	}
}

// an await written in the block is a compile error; one reached through a
// call raises an error every time, even for a task that has finished
func TestAtomicRejectsAwait(t *testing.T) {
	for _, await := range []string{"await t", "await.all(t)", "await.any(t)", "await.race(t)", "await.timeout(t, 10)"} {
		_, err := runCode("package main\nfn f() { return 1 }\nfn main() {\n\tt := go f()\n\tatomic { x := " + await + " }\n}")
		if err == nil || !strings.Contains(err.Error(), "cannot await inside atomic") {
			t.Errorf("%s: %v", await, err)
		}
	}

	for _, await := range []string{"await t", "t.await()", "await.all(t)[0]", "await.any(t)", "await.race(t)", "await.timeout(t, 10)"} {
		code := `
		package main
		fn f() { return 1 }
		fn wait(t) { return ` + await + ` }
		fn main() {
			t := go f()
			await t // settled, so only atomic can make the next await fail
			err := catch { atomic { wait(t) } }
			return [err.message, err.kind, wait(t)]
		}
		`
		if got := run(t, code).String(); got != `["cannot await a task inside atomic", "error", 1]` {
			t.Errorf("%s: %s", await, got)
		}
	}

	// awaiting a value that is not a task does not wait, so it is fine
	if got := run(t, "package main\nfn id(x) { return await x }\nfn main() { atomic { return id(7) } }").String(); got != "7" {
		t.Fatalf("identity await: %s", got)
	}
}

// a deadline still stops a wait inside atomic
func TestAtomicWaitStops(t *testing.T) {
	eng := evie.New()
	defer eng.Close()
	if _, err := eng.Eval(`package main imports("time")
		fn stuck() { atomic { time.wait(60000) } }`); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := eng.CallContext(ctx, "main.stuck")
	if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) > 5*time.Second {
		t.Fatalf("got %v after %v", err, time.Since(start))
	}
}

func TestAtomicSyntax(t *testing.T) {
	if _, err := runCode("package main\nfn main() { atomic return }"); err == nil || !strings.Contains(err.Error(), "expected '{' after atomic") {
		t.Fatalf("missing brace: %v", err)
	}
	if _, err := runCode("package main\nfn main() { atomic := 1 }"); err == nil {
		t.Fatal("atomic should be reserved")
	}
}
