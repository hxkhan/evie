// The operators, as tables of expressions the reader can change. See lab.mjs
// for what a table is made of.
export default {
  intro: "Every expression on this page is live. Change `a` and `b`, or any expression, and Evie works it out again as you type.",
  tables: [
    {
      id: "arithmetic-modulo",
      title: "Arithmetic & Modulo",
      intro: "Numbers are 64-bit floating point, so there is one kind of number and division gives a fraction when it has to.",
      vars: [
        { name: "a", value: "10" },
        { name: "b", value: "3" },
      ],
      groups: [
        {
          rows: [
            ["a + b", "Sum."],
            ["a - b", "Difference."],
            ["a * b", "Product."],
            ["a / b", "Quotient, with its fraction."],
            ["a % b", "Remainder after division."],
            ["-a", "Negation."],
            ["(a + b) * 2", "Parentheses group, and `*`, `/` and `%` come before `+` and `-`."],
            ['"ev" + "ie"', "`+` also joins two strings."],
            ['a + "1"', "It does not mix the two: convert first, with `string(a)` or `number(\"1\")`.", { fails: true }],
          ],
        },
      ],
    },
    {
      id: "compound-assignment",
      title: "Compound Assignment",
      intro: "An operator and `=` together change a binding in place. The binding has to be declared with `var`.",
      vars: [{ name: "x", value: "10", mutable: true }],
      groups: [
        {
          rows: [
            ["x += 5", "Adds to it."],
            ["x -= 2", "Subtracts from it."],
            ["x *= 2", "Multiplies it."],
            ["x /= 4", "Divides it."],
            ["x %= 4", "Leaves the remainder."],
            ["x++", "Adds one. `x++` and `x--` are statements: they stand on a line of their own and have no value."],
            ["x--", "Takes one away."],
          ],
        },
      ],
    },
    {
      id: "compound-assignment-on-fields-and-elements",
      title: "On Fields and Elements",
      intro:
        "Compound assignment also works on object fields, class fields and subscripts. The target and key are evaluated once. Because only one task of an instance runs Evie code at a time, `this.count += 1` across concurrent tasks never loses an update.",
      vars: [
        { name: "stats", value: "{ hits: 3 }" },
        { name: "scores", value: "[10, 20, 30]" },
      ],
      groups: [
        {
          rows: [
            ["stats.hits += 1", "A field of an object."],
            ['stats["hits"] *= 2', "The same field, by subscript."],
            ["scores[0] += 5", "An element of an array."],
            ["scores[-1] -= 1", "The last element."],
            ["stats.hits++", "One more, on a field."],
          ],
        },
      ],
    },
    {
      id: "comparisons",
      title: "Comparisons",
      intro:
        "`==` and `!=` compare any two values. `<`, `<=`, `>` and `>=` compare two numbers or two strings; strings compare character by character by Unicode code point, so capitals come first.",
      vars: [
        { name: "a", value: "10" },
        { name: "b", value: "3" },
      ],
      groups: [
        {
          rows: [
            ["a == b", "Equal."],
            ["a != b", "Not equal."],
            ["a < b", "Less than."],
            ["a <= b", "Less than or equal."],
            ["a > b", "Greater than."],
            ["a >= b", "Greater than or equal."],
            ['"apple" < "banana"', "Strings compare in dictionary order."],
            ['"Zebra" < "apple"', "Capitals sort before small letters."],
            ['a == "10"', "A number never equals a string."],
            ['a < "3"', "Ordering a number against a string is an error, not a guess.", { fails: true }],
          ],
        },
      ],
    },
    {
      id: "logical-operators",
      title: "Logical Operators",
      intro: "`&&` and `||` stop as soon as the answer is known, so the right side may never run.",
      vars: [
        { name: "ready", value: "true" },
        { name: "allowed", value: "false" },
      ],
      groups: [
        {
          rows: [
            ["ready && allowed", "True when both are."],
            ["ready || allowed", "True when either is."],
            ["!ready", "The opposite."],
            ["allowed && [][5]", "The right side would be an error, but `allowed` already settled it."],
            ["ready && [][5]", "Here it has to look.", { fails: true }],
          ],
        },
      ],
    },
    {
      id: "type-checking-is-operator",
      title: "Type Checking (`is` Operator)",
      intro: "`is` asks what a value is. With a class it also answers for the class's parents.",
      setup: "class Animal(name) {}\nclass Dog(name) : Animal {}",
      vars: [{ name: "value", value: "42" }],
      groups: [
        {
          title: "Built-in types",
          rows: [
            ["value is number", ""],
            ["value is string", ""],
            ["true is bool", ""],
            ["[1, 2] is array", ""],
            ["{ a: 1 } is object", ""],
            ['error("oops") is error', ""],
            ['buffer("hi") is buffer', ""],
            ["(go math.sqrt(2)) is task", "`go` gives a task, whatever the call returns."],
            ["nil is nil", "`nil` is its own type, with one value."],
            ["value is nil", ""],
          ],
        },
        {
          title: "Classes",
          rows: [
            ['Dog("Rex") is Dog', "An instance of the class."],
            ['Dog("Rex") is Animal', "And of its parent."],
            ['Animal("Milo") is Dog', "Not the other way round."],
          ],
        },
      ],
    },
    {
      id: "conversions",
      title: "Conversions",
      intro: "The type names double as functions that convert.",
      vars: [],
      groups: [
        {
          rows: [
            ['number("2.5")', "Text to a number."],
            ["number(true)", "`true` is 1 and `false` is 0."],
            ['number("two")', "Text that is no number is an error.", { fails: true }],
            ["string(42)", "Anything to text."],
            ["bool(0)", "Whether a value counts as true. `0`, `\"\"`, `nil` and `false` do not."],
            ['bool("no")', "Any text that is not empty does."],
          ],
        },
      ],
    },
  ],
};
