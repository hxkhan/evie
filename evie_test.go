package evie_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hxkhan/evie"
	"github.com/hxkhan/evie/diag"
	"github.com/hxkhan/evie/vm"
)

// Helper to run code and assert it completes successfully
func run(t *testing.T, code string) vm.Value {
	t.Helper()
	val, err := runCode(code)
	if err != nil {
		t.Fatalf("Execution failed: %v\nCode:\n%s", err, code)
	}
	return val
}

// Helper to evaluate Evie code and return the result value or error. It does
// not recover panics: nothing a script does may panic across the host boundary,
// and a panic here must fail the test.
func runCode(code string) (resVal vm.Value, retErr error) {
	trimmed := strings.TrimSpace(code)
	script := code
	if !strings.HasPrefix(trimmed, "package ") {
		if !strings.Contains(code, "return ") {
			script = fmt.Sprintf("package main imports(\"io\")\nfn main() {\n\treturn %s\n}", code)
		} else {
			script = fmt.Sprintf("package main imports(\"io\")\nfn main() {\n%s\n}", code)
		}
	}

	bundle, err := evie.ParseSource("", []byte(script))
	if err != nil {
		return vm.Value{}, err
	}
	return evie.New().RunBundle(context.Background(), bundle)
}

func assertNumber(t *testing.T, val vm.Value, expected float64) {
	t.Helper()
	n, ok := val.AsFloat64()
	if !ok {
		t.Fatalf("expected number %v, got %s (%v)", expected, val.TypeOf(), val)
	}
	if n != expected {
		t.Fatalf("expected number %v, got %v", expected, n)
	}
}

func assertBool(t *testing.T, val vm.Value, expected bool) {
	t.Helper()
	b, ok := val.AsBool()
	if !ok {
		t.Fatalf("expected bool %v, got %s (%v)", expected, val.TypeOf(), val)
	}
	if b != expected {
		t.Fatalf("expected bool %v, got %v", expected, b)
	}
}

func assertString(t *testing.T, val vm.Value, expected string) {
	t.Helper()
	s, ok := val.AsString()
	if !ok {
		t.Fatalf("expected string %q, got %s (%v)", expected, val.TypeOf(), val)
	}
	if s != expected {
		t.Fatalf("expected string %q, got %q", expected, s)
	}
}

func TestArithmetic(t *testing.T) {
	assertNumber(t, run(t, "1 + 2"), 3)
	assertNumber(t, run(t, "10 - 4"), 6)
	assertNumber(t, run(t, "3 * 7"), 21)
	assertNumber(t, run(t, "20 / 4"), 5)
	assertNumber(t, run(t, "10 % 3"), 1)
	assertNumber(t, run(t, "2 + 3 * 4"), 14)
	assertNumber(t, run(t, "(2 + 3) * 4"), 20)
	assertNumber(t, run(t, "-5 + +10"), 5)
}

func TestComparisonsAndLogic(t *testing.T) {
	assertBool(t, run(t, "10 == 10"), true)
	assertBool(t, run(t, "10 != 20"), true)
	assertBool(t, run(t, "10 != 10"), false)
	assertBool(t, run(t, "10 < 20"), true)
	assertBool(t, run(t, "20 <= 20"), true)
	assertBool(t, run(t, "30 > 20"), true)
	assertBool(t, run(t, "30 >= 30"), true)
	assertBool(t, run(t, "true && true"), true)
	assertBool(t, run(t, "true && false"), false)
	assertBool(t, run(t, "true || false"), true)
	assertBool(t, run(t, "false || false"), false)
	assertBool(t, run(t, "!false"), true)
	assertBool(t, run(t, "!true"), false)
	assertBool(t, run(t, "!nil"), true)
	assertBool(t, run(t, "nil == nil"), true)
	assertBool(t, run(t, "true != false"), true)

	compound := `
	a := true
	b := false
	return !b && (a || b)
	`
	assertBool(t, run(t, compound), true)
}

func TestVariablesAndScoping(t *testing.T) {
	code1 := `
	x := 42
	return x
	`
	assertNumber(t, run(t, code1), 42)

	code2 := `
	var x := 10
	x = 20
	return x
	`
	assertNumber(t, run(t, code2), 20)

	code3 := `
	var x := 10
	x += 5
	x *= 2
	x -= 4
	x /= 2
	return x
	`
	assertNumber(t, run(t, code3), 13)
}

func TestControlFlow(t *testing.T) {
	codeIf := `
	x := 10
	if x > 5 {
		return 1
	} else {
		return 0
	}
	`
	assertNumber(t, run(t, codeIf), 1)

	codeWhile := `
	var i := 0
	var sum := 0
	while i < 10 {
		sum += i
		i += 1
	}
	return sum
	`
	assertNumber(t, run(t, codeWhile), 45)

	codeBreakContinue := `
	var i := 0
	var sum := 0
	while true {
		i += 1
		if i % 2 == 0 {
			continue
		}
		if i > 5 {
			break
		}
		sum += i
	}
	return sum
	`
	// odds: 1 + 3 + 5 = 9, then at 7 it breaks
	assertNumber(t, run(t, codeBreakContinue), 9)
}

func TestFunctionsAndClosures(t *testing.T) {
	codeNamedFn := `
	package main
	fn add(a, b) {
		return a + b
	}
	fn main() {
		return add(17, 25)
	}
	`
	assertNumber(t, run(t, codeNamedFn), 42)

	codeRecursion := `
	package main
	fn fib(n) {
		if n <= 1 {
			return n
		}
		return fib(n - 1) + fib(n - 2)
	}
	fn main() {
		return fib(8)
	}
	`
	assertNumber(t, run(t, codeRecursion), 21)

	codeClosure := `
	package main
	fn makeMultiplier(factor) {
		return fn(x) {
			return x * factor
		}
	}
	fn main() {
		triple := makeMultiplier(3)
		return triple(7)
	}
	`
	assertNumber(t, run(t, codeClosure), 21)
}

