package evie

import (
	"slices"
	"testing"

	"github.com/hxkhan/evie/vm"
)

// OnTask is told when go starts a task, each time a task gets the instance or
// gives it up, and when it ends.
func TestOnTask(t *testing.T) {
	var events []vm.TaskEvent
	eng := New(Options{OnTask: func(e vm.TaskEvent) { events = append(events, e) }})
	defer eng.Close()

	if _, err := eng.Eval(`
	package main imports("time")
	fn nap(ms) { time.wait(ms) }
	fn main() {
		a := go nap(2)
		await a
	}
	`); err != nil {
		t.Fatal(err)
	}
	if _, err := eng.Call("main.main"); err != nil {
		t.Fatal(err)
	}
	eng.Wait()
	if len(events) == 0 {
		t.Fatal("no events")
	}

	var nap []vm.TaskEventKind
	firstRun, mainWaits := -1, -1
	for i, e := range events {
		switch {
		case e.Task == 1:
			nap = append(nap, e.Kind)
			if e.Kind == vm.TaskStarted && (e.Name != "nap" || e.Parent != 0) {
				t.Errorf("nap started as %+v", e)
			}
			if e.Kind == vm.TaskRunning && firstRun < 0 {
				firstRun = i
			}
		case e.Task == 0 && e.Kind == vm.TaskWaiting && mainWaits < 0 && len(nap) > 0:
			mainWaits = i
		case e.Task > 1:
			t.Errorf("an event of a task nobody started: %+v", e)
		}
	}
	// it starts, runs until it waits for the timer, runs again and ends
	want := []vm.TaskEventKind{vm.TaskStarted, vm.TaskRunning, vm.TaskWaiting, vm.TaskRunning, vm.TaskFinished}
	if !slices.Equal(nap, want) {
		t.Errorf("the task went through %v, want %v", nap, want)
	}
	if mainWaits < 0 || mainWaits > firstRun {
		t.Errorf("main gave the instance up at event %d, the task first ran at %d: %v", mainWaits, firstRun, events)
	}
	if last := events[len(events)-1]; last.Task != 0 || last.Kind != vm.TaskWaiting {
		t.Errorf("the run ended with %+v", last)
	}
}
