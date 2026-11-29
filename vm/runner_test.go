package vm

import (
	"slices"
	"sync"
	"testing"
)

// TestRunnerExcludes hammers the runner from many goroutines at once, mixing
// waiters, scheduled starts and yields, and checks that only one ever holds it
func TestRunnerExcludes(t *testing.T) {
	var r runner
	var held, count int
	var wg sync.WaitGroup
	enter := func() {
		held++
		if held != 1 {
			t.Errorf("%d holders at once", held)
		}
		count++
		held--
	}
	for range 16 {
		wg.Go(func() {
			for range 2000 {
				r.acquire()
				enter()
				r.release()
			}
		})
	}
	r.acquire()
	for range 2000 {
		wg.Add(1)
		r.schedule(func() {
			defer wg.Done()
			enter()
			r.release()
		})
		r.release() // a yield: the line runs, then this goroutine again
		r.acquire()
	}
	r.release()
	wg.Wait()
	if want := 16*2000 + 2000; count != want {
		t.Fatalf("ran %d times, want %d", count, want)
	}
	if r.state.Load() != runnerFree || r.head != 0 || len(r.line) != 0 {
		t.Fatalf("runner left in state %d with %d in line", r.state.Load(), len(r.line)-r.head)
	}
}

// TestRunnerOrder checks that scheduled starts run first come first served and
// that a holder that gives the runner back goes behind them
func TestRunnerOrder(t *testing.T) {
	var r runner
	var order []int
	var wg sync.WaitGroup
	r.acquire()
	for i := range 100 {
		wg.Add(1)
		r.schedule(func() {
			defer wg.Done()
			order = append(order, i)
			r.release()
		})
	}
	r.release()
	r.acquire()
	order = append(order, -1)
	r.release()
	wg.Wait()

	want := make([]int, 0, 101)
	for i := range 100 {
		want = append(want, i)
	}
	want = append(want, -1)
	if !slices.Equal(order, want) {
		t.Fatalf("ran in order %v", order)
	}
}