func TestArrays(t *testing.T) {
	codeLit := `
	arr := [10, 20, 30]
	return arr[0] + arr[1] + arr[2]
	`
	assertNumber(t, run(t, codeLit), 60)

	codeNegativeIndex := `
	arr := [10, 20, 30]
	return arr[-1]
	`
	assertNumber(t, run(t, codeNegativeIndex), 30)

	codeSubscriptAssign := `
	arr := [1, 2, 3]
	arr[1] = 50
	arr[-1] = 100
	return arr[0] + arr[1] + arr[2]
	`
	assertNumber(t, run(t, codeSubscriptAssign), 151)

	codeExistence := `
	arr := [1, 2, 3]
	return arr[0]? && arr[2]? && !arr[10]?
	`
	assertBool(t, run(t, codeExistence), true)

	codeNested := `
	m := [
		[1, 2],
		[3, 4],
	]
	return m[0][1] + m[1][0]
	`
	assertNumber(t, run(t, codeNested), 5)

	codeJoin := `
	arr := ["apple", "banana", "cherry"]
	return arr.join(", ")
	`
	assertString(t, run(t, codeJoin), "apple, banana, cherry")

	// Array is check
	assertBool(t, run(t, "[1, 2, 3] is array"), true)
	assertBool(t, run(t, `"hello" is array`), false)

	// Array len
	assertNumber(t, run(t, "[10, 20, 30, 40].len()"), 4)
	assertNumber(t, run(t, "[].len()"), 0)

	// Array push and append
	codePush := `
	arr := [1, 2]
	arr.push(3)
	arr.append(4)
	return arr.len() == 4 && arr[-1] == 4
	`
	assertBool(t, run(t, codePush), true)

	// Array pop
	codePop := `
	arr := [10, 20, 30]
	p := arr.pop()
	return p == 30 && arr.len() == 2
	`
	assertBool(t, run(t, codePop), true)

	// Array pop on empty returns nil
	codePopEmpty := `
	arr := []
	return arr.pop() == nil
	`
	assertBool(t, run(t, codePopEmpty), true)

	// Array slice
	codeSlice := `
	arr := [10, 20, 30, 40, 50]
	s1 := arr.slice(1, 4)
	s2 := arr.slice(1, -1)
	return s1.len() == 3 && s1[0] == 20 && s1[-1] == 40 && s2.len() == 3 && s2[-1] == 40
	`
	assertBool(t, run(t, codeSlice), true)

	// Array filter
	codeFilter := `
	arr := [1, 2, 3, 4, 5, 6]
	evens := arr.filter(fn(x) => x % 2 == 0)
	return evens.len() == 3 && evens[0] == 2 && evens[1] == 4 && evens[2] == 6
	`
	assertBool(t, run(t, codeFilter), true)

	// Array contains
	codeContains := `
	arr := ["cat", "dog", "bird"]
	return arr.contains("dog") && !arr.contains("fish")
	`
	assertBool(t, run(t, codeContains), true)

	// Array reverse
	codeReverse := `
	arr := [1, 2, 3]
	r := arr.reverse()
	return r[0] == 3 && r[1] == 2 && r[2] == 1
	`
	assertBool(t, run(t, codeReverse), true)

	// Array constructor
	codeConstructor := `
	a := array()
	return a is array && a.len() == 0
	`
	assertBool(t, run(t, codeConstructor), true)
}

func TestObjects(t *testing.T) {
	codeObj := `
	user := {name: "Alice", age: 30}
	return user.name
	`
	assertString(t, run(t, codeObj), "Alice")

	codeSubscript := `
	user := {name: "Alice", age: 30}
	user["city"] = "Paris"
	return user["city"]
	`
	assertString(t, run(t, codeSubscript), "Paris")

	codeObjExistence := `
	user := {name: "Alice"}
	return user["name"]? && !user["age"]?
	`
	assertBool(t, run(t, codeObjExistence), true)

	// Object methods: keys, values, len; keys keep the order they were added in
	codeMethods := `
	user := {name: "Alice", age: 30}
	keys := user.keys()
	vals := user.values()
	return keys.len() == 2 && keys[0] == "name" && keys[1] == "age" && vals[0] == "Alice" && vals[1] == 30 && user.len() == 2
	`
	assertBool(t, run(t, codeMethods), true)

	// Object methods: has, contains
	codeHas := `
	user := {name: "Alice", age: 30}
	return user.has("name") && user.contains("age") && !user.has("city")
	`
	assertBool(t, run(t, codeHas), true)

	// Object methods: remove, delete
	codeRemove := `
	user := {name: "Alice", age: 30, city: "Paris"}
	val1 := user.remove("age")
	val2 := user.delete("city")
	return val1 == 30 && val2 == "Paris" && user.len() == 1 && !user.has("age") && !user.has("city")
	`
	assertBool(t, run(t, codeRemove), true)

	// Object methods: clear
	codeClear := `
	user := {name: "Alice", age: 30}
	user.clear()
	return user.len() == 0 && !user.has("name")
	`
	assertBool(t, run(t, codeClear), true)

	// object() constructor and is object
	codeConstructorAndType := `
	obj := object()
	obj["key"] = "value"
	isObj1 := obj is object
	isObj2 := {a: 1} is object
	isNotObj1 := [1, 2] is object
	isNotObj2 := "string" is object
	return isObj1 && isObj2 && !isNotObj1 && !isNotObj2 && obj["key"] == "value"
	`
	assertBool(t, run(t, codeConstructorAndType), true)

	// First-class method reference extraction
	codeBoundMethod := `
	user := {b: 2, a: 1}
	kFn := user.keys
	keys := kFn()
	return keys[0] == "b" && keys[1] == "a"
	`
	assertBool(t, run(t, codeBoundMethod), true)

	// Function stored inside object property
	codeObjFunction := `
	calc := {
		multiplier: 3,
		double: fn(x) { return x * 2 }
	}
	return calc.double(21)
	`
	assertNumber(t, run(t, codeObjFunction), 42)
}

func TestClasses(t *testing.T) {
	codeClass := `
	package main
	class Point(x, y) {}
	fn main() {
		p := Point(10, 20)
		return p.x + p.y
	}
	`
	assertNumber(t, run(t, codeClass), 30)

	codeIsInstance := `
	package main
	class Point(x, y) {}
	fn main() {
		p := Point(1, 2)
		return p is Point
	}
	`
	assertBool(t, run(t, codeIsInstance), true)

	// Class method with this
	codeMethod := `
	package main
	class Person(name, title) {
		fn greet(prefix) {
			return prefix + " " + this.name
		}
		fn getTitle() => this.title
	}
	fn main() {
		p := Person("Alice", "Engineer")
		return p.greet("Hello") + ", title: " + p.getTitle()
	}
	`
	assertString(t, run(t, codeMethod), "Hello Alice, title: Engineer")

	// Class method mutating fields
	codeMutate := `
	package main
	class Counter(count) {
		fn increment() {
			this.count = this.count + 1
		}
	}
	fn main() {
		c := Counter(10)
		c.increment()
		c.increment()
		return c.count
	}
	`
	assertNumber(t, run(t, codeMutate), 12)

	// Method calling another method on this
	codeMethodCallMethod := `
	package main
	class Greeter(name) {
		fn base() => "Hello " + this.name
		fn excited() => this.base() + "!"
	}
	fn main() {
		g := Greeter("Bob")
		return g.excited()
	}
	`
	assertString(t, run(t, codeMethodCallMethod), "Hello Bob!")

	// Variadic class method
	codeVariadicMethod := `
	package main
	class Formatter(prefix) {
		fn format(...items) {
			var res := this.prefix
			var i := 0
			while i < items.len() {
				res = res + " " + items[i]
				i += 1
			}
			return res
		}
	}
	fn main() {
		f := Formatter("Log:")
		return f.format("test", "one", "two")
	}
	`
	assertString(t, run(t, codeVariadicMethod), "Log: test one two")

	// Bound method extracted and invoked
	codeBoundMethod := `
	package main
	class Greeter(name) {
		fn greet(greeting) => greeting + ", " + this.name
	}
	fn main() {
		g := Greeter("Charlie")
		fnRef := g.greet
		return fnRef("Good morning")
	}
	`
	assertString(t, run(t, codeBoundMethod), "Good morning, Charlie")

	// Calling method with missing argument raises error
	codeInvalidArgCount := `
	package main
	class Dog(name) {
		fn bark(sound) => this.name + " says " + sound
	}
	fn main() {
		d := Dog("Rex")
		return d.bark()
	}
	`
	_, err := runCode(codeInvalidArgCount)
	if err == nil {
		t.Fatal("expected error when calling method with missing arguments")
	}
}

