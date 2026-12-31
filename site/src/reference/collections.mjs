// The methods of the built-in collections: for each kind a value the reader
// can change, drawn with its positions, and the calls to try on it. See
// lab.mjs for what a table is made of.
export default {
  intro:
    "Every call on this page is live. Change a value, or any call, and the results follow: they come from Evie itself, running in your browser. Point at a call to see which part of the value it works on.",
  tables: [
  {
    id: "array-methods",
    title: "Array Methods",
    intro: "An array is an ordered list. Positions start at 0, and a negative one counts from the end.",
    vars: [{ name: "arr", value: "[3, 1, 4, 1, 5]", view: "items" }],
    groups: [
      {
        title: "Looking",
        rows: [
          ["arr.len()", "How many elements it has."],
          ["arr.contains(4)", "Whether a value is in it."],
          ["arr.index(1)", "Where a value first is, or -1. Also `indexOf`."],
          ["arr.find(fn(x) => x > 3)", "The first element the function accepts, or `nil`."],
          ["arr.findIndex(fn(x) => x > 3)", "Where that element is, or -1."],
          ["arr.some(fn(x) => x > 4)", "Whether the function accepts at least one."],
          ["arr.every(fn(x) => x > 0)", "Whether it accepts all of them. True for an empty array."],
        ],
      },
      {
        title: "Making a new array",
        note: "None of these touch the array they are called on.",
        rows: [
          ["arr.slice(1, 3)", "The elements from one position up to another. The end is optional, and `arr[1:3]` means the same."],
          ["arr.map(fn(x) => x * 10)", "Each element, passed through the function."],
          ["arr.filter(fn(x) => x > 1)", "The elements the function accepts."],
          ["arr.reverse()", "The elements in the opposite order."],
          ["arr.sort()", "Numbers ascending, or strings by code point."],
          ["arr.sort(fn(a, b) => a > b)", "Any order: the function says whether `a` goes before `b`. Equal elements keep their order."],
        ],
      },
      {
        title: "Boiling it down",
        rows: [
          ["arr.reduce(fn(sum, x) => sum + x, 0)", "One value from all of them. Without the start value it begins with the first element."],
          ['arr.map(fn(x) => string(x)).join("-")', "`join` glues an array of strings together."],
        ],
      },
      {
        title: "Changing it in place",
        note: "These change the array itself, which is allowed even when its name was bound without `var`.",
        rows: [
          ["arr.push(9)", "Adds to the end. Also `append`."],
          ["arr.pop()", "Takes the last element off and gives it back."],
          ["arr[0] = 7", "Replaces one element."],
        ],
      },
    ],
  },
  {
    id: "object-methods",
    title: "Object Methods",
    intro:
      "An object maps names to values, and remembers the order the names were added in. Its methods are the same for every object: a key named like one of them, such as `len` or `keys`, does not hide the method, and is read and written with a subscript.",
    vars: [{ name: "obj", value: '{ name: "John", age: 25 }', view: "entries" }],
    groups: [
      {
        title: "Looking",
        rows: [
          ["obj.len()", "How many entries it has."],
          ["obj.keys()", "Its names, in the order they were added."],
          ["obj.values()", "Its values, in the same order."],
          ['obj.has("name")', "Whether a name is there. Also `contains`."],
          ["obj.email?", "The same question, asked of a field."],
        ],
      },
      {
        title: "Changing it in place",
        rows: [
          ['obj.email = "john@example.com"', "Adds an entry, or replaces one."],
          ['obj.remove("age")', "Takes an entry out and gives its value back. Also `delete`."],
          ["obj.clear()", "Takes every entry out."],
        ],
      },
      {
        title: "A key named like a method",
        rows: [
          ['obj["len"] = 3', "A subscript writes any name."],
          ['{ len: 3, keys: 2 }["len"]', "And reads it."],
          ["{ len: 3, keys: 2 }.len()", "The method still counts the entries."],
          ["obj.len = 3", "With a dot, the name is the method, which cannot be replaced.", { fails: true }],
        ],
      },
    ],
  },
  {
    id: "string-methods",
    title: "String Methods",
    intro: "A string never changes: every method gives a new one. Positions and lengths count characters, not bytes, so `é` is one.",
    vars: [{ name: "s", value: '"  Héllo, Evie!  "', view: "chars" }],
    groups: [
      {
        title: "Looking",
        rows: [
          ["s.len()", "How many characters it has."],
          ['s.contains("Evie")', "Whether some text is in it."],
          ['s.startsWith("  H")', "Whether it begins with some text."],
          ['s.endsWith("!")', "Whether it ends with some text."],
          ['s.index("l")', "Where some text first is, or -1."],
          ['s.lastIndex("l")', "Where it last is, or -1."],
          ['s.count("l")', "How many times it occurs."],
        ],
      },
      {
        title: "Trimming and padding",
        rows: [
          ["s.trim()", "Without the white space at either end."],
          ["s.trimStart()", "Without the white space at the start."],
          ["s.trimEnd()", "Without the white space at the end."],
          ['"v1.2".trimPrefix("v")', "Without some text at the start, if it is there."],
          ['"a.ev".trimSuffix(".ev")', "Without some text at the end, if it is there."],
          ['"7".padStart(3, "0")', "Filled out at the start to a length."],
          ['"ab".padEnd(5, "xy")', "Filled out at the end to a length."],
        ],
      },
      {
        title: "Rewriting",
        rows: [
          ["s.toUpper()", "In capitals."],
          ["s.toLower()", "In small letters."],
          ['s.replace("l", "L")', "With every occurrence of some text replaced."],
          ['s.replaceFirst("l", "L")', "With only the first one replaced."],
          ["s.trim().reverse()", "Back to front."],
          ['"ab".repeat(3)', "Several times over."],
          ["s.slice(2, 7)", "The characters from one position up to another. `s[2:7]` means the same."],
        ],
      },
      {
        title: "Taking it apart",
        rows: [
          ['"a,b,c".split(",")', "The pieces between a separator."],
          ["s.fields()", "The words, split at any white space."],
          ['"x\\ny\\n".lines()', "The lines."],
          ['"héy".chars()', "The characters."],
        ],
      },
    ],
  },
  {
    id: "buffer-methods",
    title: "Buffer Methods",
    intro:
      "A buffer is a run of bytes that can change, for files and other binary data. `buffer()` also takes a size, an array of bytes or another buffer, and `fs.readFile` gives one.",
    vars: [{ name: "buf", value: 'buffer("hi")', view: "bytes", shown: "buf.string()", wrap: ["buffer(", ")"] }],
    groups: [
      {
        title: "Looking",
        rows: [
          ["buf.len()", "How many bytes it has."],
          ["buf[0]", "One byte, as a number from 0 to 255."],
          ["buf.slice(0, 1).string()", "`slice` copies part of it into a new buffer. `buf[0:1]` means the same."],
          ["buf.string()", "Its bytes as text. `string(buf)` means the same."],
        ],
      },
      {
        title: "Changing it in place",
        rows: [
          ['buf.push("!")', "Adds a byte, a string or another buffer to the end. Also `append`."],
          ["buf[0] = 72", "Replaces one byte."],
        ],
      },
    ],
  },
  ],
};
