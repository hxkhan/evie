package vm

// TaskEventKind says what happened to a task
type TaskEventKind int

const (
	TaskStarted  TaskEventKind = iota // go started it, and it waits for its turn
	TaskRunning                       // it has the instance to itself and runs
	TaskWaiting                       // it gave the instance up: it awaits, sleeps or waits on the outside world
	TaskFinished                      // it returned or failed
)

func (k TaskEventKind) String() string {
	switch k {
	case TaskStarted:
		return "started"
	case TaskRunning:
		return "running"
	case TaskWaiting:
		return "waiting"
	default:
		return "finished"
	}
}

// TaskEvent is one step in the life of a task, for Options.OnTask. Task 0 is
// the code the host ran or called; the tasks that go starts are numbered from
// 1 in the order they were started.
type TaskEvent struct {
	Kind   TaskEventKind
	Task   int
	Parent int    // with TaskStarted: the task that started this one
	Name   string // with TaskStarted: the function it runs
}

// trace reports an event of the fiber's task, when anyone listens
func (fbr *fiber) trace(kind TaskEventKind) {
	if on := fbr.vm.rt.onTask; on != nil {
		on(TaskEvent{Kind: kind, Task: fbr.task})
	}
}

// traceStart numbers a task that go is starting and reports it; the number is
// 0, and nothing is reported, when nobody listens
func (vm *Instance) traceStart(parent *fiber, name string) int {
	on := vm.rt.onTask
	if on == nil {
		return 0
	}
	id := int(vm.rt.taskSeq.Add(1))
	on(TaskEvent{Kind: TaskStarted, Task: id, Parent: parent.task, Name: name})
	return id
}

// finishTask gives the runner back as a task ends, reporting the end in
// place of the wait that unlock would report
func (fbr *fiber) finishTask() {
	fbr.running = false
	fbr.trace(TaskFinished)
	fbr.vm.rt.release()
}