func TestClassInheritance(t *testing.T) {
	codeInheritance := `
	package main
	class Animal(name) {
		fn speak() => this.name + " makes a sound"
	}
	class Dog(name, breed) : Animal {
		fn bark() => "Woof! I am " + this.name
	}
	class Cat(name) : Animal {
		fn speak() => "Meow! I am " + this.name
	}
	fn main() {
		d := Dog("Buddy", "Golden")
		c := Cat("Whiskers")
		a := Animal("Creature")

		// Method inheritance
		dogSpeak := d.speak()
		dogBark := d.bark()

		// Method overriding
		catSpeak := c.speak()

		// Polymorphic is operator
		dIsDog := d is Dog
		dIsAnimal := d is Animal
		cIsCat := c is Cat
		cIsAnimal := c is Animal
		cIsDog := c is Dog
		aIsAnimal := a is Animal
		aIsDog := a is Dog

		return dogSpeak == "Buddy makes a sound" &&
			dogBark == "Woof! I am Buddy" &&
			catSpeak == "Meow! I am Whiskers" &&
			dIsDog && dIsAnimal &&
			cIsCat && cIsAnimal && !cIsDog &&
			aIsAnimal && !aIsDog
	}
	`
	assertBool(t, run(t, codeInheritance), true)

	// Multi-level inheritance
	codeMultiLevel := `
	package main
	class Animal(name) {
		fn kind() => "animal: " + this.name
	}
	class Mammal(name) : Animal {
		fn warmBlooded() => true
	}
	class Dog(name) : Mammal {
		fn bark() => "woof"
	}
	fn main() {
		d := Dog("Rex")
		return (d is Dog) && (d is Mammal) && (d is Animal) &&
			d.warmBlooded() && (d.kind() == "animal: Rex")
	}
	`
	assertBool(t, run(t, codeMultiLevel), true)

	// Undefined parent class error
	codeUndefinedParent := `
	package main
	class Child() : NonExistentParent {}
	fn main() {}
	`
	_, err := runCode(codeUndefinedParent)
	if err == nil {
		t.Fatal("expected error for undefined parent class")
	}

	// Cyclical inheritance error
	codeCycle := `
	package main
	class Alpha() : Beta {}
	class Beta() : Alpha {}
	fn main() {}
	`
	_, err = runCode(codeCycle)
	if err == nil {
		t.Fatal("expected error for cyclical inheritance")
	}
}

func TestStrings(t *testing.T) {
	assertString(t, run(t, `"hello " + "world"`), "hello world")
	assertString(t, run(t, `"abc"[1]`), "b")
	assertNumber(t, run(t, `"hello".len()`), 5)
	assertString(t, run(t, `"hello".toUpper()`), "HELLO")
	assertBool(t, run(t, `"hello".startsWith("he")`), true)
	assertBool(t, run(t, `"hello".endsWith("lo")`), true)
	assertBool(t, run(t, `"hello".contains("ell")`), true)
}

func TestBuffers(t *testing.T) {
	codeBuffer := `
	package main imports("fs")
	fn main() {
		buf := fs.readFile("go.mod")
		isBuf := buf is buffer
		isNotBuf := "hello" is buffer
		s1 := buf.string()
		s2 := string(buf)
		l := buf.len()
		return isBuf && !isNotBuf && s1 == s2 && l > 0 && s1.startsWith("module")
	}
	`
	assertBool(t, run(t, codeBuffer), true)
}

func TestErrorHandling(t *testing.T) {
	codeCatchRuntime := `
	b := catch(5 + "10")
	return b is error
	`
	assertBool(t, run(t, codeCatchRuntime), true)

	codeCatchThrow := `
	package main
	fn divide(a, b) {
		if b == 0 {
			throw "division by zero"
		}
		return a / b
	}
	fn main() {
		res := catch(divide(10, 0))
		if res is error {
			return res.message
		}
		return "success"
	}
	`
	assertString(t, run(t, codeCatchThrow), "division by zero")

	codeErrorConstructor := `
	e := error("my custom error")
	return e is error && e.message == "my custom error" && e.string() == "my custom error"
	`
	assertBool(t, run(t, codeErrorConstructor), true)

	// Verify uncaught throw propagates error up to Go caller
	_, err := runCode("throw \"uncaught exception\"")
	if err == nil {
		t.Fatal("expected error from uncaught throw, got nil")
	}
	if !strings.Contains(err.Error(), "uncaught exception") {
		t.Fatalf("expected error message to contain 'uncaught exception', got: %v", err)
	}

	// Verify compile errors return clean error without crashing/panicking
	evm := evie.New()
	_, err = evm.Eval(`
	package main
	fn dup() {}
	fn dup() {}
	`)
	if err == nil || !strings.Contains(err.Error(), "declared twice") {
		t.Fatalf("expected a declared-twice error, got: %v", err)
	}

	_, err = evm.Eval(`
	package main
	const c := 10
	fn main() {
		c = 20
	}
	`)
	if err == nil || !strings.Contains(err.Error(), "because it is a constant") {
		t.Fatalf("expected constant binding error, got: %v", err)
	}
}

