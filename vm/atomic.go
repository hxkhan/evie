package vm

import "github.com/hxkhan/evie/ast"

// emitAtomic compiles `atomic { ... }`: no other task of the instance runs
// until the block ends. A function that waits on the outside world, such as
// time.wait, keeps the runner while it waits, so the block finishes as one
// step. Awaiting a task is an error inside it, since the task could never run.
func (vm *Instance) emitAtomic(node ast.Atomic) instruction {
	if at := awaitIn(node.Action); at != nil {
		panic(vm.compileErrorAt(at, "cannot await inside atomic").withHint(awaitInAtomicHint))
	}
	action := vm.compile(node.Action)

	return func(fbr *fiber) (Value, exception) {
		fbr.atomic++
		defer func() { fbr.atomic-- }() // also when the block returns, breaks or throws
		return action(fbr)
	}
}

const awaitInAtomicHint = "no other task runs until the atomic block ends, so the task could never finish; await it after the block"

// awaitIn finds an await written in node, outside the functions and classes it
// declares, whose code runs later and on its own
func awaitIn(node ast.Node) (found ast.Node) {
	ast.Walk(node, func(n ast.Node) bool {
		if found != nil {
			return false
		}
		switch n.(type) {
		case ast.Await, ast.AwaitAll, ast.AwaitAny, ast.AwaitRace, ast.AwaitTimeout:
			found = n
			return false
		case ast.Fn, ast.ClassDefinition:
			return false
		}
		return true
	})
	return found
}

// awaitInAtomic is the error for awaiting a task in a function called from an
// atomic block. It is raised whether or not the task has settled, so that the
// outcome does not depend on timing.
func awaitInAtomic() exception {
	e := Errorf(KindError, "cannot await a task inside atomic")
	e.Hint = awaitInAtomicHint
	return e
}

// awaitsInAtomic reports whether fbr is inside an atomic block and tasks holds a task
func awaitsInAtomic(fbr *fiber, tasks []*Task) bool {
	if fbr.atomic == 0 {
		return false
	}
	for _, t := range tasks {
		if t != nil {
			return true
		}
	}
	return false
}
