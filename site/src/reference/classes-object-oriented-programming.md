Evie supports object-oriented programming with fixed-shape classes, declared body fields (mutable or immutable), encapsulated methods, explicit `this`, first-class bound methods, and single inheritance.

### Class Definition & Instantiation
Classes are declared with `class Name(field1, field2, ...) { ... }`.
The body braces `{ ... }` are **mandatory** (even if empty). Constructor arguments passed during instantiation must match the number of constructor fields declared in parentheses.

```go
class Person(name, age) {
    // Body fields: immutable by default (:=) or mutable with var
    kind := "human"
    var email := ""

    // Methods are declared directly inside the class body
    fn greet(prefix) {
        return prefix + ", I am " + this.name
    }

    // Arrow syntax works for short methods
    fn isAdult() => this.age >= 18

    // Mutating instance fields via this
    fn haveBirthday() {
        this.age = this.age + 1
    }
}

// Instantiation:
p := Person("John", 22)
io.println(p.name) // "John"
io.println(p.age)  // 22
io.println(p.kind) // "human"

// Method calls:
io.println(p.greet("Hello")) // "Hello, I am John"
io.println(p.isAdult())      // true

p.haveBirthday()
io.println(p.age)            // 23
```

### Methods, `this`, & Bound Methods
- **The `this` Keyword**: Inside any class method (and in dynamic body field initializers), `this` is an implicit receiver parameter referring to the instance.
- **Method Calls on `this`**: Methods can invoke other methods on the same instance using `this.otherMethod()`.
- **First-Class Bound Methods**: Accessing a method without calling it extracts a bound method holding the instance reference:

```evie
class Person(name) {
    fn greet(prefix) => prefix + ", I am " + this.name
}

greeter := Person("Alice")
sayHi := greeter.greet    // the method, bound to greeter

io.println(sayHi("Hi"))   // Hi, I am Alice
```

### Fixed Shape & Body Fields
Classes have a **fixed field layout** known at compile time (constructor fields + body fields + inherited body fields). Assigning to an undeclared field is a runtime error; use an `object` (`{ ... }`) when you need arbitrary dynamic keys.

- **Immutable body fields (`field := expr`)**: initialized per instance and cannot be reassigned.
- **Mutable body fields (`var field := expr`)**: initialized per instance and can be mutated via `this.field = ...` or `instance.field = ...`.
- **Dynamic initializers**: non-constant expressions (such as `var items := []` or `full := this.first + " " + this.last`) are evaluated fresh for every new instance, so mutable defaults are never shared across instances.

```go
class User(first, last) {
    full := this.first + " " + this.last // immutable, computed per instance
    var email := ""                      // mutable with constant default
    var tags := []                       // fresh array per instance
}

u := User("Ada", "Lovelace")
u.email = "ada@example.com"
u.tags.push("math")
io.println(u.full, u.email, u.tags)
```

A field that was not declared cannot be added later, and one declared without `var` cannot be changed:

```evie error
class User(first, last) {
    full := this.first + " " + this.last
}

u := User("Ada", "Lovelace")
u.phone = "555"   // an object takes any key; a class does not
```

### Classical Single Inheritance
Classes support single inheritance using `:` followed by the parent class name (`class Dog(...) : Animal { ... }`). Subclasses inherit parent methods, can override methods, and can add their own subclass-specific methods:

```go
class Animal(name) {
    fn speak() {
        return this.name + " makes a generic animal sound"
    }

    fn describe() {
        return "Animal named " + this.name
    }
}

// Dog inherits from Animal
class Dog(name, breed) : Animal {
    // Method override
    fn speak() {
        return this.name + " barks: Woof! Woof!"
    }

    // Subclass-specific method
    fn fetch(item) {
        return this.name + " fetched the " + item
    }
}

// Cat inherits from Animal
class Cat(name) : Animal {
    // Method override
    fn speak() {
        return this.name + " purrs: Meow"
    }
}

a := Animal("Creature")
d := Dog("Rex", "German Shepherd")
c := Cat("Luna")

// Polymorphic method calls:
io.println(a.speak()) // "Creature makes a generic animal sound"
io.println(d.speak()) // "Rex barks: Woof! Woof!"
io.println(c.speak()) // "Luna purrs: Meow"

// Inherited methods from Animal:
io.println(d.describe()) // "Animal named Rex"
io.println(c.describe()) // "Animal named Luna"

// Subclass-specific method:
io.println(d.fetch("ball")) // "Rex fetched the ball"
```

### Calling Parent Methods (`super`)
Inside a subclass method, use `super.method(...)` to call the parent class's implementation on the current `this` receiver, or `super.method` to extract a bound method:

```evie
class Dog(name) {
    fn speak() => this.name + " barks: Woof!"
}

class LoudDog(name) : Dog {
    fn speak() {
        return super.speak() + "!!"
    }
}

io.println(LoudDog("Max").speak())   // Max barks: Woof!!!
```

### Polymorphic Type Checking (`is` Operator)
Subclasses satisfy both their own class type and all ancestor class types:

```evie
class Animal(name) {}
class Dog(name) : Animal {}
class Cat(name) : Animal {}

d := Dog("Rex")
c := Cat("Luna")

io.println(d is Dog)      // true
io.println(d is Animal)   // true: a Dog is an Animal
io.println(c is Animal)   // true
io.println(c is Dog)      // false
```

### Classes and Concurrency
Class instances need no locking. Fibers of an instance never run at the same time, so a method like `fn inc() { this.count = this.count + 1 }` called from several tasks always counts every call. Run this and look at who ran when: the two tasks never overlap.

```evie
package main imports("io")

class Counter(count) {
    fn inc() {
        this.count += 1
    }
}

fn hammer(counter, times) {
    var i := 0
    while i < times {
        counter.inc()
        i += 1
    }
}

fn main() {
    c := Counter(0)
    await.all(go hammer(c, 1000), go hammer(c, 1000))
    io.println(c.count)   // 2000, every time
}
```