func TestConcurrency(t *testing.T) {
	codeGoAwait := `
	package main
	fn calculate() {
		return 42
	}
	fn main() {
		task := go calculate()
		return await task
	}
	`
	assertNumber(t, run(t, codeGoAwait), 42)

	// Multiple awaits on the same task (memoization)
	codeMultiAwait := `
	package main
	fn compute() {
		return 100
	}
	fn main() {
		t := go compute()
		r1 := await t
		r2 := await t
		r3 := t.await()
		return r1 == 100 && r2 == 100 && r3 == 100
	}
	`
	assertBool(t, run(t, codeMultiAwait), true)

	// Identity await on non-task values
	codeIdentityAwait := `
	package main
	fn main() {
		n := await 42
		s := await "hello"
		arr := await [1, 2, 3]
		return n == 42 && s == "hello" && arr.len() == 3
	}
	`
	assertBool(t, run(t, codeIdentityAwait), true)

	// Task methods and is task type check
	codeTaskMethods := `
	package main
	fn work() {
		return "done"
	}
	fn main() {
		t := go work()
		isT := t is task
		isNotT := "not a task" is task
		res := await t
		isFinished := t.done() && t.isDone()
		taskResult := t.result()
		return isT && !isNotT && res == "done" && isFinished && taskResult == "done"
	}
	`
	assertBool(t, run(t, codeTaskMethods), true)

	// Error propagation through task
	codeTaskError := `
	package main
	fn failing() {
		throw "task failed"
	}
	fn main() {
		t := go failing()
		err := catch(await t)
		return err is error && err.message == "task failed"
	}
	`
	assertBool(t, run(t, codeTaskError), true)

	// await.all with variadic and array form
	codeAwaitAll := `
	package main
	fn add(a, b) => a + b
	fn main() {
		t1 := go add(10, 20)
		t2 := go add(30, 40)
		res1 := await.all(t1, t2)
		tasks := [go add(1, 2), go add(3, 4)]
		res2 := await.all(tasks)
		return res1[0] == 30 && res1[1] == 70 && res2[0] == 3 && res2[1] == 7
	}
	`
	assertBool(t, run(t, codeAwaitAll), true)

	// await.any returns first successful task (even if another fails)
	codeAwaitAny := `
	package main
	fn slowSuccess() {
		return "winner"
	}
	fn failure() {
		throw "failed"
	}
	fn main() {
		t1 := go failure()
		t2 := go slowSuccess()
		res := await.any(t1, t2)
		tasks := [go failure(), go slowSuccess()]
		resArr := await.any(tasks)
		return res == "winner" && resArr == "winner"
	}
	`
	assertBool(t, run(t, codeAwaitAny), true)

	// await.race returns first settled task
	codeAwaitRace := `
	package main
	fn fast() => "first"
	fn slow() => "second"
	fn main() {
		t1 := go fast()
		t2 := go slow()
		res := await.race(t1, t2)
		tasks := [go fast(), go slow()]
		resArr := await.race(tasks)
		return (res == "first" || res == "second") && (resArr == "first" || resArr == "second")
	}
	`
	assertBool(t, run(t, codeAwaitRace), true)

	// Fibers of one instance never run at the same time, so shared state needs no locking
	codeSharedCounter := `
	package main
	var count := 0
	fn worker(n) {
		while n > 0 {
			count += 1
			n -= 1
		}
	}
	fn main() {
		t1 := go worker(500)
		t2 := go worker(500)
		await.all(t1, t2)
		return count
	}
	`
	assertNumber(t, run(t, codeSharedCounter), 1000)

	// A task that throws still hands the runner back to the awaiting fiber
	codeTaskThrows := `
	package main
	var reached := false
	fn failing() {
		throw error("failed inside task")
	}
	fn main() {
		err := catch(await go failing())
		reached = true
		return err is error && err.message == "failed inside task" && reached
	}
	`
	assertBool(t, run(t, codeTaskThrows), true)

	// A blocking native releases the runner so other fibers progress meanwhile
	codeBlocking := `
	package main imports("time")
	var order := ""
	fn sleeper() {
		time.wait(30)
		order += "slept"
	}
	fn quick() {
		order += "quick "
	}
	fn main() {
		t := go sleeper()
		await go quick()
		await t
		return order == "quick slept"
	}
	`
	assertBool(t, run(t, codeBlocking), true)
}

// Tasks take turns first come first served: they start in the order they were
// spawned, and one that yields goes behind the tasks waiting for their turn.
func TestTaskTurns(t *testing.T) {
	order := run(t, `
	package main
	var log := []
	fn say(i) { log.push(i) }
	fn main() {
		ts := []
		for i in [0, 1, 2, 3, 4, 5, 6, 7, 8, 9] { ts.push(go say(i)) }
		log.push("spawned")
		await.all(ts)
		return log
	}
	`)
	if got := order.String(); got != `["spawned", 0, 1, 2, 3, 4, 5, 6, 7, 8, 9]` {
		t.Fatalf("tasks ran in order %s", got)
	}

	// a yield lets every task already waiting run before the yielder continues:
	// b and c are in line when a yields, and c when b does, so each starts
	// before any worker's second round. Past that the order is not fixed: a
	// worker that yielded joins the line again when its goroutine gets to,
	// which can be after one that yielded later.
	interleaved := run(t, `
	package main imports("time")
	var log := []
	fn worker(name) {
		for i in [1, 2, 3] {
			log.push(name.repeat(i))
			time.wait(0)
		}
	}
	fn main() {
		await.all(go worker("a"), go worker("b"), go worker("c"))
		return log
	}
	`)
	got := interleaved.String()
	var log []string
	if err := json.Unmarshal([]byte(got), &log); err != nil {
		t.Fatalf("log %s: %v", got, err)
	}
	if len(log) != 9 || !slices.Equal(log[:3], []string{"a", "b", "c"}) {
		t.Fatalf("yields interleaved as %s", got)
	}
	for _, name := range []string{"a", "b", "c"} {
		// each worker's own rounds stay in order
		var rounds []string
		for _, entry := range log {
			if strings.HasPrefix(entry, name) {
				rounds = append(rounds, entry)
			}
		}
		if want := []string{name, name + name, name + name + name}; !slices.Equal(rounds, want) {
			t.Fatalf("worker %s ran %v in %s", name, rounds, got)
		}
	}
}

