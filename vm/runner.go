package vm

import (
	"sync"
	"sync/atomic"
)

// runner is held by whoever is executing evie code on an instance. Unlike a
// sync.Mutex it is fair: it goes to whoever asked for it first, and a fiber
// that gives it back while others wait goes to the back of the line, so a yield
// always lets the waiting fibers run. Taking a free runner and giving one back
// that nobody waits for are a single atomic operation each.
type runner struct {
	state atomic.Int32 // runnerFree, runnerHeld or runnerQueued
	mu    sync.Mutex   // guards line and head
	line  []turn
	head  int // line[head:] are waiting, first in line first
}

const (
	runnerFree   = iota
	runnerHeld   // held, nobody waits
	runnerQueued // held, and line has waiters
)

// turn is a place in line: a goroutine that waits to be woken, or a task whose
// goroutine is started only once the runner is its, so tasks that wait in
// line cost no goroutine and need no wake-up
type turn struct {
	wake  chan struct{}
	start func()
}

// wakers are the channels goroutines wait on; each has room for one wake-up,
// so handing the runner over never blocks
var wakers = sync.Pool{New: func() any { return make(chan struct{}, 1) }}

// acquire takes the runner, waiting for everyone in line before it
func (r *runner) acquire() {
	if r.state.CompareAndSwap(runnerFree, runnerHeld) {
		return
	}
	wake := wakers.Get().(chan struct{})
	if r.enqueue(turn{wake: wake}) {
		<-wake
	}
	wakers.Put(wake)
}

// schedule runs start on a goroutine of its own, holding the runner, once
// everyone already in line has had their turn
func (r *runner) schedule(start func()) {
	if r.state.CompareAndSwap(runnerFree, runnerHeld) || !r.enqueue(turn{start: start}) {
		go start()
	}
}

// enqueue puts t at the back of the line. It reports false, with t not in
// line, when the runner turned out to be free and is now held for t.
func (r *runner) enqueue(t turn) bool {
	r.mu.Lock()
	for {
		switch r.state.Load() {
		case runnerFree:
			if r.state.CompareAndSwap(runnerFree, runnerHeld) {
				r.mu.Unlock()
				return false
			}
			continue
		case runnerHeld:
			// a release that sees runnerQueued waits for mu, so it finds t
			if !r.state.CompareAndSwap(runnerHeld, runnerQueued) {
				continue
			}
		}
		break
	}
	if r.head > 0 && len(r.line) == cap(r.line) {
		// reuse the room in front instead of growing a line that never empties
		n := copy(r.line, r.line[r.head:])
		clear(r.line[n:])
		r.line, r.head = r.line[:n], 0
	}
	r.line = append(r.line, t)
	r.mu.Unlock()
	return true
}

// release gives the runner to the first in line, or frees it
func (r *runner) release() {
	if r.state.CompareAndSwap(runnerHeld, runnerFree) {
		return
	}
	r.mu.Lock()
	next := r.line[r.head]
	r.line[r.head] = turn{}
	r.head++
	if r.head == len(r.line) {
		r.line, r.head = r.line[:0], 0
		r.state.Store(runnerHeld) // held now by next
	}
	r.mu.Unlock()
	if next.start != nil {
		go next.start()
	} else {
		next.wake <- struct{}{}
	}
}
