---
title: Loops and switch
section: Basics
ref: For Loops | control-flow#for-loops-for-in
ref: Switch Statements | control-flow#switch-statements
---
One loop, `for ... in`, walks arrays, objects and strings, with an index or a key when you ask for two names. A `switch` without a value picks the first case that is true, and cases never fall through.

```evie
package main imports("io")

fn grade(score) {
    switch {
    case score >= 90:
        return "A"
    case score >= 80:
        return "B"
    default:
        return "C"
    }
}

fn main() {
    for i, score in [95, 84, 61] {
        io.println(i, score, grade(score))
    }
    for fruit, count in { apples: 3, pears: 5 } {
        io.println(fruit, count)
    }
}
```

## Your turn
- Add a case so that a score under 70 is an "F".
- Skip the scores under 70 in the first loop with `continue`.

```evie solution
package main imports("io")

fn grade(score) {
    switch {
    case score >= 90:
        return "A"
    case score >= 80:
        return "B"
    case score < 70:
        return "F"
    default:
        return "C"
    }
}

fn main() {
    for i, score in [95, 84, 61, 75] {
        if score < 70 {
            continue
        }
        io.println(i, score, grade(score))
    }
}
```