func TestClassConcurrency(t *testing.T) {
	// 1. Independent class instances in separate tasks
	codeParallel := `
	package main
	class Worker(id, iterations) {
		fn run() {
			var sum := 0
			var i := 0
			while i < this.iterations {
				sum += i
				i += 1
			}
			return sum
		}
	}
	fn main() {
		w1 := Worker(1, 1000)
		w2 := Worker(2, 1000)
		t1 := go w1.run()
		t2 := go w2.run()
		res := await.all(t1, t2)
		return res[0] == 499500 && res[1] == 499500
	}
	`
	assertBool(t, run(t, codeParallel), true)

	// 2. Concurrent field reads and mutations on the same class instance
	// Interleaved fibers share one instance safely because only one runs at a time
	codeConcurrentAccess := `
	package main
	class Counter(val) {
		fn bump() {
			this.val = this.val + 1
		}
	}
	fn worker(c, n) {
		var i := 0
		var v := 0
		while i < n {
			c.bump()
			v = c.val
			v = c.val?
			v = c["val"]
			v = c["val"]?
			i += 1
		}
	}
	fn main() {
		c := Counter(0)
		t1 := go worker(c, 200)
		t2 := go worker(c, 200)
		t3 := go worker(c, 200)
		await.all(t1, t2, t3)
		return c.val > 0
	}
	`
	assertBool(t, run(t, codeConcurrentAccess), true)

	// 3. Updates from several tasks on one instance never get lost
	codeSyncedMethod := `
	package main
	class SafeCounter(count) {
		fn inc() {
			this.count = this.count + 1
		}
	}
	fn worker(c, n) {
		while n > 0 {
			c.inc()
			n -= 1
		}
	}
	fn main() {
		c := SafeCounter(0)
		t1 := go worker(c, 500)
		t2 := go worker(c, 500)
		await.all(t1, t2)
		return c.count
	}
	`
	assertNumber(t, run(t, codeSyncedMethod), 1000)

	// 4. Concurrent body field and subscript assignments
	codeDynamicSubscript := `
	package main
	class Item(name) {
		var fieldA := 0
		var fieldB := 0
	}
	fn worker(item, key, n) {
		var i := 0
		var v := 0
		while i < n {
			item[key] = i
			v = item[key]
			v = item[key]?
			i += 1
		}
	}
	fn main() {
		item := Item("shared")
		t1 := go worker(item, "fieldA", 150)
		t2 := go worker(item, "fieldB", 150)
		await.all(t1, t2)
		return item["fieldA"]? && item["fieldB"]?
	}
	`
	assertBool(t, run(t, codeDynamicSubscript), true)
}

func TestVariadicIO(t *testing.T) {
	code := `
	package main
	imports("io")
	fn main() {
		io.print()
		io.println()
		io.print("hello ")
		io.println("world")
		io.println("multiple", "arguments", 42, true)
		return true
	}
	`
	assertBool(t, run(t, code), true)
}

func TestVariadicUserFunctions(t *testing.T) {
	// Variadic function with no fixed args
	code1 := `
	package main
	fn sum(...nums) {
		var i := 0
		var total := 0
		while i < nums.len() {
			total = total + nums[i]
			i += 1
		}
		return total
	}
	fn main() {
		return sum(1, 2, 3, 4, 5)
	}
	`
	assertNumber(t, run(t, code1), 15)

	// Variadic function called with 0 args
	code2 := `
	package main
	fn countArgs(...args) {
		return args.len()
	}
	fn main() {
		return countArgs()
	}
	`
	assertNumber(t, run(t, code2), 0)

	// Variadic function with fixed args
	code3 := `
	package main
	fn format(prefix, sep, ...items) {
		var res := prefix
		var i := 0
		while i < items.len() {
			if i > 0 {
				res = res + sep
			}
			res = res + items[i]
			i += 1
		}
		return res
	}
	fn main() {
		return format("Values: ", ", ", "a", "b", "c")
	}
	`
	assertString(t, run(t, code3), "Values: a, b, c")

	// Variadic function with fixed args called with 0 variadic args
	code4 := `
	package main
	fn tag(name, ...items) {
		return items.len()
	}
	fn main() {
		return tag("title")
	}
	`
	assertNumber(t, run(t, code4), 0)

	// Anonymous / lambda variadic function
	code5 := `
	package main
	fn main() {
		f := fn(...args) => args.len()
		return f(10, 20, 30)
	}
	`
	assertNumber(t, run(t, code5), 3)

	// Variadic function in goroutine (go / await)
	code6 := `
	package main
	fn sumAsync(...nums) {
		var i := 0
		var total := 0
		while i < nums.len() {
			total = total + nums[i]
			i += 1
		}
		return total
	}
	fn main() {
		task := go sumAsync(10, 20, 30)
		return await task
	}
	`
	assertNumber(t, run(t, code6), 60)

	// Variadic function with insufficient arguments raises error
	code7 := `
	package main
	fn required(a, b, ...rest) {
		return a + b
	}
	fn main() {
		return required(1)
	}
	`
	_, err := runCode(code7)
	if err == nil {
		t.Fatal("expected error when calling variadic function with insufficient args")
	}

	// Variadic function passed to array filter
	code8 := `
	package main
	fn main() {
		nums := [1, 2, 3, 4, 5]
		evens := nums.filter(fn(...args) => args[0] > 2)
		return evens.len()
	}
	`
	assertNumber(t, run(t, code8), 3)
}

func TestForLoops(t *testing.T) {
	// 1. Basic array iteration
	code1 := `
	var sum := 0
	for x in [10, 20, 30, 40] {
		sum += x
	}
	return sum
	`
	assertNumber(t, run(t, code1), 100)

	// 2. Array iteration with index
	code2 := `
	var sum := 0
	for i, x in [10, 20, 30] {
		sum += i * x
	}
	return sum
	`
	// 0*10 + 1*20 + 2*30 = 0 + 20 + 60 = 80
	assertNumber(t, run(t, code2), 80)

	// 3. Parentheses around header
	code3 := `
	var sum := 0
	for (x in [1, 2, 3, 4]) {
		sum += x
	}
	return sum
	`
	assertNumber(t, run(t, code3), 10)

	// 4. Object iteration: keys only
	code4 := `
	obj := { a: 1, b: 2, c: 3 }
	var count := 0
	for k in obj {
		count += 1
	}
	return count
	`
	assertNumber(t, run(t, code4), 3)

	// 5. Object iteration: key and val
	code5 := `
	obj := { a: 10, b: 20, c: 30 }
	var sum := 0
	for k, v in obj {
		sum += v
	}
	return sum
	`
	assertNumber(t, run(t, code5), 60)

	// 6. String iteration
	code6 := `
	var res := ""
	for ch in "hello" {
		res += ch + "-"
	}
	return res
	`
	assertString(t, run(t, code6), "h-e-l-l-o-")

	// 7. String iteration with index
	code7 := `
	var idxSum := 0
	for i, ch in "abc" {
		idxSum += i
	}
	return idxSum
	`
	// 0 + 1 + 2 = 3
	assertNumber(t, run(t, code7), 3)

	// 8. Break in for loop
	code8 := `
	var sum := 0
	for x in [1, 2, 3, 4, 5] {
		if x == 4 {
			break
		}
		sum += x
	}
	return sum
	`
	// 1 + 2 + 3 = 6
	assertNumber(t, run(t, code8), 6)

	// 9. Continue in for loop
	code9 := `
	var sum := 0
	for x in [1, 2, 3, 4, 5] {
		if x == 3 {
			continue
		}
		sum += x
	}
	return sum
	`
	// 1 + 2 + 4 + 5 = 12
	assertNumber(t, run(t, code9), 12)

	// 10. Nested for loops
	code10 := `
	var total := 0
	for i in [1, 2, 3] {
		for j in [10, 20] {
			total += i * j
		}
	}
	return total
	`
	// 1*(10+20) + 2*(10+20) + 3*(10+20) = 30 + 60 + 90 = 180
	assertNumber(t, run(t, code10), 180)

	// 11. Early return from inside for loop
	code11 := `
	for x in [10, 20, 30] {
		if x == 20 {
			return x * 2
		}
	}
	return 0
	`
	assertNumber(t, run(t, code11), 40)

	// 12. Non-iterable type error
	code12 := `
	var sum := 0
	for x in 123 {
		sum += x
	}
	return sum
	`
	_, err := runCode(fmt.Sprintf("package main\nfn main() {\n%s\n}", code12))
	if err == nil {
		t.Fatalf("expected error iterating over number, got nil")
	}
}

