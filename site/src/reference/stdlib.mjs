// The standard library: what each package holds, and for the functions that
// have something to show, calls the reader can change. See lab.mjs for what a
// table is made of.
export default {
  intro:
    "Import a package by name: `package main imports(\"math\", \"json\")`. Functions marked **yields** wait on the outside world and let other tasks run while they wait (see Shared State under Concurrency); no other standard function yields. Arguments of the wrong type raise an error that names the function and the argument.\n\nThe calls on this page are live: change one and Evie answers as you type.",
  tables: [
    {
      id: "io",
      title: "`io`",
      intro:
        "Reads and writes use the engine's `Options.Stdin` and `Options.Stdout` (defaulting to `os.Stdin` and `os.Stdout`).\n\n| function | does |\n| :-- | :-- |\n| `print(...values)`, `println(...values)` | write the values separated by spaces |\n| `prompt(message)` | print a message and read a line (`nil` at EOF); **yields** |\n| `readln()` | read a line (`nil` at EOF); **yields** |",
      vars: [],
      groups: [],
    },
    {
      id: "math",
      title: "`math`",
      intro: "",
      vars: [{ name: "x", value: "-7.5" }],
      groups: [
        {
          title: "Rounding and sign",
          rows: [
            ["math.abs(x)", "Its size, without the sign."],
            ["math.sign(x)", "-1, 0 or 1."],
            ["math.floor(x)", "Down to a whole number."],
            ["math.ceil(x)", "Up to a whole number."],
            ["math.round(x)", "To the nearest whole number."],
            ["math.trunc(x)", "Without its fraction."],
          ],
        },
        {
          title: "Powers and logarithms",
          rows: [
            ["math.sqrt(16)", "Square root."],
            ["math.cbrt(27)", "Cube root."],
            ["math.pow(2, 10)", "One number to the power of another."],
            ["math.exp(1)", "`e` to a power."],
            ["math.log(math.e)", "Natural logarithm. Also `log2` and `log10`."],
            ["math.hypot(3, 4)", "The long side of a right triangle."],
          ],
        },
        {
          title: "Trigonometry, in radians",
          note: "`sin`, `cos`, `tan`, `asin`, `acos`, `atan`, `atan2(y, x)`, `sinh`, `cosh` and `tanh`.",
          rows: [
            ["math.sin(math.pi / 2)", ""],
            ["math.cos(0)", ""],
            ["math.atan2(1, 1) * 4", ""],
          ],
        },
        {
          title: "Picking and limiting",
          rows: [
            ["math.min(3, 1, 2)", "The smallest of the arguments."],
            ["math.max([3, 1, 2])", "Or of one array."],
            ["math.clamp(x, 0, 1)", "A number held inside a range."],
          ],
        },
        {
          title: "Constants and checks",
          rows: [
            ["math.pi", ""],
            ["math.e", ""],
            ["math.maxSafeInt", "The largest whole number that is exact."],
            ["math.inf", ""],
            ["math.isInf(math.inf)", "Also `isNaN` and `isFinite`."],
            ["math.isNaN(math.nan)", "`nan` is what an impossible sum gives. It equals nothing, itself included."],
          ],
        },
        {
          title: "Chance",
          rows: [
            ["math.random()", "A number from 0 up to, but not reaching, 1.", { fresh: true }],
            ["math.randomInt(1, 6)", "A whole number in a range, both ends included.", { fresh: true }],
            ['math.pick(["rock", "paper", "scissors"])', "One element of an array, any of them as likely as another.", { fresh: true }],
            ["math.shuffle([1, 2, 3, 4, 5])", "A new array in a random order. The array it was given stays as it was.", { fresh: true }],
            ["math.pick([])", "There is nothing to pick from an empty array.", { fails: true }],
          ],
        },
      ],
    },
    {
      id: "fs",
      title: "`fs`",
      intro:
        "The functions that touch the disk **yield**. On this page the disk is a small one that lives in your browser and holds `hello.txt`.\n\n| function | does |\n| :-- | :-- |\n| `readFile(path)`, `readText(path)` | a file as a buffer or as a string; **yields** |\n| `writeFile(path, content)`, `appendFile(path, content)` | write or append a string or buffer; **yields** |\n| `exists(path)`, `isDir(path)` | tests; **yields** |\n| `list(dir)` | sorted names in a directory; **yields** |\n| `mkdir(dir)` | create a directory and its parents; **yields** |\n| `remove(path)`, `rename(from, to)` | remove a file or directory tree, move it; **yields** |\n| `join(...parts)`, `base(path)`, `dir(path)`, `ext(path)` | path helpers; these do not touch the disk and do not yield |",
      vars: [{ name: "path", value: '"hello.txt"' }],
      groups: [
        {
          title: "Reading",
          rows: [
            ["fs.exists(path)", "Whether there is something at a path."],
            ["fs.isDir(path)", "Whether it is a directory."],
            ["fs.readText(path).trim()", "`readText` gives a file as a string, here without the new line at its end."],
            ["fs.readFile(path).len()", "`readFile` gives a buffer, here asked for its size."],
            ['fs.readText("missing.txt")', "A file that is not there is an error of kind `notFound`.", { fails: true }],
          ],
        },
        {
          title: "Paths",
          note: "These only look at the text of a path.",
          rows: [
            ['fs.join("docs", "guide", path)', "Parts joined into one path."],
            ['fs.base("docs/guide/intro.md")', "The last part."],
            ['fs.dir("docs/guide/intro.md")', "Everything before it."],
            ["fs.ext(path)", "The extension, with its dot."],
          ],
        },
      ],
    },
    {
      id: "time",
      title: "`time`",
      intro:
        "Times are milliseconds since the Unix epoch, so they compare and subtract like any number. `wait(ms)` (also `sleep`, `timer`) pauses the current task and **yields**.",
      vars: [{ name: "t", value: 'time.parse("2026-01-02T03:04:05Z")' }],
      groups: [
        {
          title: "Now",
          rows: [
            ["time.now()", "The current time.", { fresh: true }],
            ["time.format(time.now())", "As text.", { fresh: true }],
            ["time.since(t)", "Milliseconds that have passed since a time.", { fresh: true }],
            ["time.clock()", "A clock that only runs forwards, for measuring.", { fresh: true }],
          ],
        },
        {
          title: "Text and back",
          rows: [
            ["t", "`parse` reads an RFC 3339 time."],
            ["time.format(t)", "`format` writes one, in UTC."],
            ['time.format(t, "2006-01-02")', "Or follows a [Go layout](https://pkg.go.dev/time#pkg-constants)."],
            ['time.parse("02/01/2026", "02/01/2006")', "`parse` takes a layout too."],
          ],
        },
        {
          title: "Durations",
          note: "`second`, `minute`, `hour` and `day`, in milliseconds.",
          rows: [
            ["time.hour", ""],
            ["time.format(t + 2 * time.day)", "Times and durations are numbers, so they add."],
          ],
        },
      ],
    },
    {
      id: "os",
      title: "`os`",
      intro:
        "What the program was started with, and how it ends.\n\n| member | is |\n| :-- | :-- |\n| `args` | the arguments after the file name, as an array of strings |\n| `env(name)` | the value of an environment variable, or `nil` when it is not set |\n| `platform` | the name of the operating system, such as `\"linux\"`, `\"windows\"` or `\"darwin\"` |\n| `exit(code?)` | stops the program and all its tasks; the code is 0 when left out |\n\n`evie script.ev one two` gives `os.args` as `[\"one\", \"two\"]`. A `main` that takes parameters receives the same arguments.\n\n`os.exit` cannot be caught, and nothing after it runs. The `evie` command ends with the code, from 0 to 255, where 0 says all went well. A host that embeds Evie gets an error whose cause is an `*os.ExitError`, and its process carries on.\n\nAn engine that is confined to a file system with `Options.FS`, as the one on this page is, sees no environment variables.",
      vars: [],
      groups: [
        {
          rows: [
            ["os.args", "This page starts its programs without arguments."],
            ["os.args.len()", "How many there are."],
            ['os.env("HOME")', "Not set here, so `nil`."],
            ["os.platform", "Here `\"js\"`, since this page runs Evie in your browser."],
          ],
        },
      ],
    },
    {
      id: "json",
      title: "`json`",
      intro: "",
      vars: [{ name: "value", value: '{ name: "Ada", tags: ["go", "evie"], admin: true }' }],
      groups: [
        {
          rows: [
            ["json.encode(value)", "A value as JSON text."],
            ['json.decode("[1, 2, {\\"ok\\": null}]")', "JSON text as a value. `null` becomes `nil`."],
            ["json.decode(json.encode(value)).tags", "There and back again."],
            ["json.encode(math.nan)", "NaN and infinity have no JSON. Functions, tasks, errors and cycles are refused too.", { fails: true }],
            ['json.decode("{oops")', "Text that is not JSON is an error.", { fails: true }],
          ],
        },
      ],
    },
  ],
};
