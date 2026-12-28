// Runs the playground's evie.wasm under Node, the way the browser worker does,
// and checks a few programs. Build the wasm first: npm run wasm
//
//	node scripts/test-wasm.mjs
import { readFile } from "node:fs/promises";
import { join } from "node:path";
import { fileURLToPath } from "node:url";
import { run } from "./wasm.mjs";

const here = fileURLToPath(new URL(".", import.meta.url));

const cases = [
  { name: "expression", code: "1 + 2", check: (r) => r.result === "3" },
  { name: "program", code: 'package main imports("io")\nfn main() {\n  io.println("hi")\n  return 42\n}', check: (r) => r.out === "hi\n" && r.result === "42" },
  { name: "stdin", code: "x := io.readln()\nx.toUpper()", stdin: "evie\n", check: (r) => r.result === '"EVIE"' || r.result === "EVIE" },
  {
    name: "typed input",
    code: 'package main imports("io")\nfn main() {\n  name := io.prompt("name? ")\n  io.println(`hi {name}`)\n  io.println(io.readln())\n}',
    typed: ["Ada"],
    check: (r) => r.out === "name? hi Ada\nnil\n" && r.reads === 2,
  },
  {
    name: "a run that starts tasks reports their steps",
    code: 'package main imports("time")\nfn nap(ms) { time.wait(ms) }\nfn main() {\n  await.all(go nap(5), go nap(1))\n}',
    // both are started by main as nap, and the shorter one ends first
    check: (r) => {
      const of = (kind) => r.tasks.filter((s) => s[0] === kind);
      return of(0).length === 2 && of(0).every((s) => s[3] === 0 && s[4] === "nap") && of(3).map((s) => s[1]).join() === "2,1";
    },
  },
  { name: "a run without tasks reports none", code: "1 + 1", check: (r) => r.tasks === undefined },
  { name: "error", code: "x := 1 +", check: (r) => typeof r.error === "string" && r.error.includes("error") },
  { name: "sleep", code: 'package main imports("time", "io")\nfn main() {\n  t := go time.sleep(20)\n  await t\n  io.println("woke")\n}', check: (r) => r.out === "woke\n" },
  { name: "fs", code: 'fs.readText("hello.txt").trim()', check: (r) => (r.result ?? "").includes("Hello from") },
];

// every example of the playground runs, with what a user would type, and says
// what it should
const typed = { temperatures: ["21C", "98.6F", ""] };
const expected = {
  hero: "Ada has 70 left",
  words: "times  ## 2",
  shapes: '["wheel", "washer"]',
  closures: "fib(70) = 190392490709135",
  errors: "total: 3.5",
  parallel: "caught: await.timeout",
  shared: "5 of 5 went through, leaving -50\n3 of 5 went through, leaving 10",
  temperatures: "98.6F is 37C",
  fib: "fib(30) = 832040",
};
const examples = JSON.parse(await readFile(join(here, "..", "src", "generated", "examples.json"), "utf8"));
for (const ex of examples) {
  cases.push({
    name: `example ${ex.id}`,
    code: ex.code,
    typed: typed[ex.id],
    check: (r) => !r.error && expected[ex.id] !== undefined && r.out.includes(expected[ex.id]),
  });
}

// every step of the tour runs: its program fails only where the step says it
// should, and its solution never does
const tour = JSON.parse(await readFile(join(here, "..", "src", "generated", "tour.json"), "utf8"));
for (const step of tour) {
  cases.push({ name: `tour ${step.slug}`, code: step.code, check: (r) => Boolean(r.error) === step.expectError });
  if (step.solution) cases.push({ name: `tour ${step.slug}, solution`, code: step.solution, check: (r) => !r.error });
}
// what the steps on shared state claim to print
const tourOutput = { shared: "1000\n", atomic: "500\n" };
const tourSolved = { shared: "500 ", atomic: "1000\n" };
for (const step of tour) {
  if (tourOutput[step.slug]) cases.push({ name: `tour ${step.slug} prints what the lesson says`, code: step.code, check: (r) => r.out === tourOutput[step.slug] });
  if (tourSolved[step.slug]) cases.push({ name: `tour ${step.slug}, solution prints what the lesson says`, code: step.solution, check: (r) => r.out.startsWith(tourSolved[step.slug]) });
}