func TestTypeMarshaling(t *testing.T) {
	// Primitives
	bVal, err := vm.BoxAny(true)
	if err != nil || !boolOf(bVal) {
		t.Fatalf("BoxAny bool failed: %v, %v", bVal, err)
	}
	if bVal.ToGo() != true {
		t.Fatalf("ToGo bool failed")
	}

	nVal, err := vm.BoxAny(42)
	if err != nil || intOf(nVal) != 42 {
		t.Fatalf("BoxAny int failed: %v, %v", nVal, err)
	}
	if nVal.ToGo() != float64(42) {
		t.Fatalf("ToGo int failed")
	}

	sVal, err := vm.BoxAny("hello")
	if err != nil || sVal.String() != "hello" {
		t.Fatalf("BoxAny string failed: %v, %v", sVal, err)
	}

	bufVal, err := vm.BoxAny([]byte("world"))
	if err != nil {
		t.Fatalf("BoxAny buffer failed: %v", err)
	}
	if string(bufVal.ToGo().([]byte)) != "world" {
		t.Fatalf("ToGo buffer failed")
	}

	// Slices
	sliceVal, err := vm.BoxAny([]int{1, 2, 3})
	if err != nil {
		t.Fatalf("BoxAny slice failed: %v", err)
	}
	arr, ok := sliceVal.AsArray()
	if !ok || len(arr.Data) != 3 {
		t.Fatalf("expected array of len 3")
	}
	sliceToGo := sliceVal.ToGo().([]any)
	if len(sliceToGo) != 3 || sliceToGo[0] != float64(1) {
		t.Fatalf("slice ToGo failed: %v", sliceToGo)
	}

	// Maps
	mapVal, err := vm.BoxAny(map[string]any{
		"name": "Alice",
		"age":  30,
	})
	if err != nil {
		t.Fatalf("BoxAny map failed: %v", err)
	}
	mapToGo := mapVal.ToGo().(map[string]any)
	if mapToGo["name"] != "Alice" || mapToGo["age"] != float64(30) {
		t.Fatalf("map ToGo failed: %v", mapToGo)
	}

	// Structs
	type Person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
	p := Person{Name: "Bob", Age: 25}
	structVal, err := vm.BoxAny(p)
	if err != nil {
		t.Fatalf("BoxAny struct failed: %v", err)
	}
	pMap := structVal.ToGo().(map[string]any)
	if pMap["name"] != "Bob" || pMap["age"] != float64(25) {
		t.Fatalf("struct ToGo failed: %v", pMap)
	}

	// Typed Unmarshaling
	var p2 Person
	if err := structVal.Unmarshal(&p2); err != nil {
		t.Fatalf("Unmarshal struct failed: %v", err)
	}
	if p2.Name != "Bob" || p2.Age != 25 {
		t.Fatalf("unmarshaled person mismatch: %+v", p2)
	}
}

func TestGoHostEmbedding(t *testing.T) {
	env := evie.New()

	// Inject variable via SetStatic
	env.SetStatic("taxRate", vm.BoxNumber(0.15))

	// Use injected variable in Evie
	val, err := env.Eval(`
	var price := 100
	return price + (price * taxRate)
	`)
	if err != nil {
		t.Fatalf("EvalString failed: %v", err)
	}
	if floatOf(val) != 115 {
		t.Fatalf("expected 115, got %v", floatOf(val))
	}

	// Lookup variable reference
	taxVal, ok := env.Lookup("taxRate")
	if !ok || floatOf(taxVal) != 0.15 {
		t.Fatalf("Lookup failed: %v, %v", taxVal, ok)
	}

	// Package definition and calling Evie function reference from Go
	_, err = env.Eval(`
	package main
	fn multiply(a, b) {
		return a * b
	}
	`)
	if err != nil {
		t.Fatalf("defining multiply failed: %v", err)
	}

	mulFn, ok := env.Lookup("main.multiply")
	if !ok || !mulFn.IsCallable() {
		t.Fatalf("Lookup main.multiply failed")
	}

	mulVal, exc := mulFn.Call(vm.BoxNumber(7), vm.BoxNumber(8))
	if exc != nil {
		t.Fatalf("Call failed: %v", exc)
	}
	if intOf(mulVal) != 56 {
		t.Fatalf("expected 56, got %v", intOf(mulVal))
	}

	// Package with main() execution via Lookup reference
	// a package is loaded once, so the second script declares its own
	_, err = env.Eval(`
	package entry
	fn main() {
		return "executed main successfully"
	}
	`)
	if err != nil {
		t.Fatalf("EvalString main failed: %v", err)
	}
	mainFn, ok := env.Lookup("entry.main")
	if !ok || !mainFn.IsCallable() {
		t.Fatalf("Lookup entry.main failed")
	}
	mainRes, exc := mainFn.Call()
	if exc != nil {
		t.Fatalf("Call main failed: %v", exc)
	}
	if mainRes.String() != "executed main successfully" {
		t.Fatalf("expected main return, got %v", mainRes.String())
	}

	// evie.Eval convenience helper
	res, err := evie.Eval("return 10 * 10")
	if err != nil {
		t.Fatalf("evie.Eval failed: %v", err)
	}
	if res.ToGo() != float64(100) {
		t.Fatalf("expected 100, got %v", res)
	}
}

