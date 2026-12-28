// What the reference's live tables are made of, shared by the build, the
// page and the tests.
//
// A page is { intro, tables }. A table is
//
//	{ id, title, intro, setup?, vars, groups }
//
// vars are the values the reader can change, each { name, value } and:
// mutable (declared with var), view (how to draw it: "items", "entries",
// "chars" or "bytes"), shown and wrap (for a value with no literal: the
// expression that shows it, and what to put around that). setup is code that
// comes first, shown above the table. A group is { title?, note?, rows }, and
// a row is [call, what it does, { fails?, fresh? }?]: fails for a call that
// is an error on purpose, fresh for one whose answer differs every time.
//
// A call that alters a value needs no mark: the value is compared before and
// after, and the row says what it became.
import { tokenize } from "../evie-syntax.js";

// run is how a program is run: it resolves to { error?, result?, out }, the
// way evie.wasm reports it.

export const defaults = (table) => table.vars.map((v) => v.value);

const declare = (table, values) =>
  (table.setup ? `${table.setup}\n` : "") + table.vars.map((v, i) => `${v.mutable ? "var " : ""}${v.name} := ${values[i]}\n`).join("");
const shown = (v) => v.shown ?? v.name;
// what a value looks like, taken from the one-element array it was put in so
// that a string keeps its quotes
const inside = (result) => result.slice(1, -1).replace(/^<buffer 0x[0-9a-f]+>$/, "a buffer");
const firstLine = (error) => error.split("\n")[0].replace(/^error(\[[^\]]*\])?: /, "");

// before is the values as they stand, or the error in one of them
export async function before(run, table, values = defaults(table)) {
  const d = declare(table, values);
  if (table.vars.length === 0) {
    const r = await run(`${d}nil`);
    return r.error ? { error: firstLine(r.error) } : { values: [] };
  }
  const seen = [];
  for (const v of table.vars) {
    const r = await run(`${d}[${shown(v)}\n]`);
    if (r.error) return { error: firstLine(r.error) };
    seen.push(r.result);
  }
  return { values: seen };
}

// answer is what a call does: what it gives (null for a statement, which
// gives nothing), what each value it changed became, or the error it raised
export async function answer(run, table, call, values = defaults(table), start) {
  if (call.trim() === "") return { gives: null, after: [] };
  start ??= await before(run, table, values);
  if (start.error) return { error: start.error };
  const d = declare(table, values);
  let gives = null;
  const wrapped = await run(`${d}[${call}\n]`);
  if (wrapped.error) {
    // a statement is no element of an array; anything else fails here too
    const raw = await run(`${d}${call}`);
    if (raw.error) return { error: firstLine(raw.error) };
  } else gives = inside(wrapped.result);
  const after = [];
  for (const [i, v] of table.vars.entries()) {
    // an expression is run inside brackets here too: on a line of its own, one
    // that starts with an operator, as -a does, would carry on the line before
    const end = await run(`${d}${gives === null ? call : `__gives := [${call}\n]`}\n[${shown(v)}\n]`);
    if (!end.error && end.result !== start.values[i]) after.push({ name: v.name, value: inside(end.result), wrap: v.wrap });
  }
  return { gives, after };
}

const printed = async (run, program) => {
  const r = await run(program);
  if (r.error) return null;
  try {
    return JSON.parse(r.out);
  } catch {
    return null;
  }
};
const print = (expr) => `io.print(json.encode(${expr}))`;

// parts is a value taken apart for its picture: an array's elements, an
// object's entries, a string's characters or a buffer's bytes
export function parts(run, table, i, values = defaults(table)) {
  const d = declare(table, values);
  const { name: n, view } = table.vars[i];
  return printed(
    run,
    {
      items: `${d}${print(`${n}.map(fn(x) => string(x))`)}`,
      entries: `${d}${print(`${n}.keys().map(fn(k) => [k, string(${n}[k])])`)}`,
      chars: `${d}${print(`${n}.chars()`)}`,
      bytes: `${d}var bytes := []\nfor b in ${n} {\n    bytes.push(string(b))\n}\n${print("bytes")}`,
    }[view],
  );
}