// the reference's blocks that are offered to run in place do run, and every
// complete program it shows is among them
const reference = JSON.parse(await readFile(join(here, "..", "src", "generated", "reference.json"), "utf8"));
reference.forEach((code, i) => cases.push({ name: `reference example ${i + 1}`, code, check: (r) => !r.error && r.out.length > 0 }));
const syntax = (await readFile(join(here, "..", "..", "docs", "syntax.md"), "utf8")).replaceAll("\r\n", "\n");
const programs = [...syntax.matchAll(/^```\w*\n([\s\S]*?)^```$/gm)].map((m) => m[1].trimEnd()).filter((code) => /^package main\b/.test(code) && /^fn main\(/m.test(code));
cases.push({ name: `the reference's ${programs.length} complete programs run in place`, code: "1", check: () => programs.length >= 3 && programs.every((code) => reference.includes(code)) });

let failed = 0;

// every call in the reference's live tables gives a result, or fails where
// it is meant to, and every value drawn there can be drawn
const lab = await import("../src/reference/lab.mjs");
const pages = {};
for (const file of ["operators", "collections", "stdlib"]) {
  pages[file] = (await import(`../src/reference/${file}.mjs`)).default;
  for (const table of pages[file].tables) {
    const bad = [];
    for (const [i, v] of table.vars.entries()) {
      if (v.view && (await lab.parts(run, table, i)) === null) bad.push(`the picture of ${v.name}`);
    }
    for (const group of table.groups) {
      for (const [call, , options] of group.rows) {
        const a = await lab.answer(run, table, call);
        if (Boolean(a.error) !== Boolean(options?.fails)) bad.push(`${call}: ${a.error ?? "was meant to fail"}`);
      }
    }
    if (bad.length > 0) failed++;
    console.log(`${bad.length ? "FAIL" : "ok  "} reference table ${table.id}`, bad.join("; "));
  }
}
{
  const [arr, obj, str] = pages.collections.tables;
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b);
  const checks = [
    ["a call that changes a value shows what it became", async () => (await lab.answer(run, arr, "arr.push(9)")).after[0]?.value === "[3, 1, 4, 1, 5, 9]"],
    ["a call that changes nothing says nothing more", async () => (await lab.answer(run, arr, "arr.len()")).after.length === 0],
    ["a wrong call shows its error", async () => typeof (await lab.answer(run, arr, "arr.nope()")).error === "string"],
    ["an expression that starts with an operator changes nothing", async () => (await lab.answer(run, pages.operators.tables[0], "-a")).after.length === 0],
    ["a slice marks the positions it takes", async () => same(await lab.marks(run, arr, "arr.slice(-2)"), [3, 4])],
    ["a function marks the elements it accepts", async () => same(await lab.marks(run, arr, "arr.filter(fn(x) => x > 1)"), [0, 2, 4])],
    ["a search marks every place the text is", async () => same(await lab.marks(run, str, 's.count("l")'), [4, 5])],
    ["an object marks the entry asked about", async () => same(await lab.marks(run, obj, 'obj.remove("age")'), ["age"])],
    ["a call that cannot be read marks nothing", async () => same(await lab.marks(run, arr, "arr.sort().slice(1)"), [])],
  ];
  for (const [name, check] of checks) {
    const ok = await check();
    if (!ok) failed++;
    console.log(`${ok ? "ok  " : "FAIL"} ${name}`);
  }
}

for (const c of cases) {
  const r = await run(c.code, c);
  const ok = c.check(r);
  if (!ok) failed++;
  console.log(`${ok ? "ok  " : "FAIL"} ${c.name}`, ok ? "" : JSON.stringify(r));
}

// the editor's help: errors as you type, completion and hover
const json = (s) => JSON.parse(s);
const errorsIn = (code) => json(globalThis.evieCheck(code)).filter((d) => d.severity === 1);
const help = [
  ["every example checks without errors", () => examples.every((ex) => errorsIn(ex.code).length === 0)],
  ["a snippet names io without importing it", () => errorsIn(["x := io.readln()", "io.println(x)"].join("\n")).length === 0],
  [
    "a misspelt member is an error with a fix",
    () => {
      const [d] = errorsIn(['package main imports("io")', "fn main() {", '    io.printn("hi")', "}"].join("\n"));
      return d?.range.start.line === 2 && d.data?.fixes[0]?.edit.newText === "print";
    },
  ],
  ["a syntax error is reported", () => errorsIn("x := 1 +").length === 1],
  ["an unused variable is a hint", () => json(globalThis.evieCheck(["fn f() {", "    unused := 1", "}"].join("\n"))).some((d) => d.severity === 4 && d.tags?.includes(1))],
  ["io. completes its members", () => json(globalThis.evieComplete(["x := 1", "io."].join("\n"), 1, 3)).some((c) => c.label === "println")],
  ["a name completes from what is in scope", () => json(globalThis.evieComplete(["total := 1", "to"].join("\n"), 1, 2)).some((c) => c.label === "total")],
  ["hover shows a stdlib function's docs", () => json(globalThis.evieHover('io.println("hi")', 0, 5))?.contents.includes("new line")],
];
for (const [name, test] of help) {
  const ok = test();
  if (!ok) failed++;
  console.log(`${ok ? "ok  " : "FAIL"} ${name}`);
}
process.exit(failed ? 1 : 0);