func TestGoFuncWrapping(t *testing.T) {
	env := evie.New()

	// 1. Basic function
	addFn, err := vm.BoxAny(func(a, b int) int {
		return a + b
	})
	if err != nil {
		t.Fatalf("BoxAny failed: %v", err)
	}
	env.SetStatic("add", addFn)

	val, err := env.Eval(`return add(20, 22)`)
	if err != nil {
		t.Fatalf("add call failed: %v", err)
	}
	if intOf(val) != 42 {
		t.Fatalf("expected 42, got %v", intOf(val))
	}

	// 2. String manipulation function
	greetFn, err := vm.BoxAny(func(name string) string {
		return "Hello, " + name + "!"
	})
	if err != nil {
		t.Fatalf("BoxAny failed: %v", err)
	}
	env.SetStatic("greet", greetFn)

	val, err = env.Eval(`return greet("Evie")`)
	if err != nil {
		t.Fatalf("greet call failed: %v", err)
	}
	if val.String() != "Hello, Evie!" {
		t.Fatalf("expected 'Hello, Evie!', got %v", val.String())
	}

	// 3. Function returning error
	divFn, err := vm.BoxAny(func(a, b float64) (float64, error) {
		if b == 0 {
			return 0, fmt.Errorf("division by zero in Go")
		}
		return a / b, nil
	})
	if err != nil {
		t.Fatalf("BoxAny failed: %v", err)
	}
	env.SetStatic("divide", divFn)

	val, err = env.Eval(`return divide(10, 2)`)
	if err != nil || floatOf(val) != 5 {
		t.Fatalf("expected 5, got %v (err: %v)", val, err)
	}

	// Test error returned from Go caught in Evie or reported
	_, err = env.Eval(`return divide(10, 0)`)
	if err == nil {
		t.Fatalf("expected error from division by zero, got nil")
	}

	// 4. Variadic Go function
	sumFn, err := vm.BoxAny(func(nums ...int) int {
		total := 0
		for _, n := range nums {
			total += n
		}
		return total
	})
	if err != nil {
		t.Fatalf("BoxAny failed: %v", err)
	}
	env.SetStatic("sumAll", sumFn)

	val, err = env.Eval(`return sumAll(1, 2, 3, 4, 5)`)
	if err != nil {
		t.Fatalf("sumAll call failed: %v", err)
	}
	if intOf(val) != 15 {
		t.Fatalf("expected 15, got %v", intOf(val))
	}
}

func TestExamples(t *testing.T) {
	exampleFiles := []string{
		"arrays.ev",
		"operators.ev",
		"errors.ev",
		"fib.ev",
		"files.ev",
		"functions.ev",
		"methods.ev",
		"nums.ev",
		"race.ev",
		"class.ev",
		"while.ev",
		"for.ev",
		"counter.ev",
		"captures.ev",
		"objects.ev",
		"variadic.ev",
		"inheritance.ev",
		"await.ev",
		"switch.ev",
	}

	for _, file := range exampleFiles {
		t.Run(file, func(t *testing.T) {
			path := filepath.Join("examples", file)
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("could not read %s: %v", path, err)
			}
			_, err = runCode(string(data))
			if err != nil {
				t.Fatalf("example %s failed: %v", file, err)
			}
		})
	}
}

func TestConstantFolding(t *testing.T) {
	// 1. Arithmetic constant folding
	assertNumber(t, run(t, `return 10 + 20 * 3`), 70)
	assertNumber(t, run(t, `return (100 - 40) / 2`), 30)
	assertNumber(t, run(t, `return 17 % 5`), 2)
	assertNumber(t, run(t, `return - - 42`), 42)

	// 2. String constant folding
	assertString(t, run(t, `return "hello " + "world"`), "hello world")
	assertString(t, run(t, "return `val: {10 + 20}`"), "val: 30")

	// 3. Comparison and boolean logic constant folding
	assertBool(t, run(t, `return 10 < 20 && 5 >= 5`), true)
	assertBool(t, run(t, `return 10 != 10 || 2 <= 1`), false)
	assertBool(t, run(t, `return !false && !(10 > 20)`), true)
	assertBool(t, run(t, `return "foo" == "foo"`), true)
	assertBool(t, run(t, `return "foo" != "bar"`), true)

	// 4. Top-level package constants folded at compile-time
	codePackageConstants := `
	package main
	const SECONDS := 60
	const MILLIS := SECONDS * 1000
	const GREETING := "hello " + "world"
	fn main() {
		return MILLIS == 60000 && GREETING == "hello world"
	}
	`
	assertBool(t, run(t, codePackageConstants), true)

	// 5. Constant conditions in if branches
	codeConstIf := `
	package main
	fn main() {
		if 10 > 5 && "a" != "b" {
			return "folded_true"
		}
		return "folded_false"
	}
	`
	assertString(t, run(t, codeConstIf), "folded_true")

	// 6. Evaluation with inlining/folding disabled
	vmNoInline := vm.New(vm.Options{
		DisableInlining: true,
	})
	resNoInline, err := vmNoInline.EvalSource(context.Background(), diag.NewSource("", []byte("return 10 + 20 * 3")))
	if err != nil {
		t.Fatalf("unexpected error with inlining disabled: %v", err)
	}
	if num, ok := resNoInline.AsFloat64(); !ok || num != 70 {
		t.Fatalf("expected 70 with inlining disabled, got: %v", resNoInline)
	}
}