// ---------------------------------------------------------------- marks

// Which parts of the first value a call works on, for the picture to light
// up: positions for an array, a string or a buffer, names for an object. The
// call is taken apart just far enough to ask Evie itself, so a slice with
// negative ends or a function that picks elements is answered by the real
// thing. A call this cannot read marks nothing.

// the index of the bracket that closes the one at s[open], or -1
function closing(s, open) {
  let depth = 0;
  for (let i = open; i < s.length; i++) {
    const c = s[i];
    if (c === '"' || c === "`") {
      for (i++; i < s.length && s[i] !== c; i++) if (s[i] === "\\") i++;
    } else if ("([{".includes(c)) depth++;
    else if (")]}".includes(c) && --depth === 0) return i;
  }
  return -1;
}

function hasColon(s) {
  let depth = 0;
  for (let i = 0; i < s.length; i++) {
    const c = s[i];
    if (c === '"' || c === "`") {
      for (i++; i < s.length && s[i] !== c; i++) if (s[i] === "\\") i++;
    } else if ("([{".includes(c)) depth++;
    else if (")]}".includes(c)) depth--;
    else if (c === ":" && depth === 0) return true;
  }
  return false;
}

// name.method(args), name[inside] or name.field, each perhaps assigned to
function takeApart(name, call) {
  const t = call.trim();
  if (!t.startsWith(name)) return null;
  const rest = t.slice(name.length);
  const assigned = /^\s*(=(?!=).*)?$/;
  if (rest[0] === "[") {
    const end = closing(rest, 0);
    return end > 0 && assigned.test(rest.slice(end + 1)) ? { inside: rest.slice(1, end) } : null;
  }
  const m = /^\.([A-Za-z_]\w*)/.exec(rest);
  if (!m) return null;
  const tail = rest.slice(m[0].length);
  if (tail[0] === "(") return closing(tail, 0) === tail.length - 1 ? { method: m[1], args: tail.slice(1, -1) } : null;
  return /^\s*(\?|=(?!=).*)?$/.test(tail) ? { field: m[1] } : null;
}

const range = (from, to) => Array.from({ length: Math.max(0, to - from) }, (_, k) => from + k);

