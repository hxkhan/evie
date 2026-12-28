---
title: Classes
section: Basics
ref: Classes & Object-Oriented Programming | classes-object-oriented-programming
---
A class names its fields in parentheses, and calling the class makes an instance. A class can extend one parent with `:` and replace its methods. `is` asks what something is, parents included.

```evie
package main imports("io")

class Animal(name) {
    fn speak() => `{this.name} makes a sound`
}

class Dog(name) : Animal {
    fn speak() => `{this.name} says woof`
}

fn main() {
    pets := [Animal("Milo"), Dog("Rex")]
    for pet in pets {
        io.println(pet.speak(), "| a dog:", pet is Dog)
    }
}
```

## Your turn
- Add a `Cat` that says meow, and put one in `pets`.
- Give `Dog` a field `var tricks := 0` and a method `learn()` that adds one to `this.tricks`.

```evie solution
package main imports("io")

class Animal(name) {
    fn speak() => `{this.name} makes a sound`
}

class Dog(name) : Animal {
    var tricks := 0

    fn speak() => `{this.name} says woof`
    fn learn() {
        this.tricks += 1
    }
}

class Cat(name) : Animal {
    fn speak() => `{this.name} says meow`
}

fn main() {
    rex := Dog("Rex")
    rex.learn()
    rex.learn()

    for pet in [Animal("Milo"), rex, Cat("Luna")] {
        io.println(pet.speak(), "| an animal:", pet is Animal)
    }
    io.println("Rex knows", rex.tricks, "tricks")
}
```