func TestSwitchStatement(t *testing.T) {
	// 1. Basic Value Switch with Numbers
	codeNumSwitch := `
	package main
	fn classify(n) {
		switch n {
		case 1:
			return "one"
		case 2:
			return "two"
		default:
			return "other"
		}
	}
	fn main() {
		return classify(1) == "one" && classify(2) == "two" && classify(99) == "other"
	}
	`
	assertBool(t, run(t, codeNumSwitch), true)

	// 2. Value Switch with Strings
	codeStrSwitch := `
	package main
	fn greet(role) {
		switch role {
		case "admin":
			return "welcome admin"
		case "user":
			return "welcome user"
		default:
			return "welcome guest"
		}
	}
	fn main() {
		return greet("admin") == "welcome admin" && greet("user") == "welcome user" && greet("robot") == "welcome guest"
	}
	`
	assertBool(t, run(t, codeStrSwitch), true)

	// 3. Multi-Value Cases (case a, b, c:)
	codeMultiVal := `
	package main
	fn size(n) {
		switch n {
		case 1, 2, 3:
			return "small"
		case 4, 5, 6:
			return "medium"
		default:
			return "large"
		}
	}
	fn main() {
		return size(1) == "small" && size(3) == "small" && size(5) == "medium" && size(10) == "large"
	}
	`
	assertBool(t, run(t, codeMultiVal), true)

	// 4. Tagless Switch (Boolean Cases)
	codeTagless := `
	package main
	fn sign(n) {
		switch {
		case n < 0:
			return "negative"
		case n == 0:
			return "zero"
		case n > 0:
			return "positive"
		}
	}
	fn main() {
		return sign(-5) == "negative" && sign(0) == "zero" && sign(42) == "positive"
	}
	`
	assertBool(t, run(t, codeTagless), true)

	// 5. Break inside Switch
	codeBreak := `
	package main
	fn main() {
		var res := "default"
		x := 1
		switch x {
		case 1:
			res = "matched"
			break
			res = "unreachable"
		case 2:
			res = "two"
		}
		return res
	}
	`
	assertString(t, run(t, codeBreak), "matched")

	// 6. Switch inside While Loop with Break (Break must break Switch, not Loop)
	codeLoopSwitch := `
	package main
	fn main() {
		var sum := 0
		var i := 0
		while i < 5 {
			i += 1
			switch i {
			case 1, 2:
				sum += 10
				break
			default:
				sum += 1
			}
		}
		return sum // 10 + 10 + 1 + 1 + 1 = 23
	}
	`
	assertNumber(t, run(t, codeLoopSwitch), 23)

	// 7. Continue inside Switch inside Loop (Continue must continue Loop)
	codeContinue := `
	package main
	fn main() {
		var count := 0
		var i := 0
		while i < 4 {
			i += 1
			switch i {
			case 2:
				continue
			}
			count += i // executes for 1, 3, 4 -> 8
		}
		return count
	}
	`
	assertNumber(t, run(t, codeContinue), 8)

	// 8. Scoped Local Variables in Separate Cases
	codeScopes := `
	package main
	fn testScope(mode) {
		switch mode {
		case 1:
			y := "first"
			return y
		case 2:
			y := "second"
			return y
		default:
			y := "third"
			return y
		}
	}
	fn main() {
		return testScope(1) == "first" && testScope(2) == "second" && testScope(3) == "third"
	}
	`
	assertBool(t, run(t, codeScopes), true)

	// 9. Nested Switches
	codeNested := `
	package main
	fn route(a, b) {
		switch a {
		case 1:
			switch b {
			case "x": return "1-x"
			case "y": return "1-y"
			default:  return "1-other"
			}
		default:
			return "other"
		}
	}
	fn main() {
		return route(1, "x") == "1-x" && route(1, "y") == "1-y" && route(1, "z") == "1-other" && route(2, "x") == "other"
	}
	`
	assertBool(t, run(t, codeNested), true)

	// 10. Tagless Switch with Type Checks (is operator)
	codeTypeSwitch := `
	package main
	fn describe(val) {
		switch {
		case val is string:
			return "a string"
		case val is array:
			return "an array"
		case val is object:
			return "an object"
		default:
			return "something else"
		}
	}
	fn main() {
		return describe("hi") == "a string" && describe([1, 2]) == "an array" && describe({a: 1}) == "an object" && describe(nil) == "something else"
	}
	`
	assertBool(t, run(t, codeTypeSwitch), true)

	// 11. Arrow syntax support (case 1 =>)
	codeArrow := `
	package main
	fn testArrow(n) {
		switch n {
		case 1 =>
			return "arrow-one"
		default =>
			return "arrow-default"
		}
	}
	fn main() {
		return testArrow(1) == "arrow-one" && testArrow(9) == "arrow-default"
	}
	`
	assertBool(t, run(t, codeArrow), true)
}

func TestDeepRecursionLocals(t *testing.T) {
	// recursion deeper than the fiber's box pool must not hand out live locals twice
	codeAck := `
	package main
	fn ack(m, n) {
		if m == 0 {
			return n + 1
		}
		if n == 0 {
			return ack(m - 1, 1)
		}
		return ack(m - 1, ack(m, n - 1))
	}
	fn main() {
		return ack(3, 5)
	}
	`
	assertNumber(t, run(t, codeAck), 253)

	codeLocal := `
	package main
	fn depth(n) {
		if n == 0 {
			return 0
		}
		before := n
		inner := depth(n - 1)
		return inner + before - n + 1
	}
	fn main() {
		return depth(500)
	}
	`
	assertNumber(t, run(t, codeLocal), 500)
}

func TestCompoundAssignWithCallRhs(t *testing.T) {
	code := `
	package main
	fn f(x) => x * 2
	fn main() {
		var s := 1
		s += f(3)
		s -= f(1)
		s *= f(2)
		arr := [10, 20]
		s += arr[1]
		s /= (1 + 1)
		return s
	}
	`
	// ((1 + 6 - 2) * 4 + 20) / 2
	assertNumber(t, run(t, code), 20)
}

func TestNumberAndBoolTypes(t *testing.T) {
	assertBool(t, run(t, `42 is number && 1.5 is number && !("42" is number) && !(nil is number)`), true)
	assertBool(t, run(t, `true is bool && false is bool && !(0 is bool) && !("true" is bool)`), true)
	assertNumber(t, run(t, `number("2.5") + number(" 4 ") + number(true) + number(7)`), 14.5)
	assertBool(t, run(t, `bool(1) && !bool(0) && bool("x") && !bool(nil)`), true)

	_, err := runCode(`return number("abc")`)
	if err == nil {
		t.Fatal("expected an error converting 'abc' to a number")
	}
}

func TestCompoundAssignFieldsAndSubscripts(t *testing.T) {
	code := `
	package main
	class Counter(n) {
		fn add(k) {
			this.n += k
		}
	}
	fn main() {
		var obj := {a: 1}
		obj.a += 2
		obj["a"] *= 10
		var arr := [1, 2, 3]
		arr[0] += 5
		arr[-1] -= 1
		arr[1] %= 2
		c := Counter(1)
		c.add(4)
		c.n *= 3
		c["n"] -= 1
		return obj.a + arr[0] + arr[1] + arr[2] + c.n
	}
	`
	// 30 + 6 + 0 + 2 + 14
	assertNumber(t, run(t, code), 52)

	// target and key are evaluated exactly once
	codeOnce := `
	package main
	var calls := 0
	fn idx() {
		calls += 1
		return 0
	}
	fn main() {
		var arr := [10]
		arr[idx()] += 1
		return arr[0] * 100 + calls
	}
	`
	assertNumber(t, run(t, codeOnce), 1101)

	// concurrent updates of the same class field are atomic
	codeConcurrent := `
	package main
	class Counter(n) {
		fn inc() {
			this.n += 1
		}
	}
	fn work(c) {
		var i := 0
		while i < 20000 {
			c.inc()
			i += 1
		}
	}
	fn main() {
		c := Counter(0)
		await.all(go work(c), go work(c), go work(c), go work(c))
		return c.n
	}
	`
	assertNumber(t, run(t, codeConcurrent), 80000)

	for _, bad := range []string{
		"package main\nfn main() {\n\tvar obj := {}\n\tobj.missing += 1\n}",
		"package main\nfn main() {\n\tvar arr := [1]\n\tarr[5] += 1\n}",
		"package main\nfn main() {\n\tvar arr := [1]\n\tarr[0] += \"x\"\n}",
	} {
		if _, err := runCode(bad); err == nil {
			t.Errorf("expected an error for:\n%s", bad)
		}
	}
}
