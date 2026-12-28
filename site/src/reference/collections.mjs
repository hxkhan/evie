// The methods of the built-in collections, as the reference shows them: for
// each kind a value the reader can change, and the calls to try on it. The
// build runs every call to put its real result on the page, the page runs
// them again as the reader edits, and the tests check that none of them fails.
//
// A row is [call, what it does]. A call that alters the value needs no mark:
// the page compares the value before and after, and shows what it became.
import { tokenize } from "../evie-syntax.js";

export const kinds = [
  {
    id: "array-methods",
    title: "Array Methods",
    intro: "An array is an ordered list. Positions start at 0, and a negative one counts from the end.",
    name: "arr",
    value: "[3, 1, 4, 1, 5]",
    view: "items",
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
    intro: "An object maps names to values, and remembers the order the names were added in.",
    name: "obj",
    value: '{ name: "John", age: 25 }',
    view: "entries",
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
    ],
  },
  {
    id: "string-methods",
    title: "String Methods",
    intro: "A string never changes: every method gives a new one. Positions and lengths count characters, not bytes, so `é` is one.",
    name: "s",
    value: '"  Héllo, Evie!  "',
    view: "chars",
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
    name: "buf",
    value: 'buffer("hi")',
    view: "bytes",
    // a buffer has no literal to show, so it is shown as the text it holds
    shown: "buf.string()",
    wrap: ["buffer(", ")"],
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
];

// ---------------------------------------------------------------- answers

// run is how a program is run: it resolves to { error?, result?, out }, the
// way evie.wasm reports it, in the build, on the page and in the tests alike.

const declare = (kind, value) => `${kind.name} := ${value}\n`;
const shown = (kind) => kind.shown ?? kind.name;
// what a value looks like, taken from the one-element array it was put in so
// that a string keeps its quotes
const inside = (result) => result.slice(1, -1).replace(/^<buffer 0x[0-9a-f]+>$/, "a buffer");
const firstLine = (error) => error.split("\n")[0].replace(/^error(\[[^\]]*\])?: /, "");

// before is the value as it stands, or the error in it
export async function before(run, kind, value = kind.value) {
  const r = await run(`${declare(kind, value)}[${shown(kind)}\n]`);
  return r.error ? { error: firstLine(r.error) } : { value: r.result };
}

// answer is what a call does to the value: what it gives (null for a
// statement, which gives nothing), what the value became if it changed, or
// the error it raised
export async function answer(run, kind, call, value = kind.value, start) {
  if (call.trim() === "") return { gives: null, after: null };
  start ??= await before(run, kind, value);
  if (start.error) return { error: start.error };
  const d = declare(kind, value);
  let gives = null;
  const wrapped = await run(`${d}[${call}\n]`);
  if (wrapped.error) {
    // a statement is no element of an array; anything else fails here too
    const raw = await run(`${d}${call}`);
    if (raw.error) return { error: firstLine(raw.error) };
  } else gives = inside(wrapped.result);
  const end = await run(`${d}${call}\n[${shown(kind)}\n]`);
  const after = !end.error && end.result !== start.value ? inside(end.result) : null;
  return { gives, after };
}

// parts is the value taken apart for its picture: an array's elements, an
// object's entries, a string's characters or a buffer's bytes
export async function parts(run, kind, value = kind.value) {
  const d = declare(kind, value);
  const n = kind.name;
  const program = {
    items: `${d}io.print(json.encode(${n}.map(fn(x) => string(x))))`,
    entries: `${d}io.print(json.encode(${n}.keys().map(fn(k) => [k, string(${n}[k])])))`,
    chars: `${d}io.print(json.encode(${n}.chars()))`,
    bytes: `${d}var bytes := []\nfor b in ${n} {\n    bytes.push(string(b))\n}\nio.print(json.encode(bytes))`,
  }[kind.view];
  const r = await run(program);
  if (r.error) return null;
  try {
    return JSON.parse(r.out);
  } catch {
    return null;
  }
}

// ---------------------------------------------------------------- markup

export const escapeHTML = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");

export const highlight = (code) =>
  tokenize(code)
    .map(([text, type]) => (type ? `<span class="t-${type}">${escapeHTML(text)}</span>` : escapeHTML(text)))
    .join("");

const wrapped = (kind, value) => (kind.wrap ? `${kind.wrap[0]}${value}${kind.wrap[1]}` : value);

// answerHTML is what a row shows for its call
export function answerHTML(kind, a) {
  if (a.error) return `<span class="lab__error">${escapeHTML(a.error)}</span>`;
  const gives = a.gives === null ? "" : a.gives === "a buffer" ? `<span class="lab__quiet">a buffer</span>` : `<code>${highlight(a.gives)}</code>`;
  const after = a.after === null ? "" : `<span class="lab__after"><span>${kind.name} is now</span> <code>${highlight(wrapped(kind, a.after))}</code></span>`;
  // a call that gives back the value it changed says so once
  if (a.after !== null && a.gives === a.after) return after;
  return gives + after || `<span class="lab__quiet">gives nothing</span>`;
}

const maxCells = 32;

// pictureHTML draws the value: its parts in boxes, numbered from both ends
export function pictureHTML(kind, list) {
  if (list === null) return `<span class="lab__error">This is not ${kind.view === "entries" ? "an object" : kind.view === "items" ? "an array" : kind.view === "chars" ? "a string" : "a buffer"} that can be shown.</span>`;
  if (list.length === 0) return `<span class="lab__quiet">empty</span>`;
  if (kind.view === "entries") {
    return `<ul class="lab__entries">${list.map(([k, v]) => `<li><span>${escapeHTML(k)}</span><span>${escapeHTML(v)}</span></li>`).join("")}</ul>`;
  }
  const cell = (text, i) =>
    `<li><span class="lab__at">${i}</span><span class="lab__cell${text === " " ? " lab__cell--space" : ""}">${text === " " ? "␣" : escapeHTML(text)}</span><span class="lab__at">${i - list.length}</span></li>`;
  const more = list.length > maxCells ? `<li class="lab__more">and ${list.length - maxCells} more</li>` : "";
  return `<ol class="lab__cells">${list.slice(0, maxCells).map(cell).join("")}${more}</ol>`;
}