export async function marks(run, table, call, values = defaults(table)) {
  const v = table.vars[0];
  const c = v?.view ? takeApart(v.name, call) : null;
  if (!c) return [];
  const d = declare(table, values);
  const n = v.name;
  const ask = (body) => printed(run, d + body);

  if (v.view === "entries") {
    if (c.field) return [c.field];
    if (c.inside) return (await ask(print(`[${c.inside}]`))) ?? [];
    if (["has", "contains", "remove", "delete"].includes(c.method)) return (await ask(print(`[${c.args}]`))) ?? [];
    if (["keys", "values"].includes(c.method)) return (await ask(print(`${n}.keys()`))) ?? [];
    return [];
  }

  // the positions themselves, for Evie to slice and pick from
  const at = `var __at := []\nfor __i, __x in ${n} {\n    __at.push(__i)\n}\n`;
  if (c.inside !== undefined) return (await ask(at + print(hasColon(c.inside) ? `__at[${c.inside}]` : `[__at[${c.inside}]]`))) ?? [];
  if (c.method === "slice") return (await ask(at + print(`__at.slice(${c.args})`))) ?? [];

  if (v.view === "items") {
    const picked = `__at.filter(fn(__k) => (${c.args})(${n}[__k]))`;
    const equal = `__at.filter(fn(__k) => ${n}[__k] == (${c.args}))`;
    const expr = {
      pop: "__at.slice(-1)",
      map: "__at",
      filter: picked,
      some: picked,
      every: picked,
      find: `${picked}.slice(0, 1)`,
      findIndex: `${picked}.slice(0, 1)`,
      contains: equal,
      index: `${equal}.slice(0, 1)`,
      indexOf: `${equal}.slice(0, 1)`,
    }[c.method];
    return expr ? ((await ask(at + print(expr))) ?? []) : [];
  }

  if (v.view === "chars") {
    if (["trim", "trimStart", "trimEnd"].includes(c.method)) {
      const kept = await ask(print(`[${n}.len() - ${n}.trimStart().len(), ${n}.trimEnd().len(), ${n}.len()]`));
      if (!kept) return [];
      const [start, end, len] = kept;
      return c.method === "trim" ? range(start, end) : c.method === "trimStart" ? range(start, len) : range(0, end);
    }
    if (["index", "lastIndex", "contains", "count", "startsWith", "endsWith"].includes(c.method)) {
      // every place the text occurs, then the ones this method is about
      const found = await ask(
        `${at}__text := (${c.args})\n__n := __text.len()\nvar __hits := []\nfor __k in __at {\n    if __n > 0 {\n        if __k + __n <= __at.len() {\n            if ${n}.slice(__k, __k + __n) == __text {\n                __hits.push(__k)\n            }\n        }\n    }\n}\n${print("[__hits, __n, __at.len()]")}`,
      );
      if (!found) return [];
      const [hits, size, len] = found;
      const which = {
        index: hits.slice(0, 1),
        lastIndex: hits.slice(-1),
        startsWith: hits.filter((h) => h === 0),
        endsWith: hits.filter((h) => h === len - size),
      }[c.method];
      return (which ?? hits).flatMap((h) => range(h, h + size));
    }
  }
  return [];
}

// ---------------------------------------------------------------- markup

export const escapeHTML = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");

export const highlight = (code) =>
  tokenize(code)
    .map(([text, type]) => (type ? `<span class="t-${type}">${escapeHTML(text)}</span>` : escapeHTML(text)))
    .join("");

// answerHTML is what a row shows for its call
export function answerHTML(a) {
  if (a.error) return `<span class="lab__error">${escapeHTML(a.error)}</span>`;
  // a call that gives back the value it changed says so once
  const again = a.after.length === 1 && a.after[0].value === a.gives;
  const gives = a.gives === null || again ? "" : a.gives === "a buffer" ? `<span class="lab__quiet">a buffer</span>` : `<code>${highlight(a.gives)}</code>`;
  const after = a.after
    .map((v) => `<span class="lab__after"><span>${v.name} is now</span> <code>${highlight(v.wrap ? `${v.wrap[0]}${v.value}${v.wrap[1]}` : v.value)}</code></span>`)
    .join("");
  return gives + after || `<span class="lab__quiet">gives nothing</span>`;
}

const maxCells = 32;
const what = { items: "an array", entries: "an object", chars: "a string", bytes: "a buffer" };

// pictureHTML draws a value: its parts in boxes, numbered from both ends
export function pictureHTML(view, list) {
  if (list === null) return `<span class="lab__error">This is not ${what[view]} that can be shown.</span>`;
  if (list.length === 0) return `<span class="lab__quiet">empty</span>`;
  if (view === "entries") {
    return `<ul class="lab__entries">${list.map(([k, v]) => `<li data-at="${escapeHTML(k)}"><span>${escapeHTML(k)}</span><span>${escapeHTML(v)}</span></li>`).join("")}</ul>`;
  }
  const cell = (text, i) =>
    `<li data-at="${i}"><span class="lab__at">${i}</span><span class="lab__cell${text === " " ? " lab__cell--space" : ""}">${text === " " ? "␣" : escapeHTML(text)}</span><span class="lab__at">${i - list.length}</span></li>`;
  const more = list.length > maxCells ? `<li class="lab__more">and ${list.length - maxCells} more</li>` : "";
  return `<ol class="lab__cells">${list.slice(0, maxCells).map(cell).join("")}${more}</ol>`;
}
