// The reference's live tables: a value the reader can change and calls to try
// on it, each answered by Evie as they type. The page arrives with every
// answer already in it, put there by the build, so this only has work to do
// once something is edited.
import collections from "./reference/collections.mjs";
import { answer, answerHTML, before, escapeHTML, highlight, marks, parts, pictureHTML } from "./reference/lab.mjs";
import operators from "./reference/operators.mjs";
import { crashed } from "./runner";
import stdlib from "./reference/stdlib.mjs";

type Result = { error?: string; result?: string; out: string };

// ---------------------------------------------------------------- worker

// A worker of its own answers the tables, one program at a time, so they
// never wait behind a program the reader is running elsewhere on the page.
const url = `${import.meta.env.BASE_URL}evie-worker.js`;
const patience = 3000; // a call that loops for ever is given up on

let worker: Worker | null = null;
let ready: Promise<void> | null = null;
let settle: ((r: Result) => void) | null = null;
let out = "";
let line: Promise<unknown> = Promise.resolve();

function start() {
  const w = new Worker(url);
  worker = w;
  ready = new Promise((resolve, reject) => {
    w.onmessage = (event) => {
      const msg = event.data;
      if (msg.type === "ready") resolve();
      else if (msg.type === "failed") reject(new Error(msg.error));
      else if (msg.type === "out") out += msg.text;
      else if (msg.type === "read") w.postMessage({ type: "eof" });
      else if (msg.type === "done") settle?.({ error: msg.error, result: msg.result, out });
    };
    w.onerror = () => {
      reject(new Error("Evie stopped unexpectedly"));
      if (worker !== w || !settle) return;
      w.terminate();
      worker = null;
      settle({ error: crashed, out });
    };
  });
  ready.catch(() => (worker = null));
}

function run(code: string): Promise<Result> {
  const turn = line.then(async () => {
    if (!worker) start();
    try {
      await ready;
    } catch {
      return { error: "error: Evie could not load in this browser", out: "" };
    }
    out = "";
    return new Promise<Result>((resolve) => {
      const timer = setTimeout(() => {
        worker?.terminate();
        worker = null;
        settle = null;
        resolve({ error: "error: this took too long and was stopped", out: "" });
      }, patience);
      settle = (r) => {
        clearTimeout(timer);
        settle = null;
        resolve(r);
      };
      worker!.postMessage({ type: "run", code });
    });
  });
  line = turn;
  return turn;
}

// ---------------------------------------------------------------- tables

type Var = { name: string; value: string; view?: string };
type Table = { id: string; vars: Var[] };
const tables: Table[] = [operators, collections, stdlib].flatMap((page) => page.tables);

// keeps a field's coloured text in step with what is typed in it
function field(el: HTMLElement, changed: (value: string) => void) {
  const input = el.querySelector("input")!;
  const code = el.querySelector("code")!;
  const pre = el.querySelector("pre")!;
  const follow = () => (pre.scrollLeft = input.scrollLeft);
  let timer = 0;
  input.addEventListener("input", () => {
    code.innerHTML = highlight(input.value);
    follow();
    clearTimeout(timer);
    timer = window.setTimeout(() => changed(input.value), 180);
  });
  for (const event of ["scroll", "keyup", "click", "select"]) input.addEventListener(event, follow);
  return {
    input,
    set(value: string) {
      input.value = value;
      code.innerHTML = highlight(value);
      follow();
    },
  };
}

for (const section of document.querySelectorAll<HTMLElement>(".lab")) {
  const table = tables.find((t) => t.id === section.dataset.table);
  if (!table) continue;
  const reset = section.querySelector<HTMLButtonElement>(".lab__reset")!;
  const pictures = [...section.querySelectorAll<HTMLElement>(".lab__picture")];
  let round = 0; // answers from earlier values are dropped

  const values = () => subjects.map((s) => s.input.value);
  const edited = () =>
    subjects.some((s, i) => s.input.value !== table.vars[i].value) || rows.some((row) => row.field.input.value !== row.el.dataset.call);

  async function askRow(row: (typeof rows)[number], start?: Awaited<ReturnType<typeof before>>) {
    const mine = ++row.asked;
    row.el.classList.add("is-pending");
    const a = await answer(run, table!, row.field.input.value, values(), start);
    if (mine !== row.asked) return;
    row.gives.innerHTML = answerHTML(a);
    row.el.classList.remove("is-pending");
  }

  async function askAll() {
    const mine = ++round;
    const now = values();
    const start = await before(run, table!, now);
    if (mine !== round) return;
    for (const picture of pictures) {
      const i = Number(picture.dataset.var);
      picture.innerHTML = start.error ? `<span class="lab__error">${escapeHTML(start.error)}</span>` : pictureHTML(table!.vars[i].view, await parts(run, table!, i, now));
    }
    for (const row of rows) {
      if (mine !== round) return;
      await askRow(row, start);
    }
  }

  // pointing at a call, or typing in it, lights up the parts of the value
  // it works on
  let lit = 0;
  async function light(row: (typeof rows)[number] | null) {
    const mine = ++lit;
    const which = row ? await marks(run, table!, row.field.input.value, values()) : [];
    if (mine !== lit) return;
    const wanted = new Set(which.map(String));
    for (const part of pictures[0]?.querySelectorAll<HTMLElement>("[data-at]") ?? []) part.classList.toggle("is-marked", wanted.has(part.dataset.at!));
  }

  const subjects = [...section.querySelectorAll<HTMLElement>(".lab__subject .lab__field")].map((el) =>
    field(el, () => {
      reset.hidden = !edited();
      askAll();
    }),
  );
  const rows = [...section.querySelectorAll<HTMLElement>(".lab__row")].map((el) => {
    const row = {
      el,
      asked: 0,
      gives: el.querySelector<HTMLElement>(".lab__gives")!,
      field: field(el.querySelector<HTMLElement>(".lab__field")!, () => {
        reset.hidden = !edited();
        askRow(row);
        if (el.matches(":hover, :focus-within")) light(row);
      }),
    };
    if (table.vars[0]?.view) {
      el.addEventListener("pointerenter", () => light(row));
      el.addEventListener("focusin", () => light(row));
      el.addEventListener("pointerleave", () => light(rows.find((r) => r.el.matches(":focus-within")) ?? null));
      el.addEventListener("focusout", () => light(null));
    }
    return row;
  });

  reset.addEventListener("click", () => {
    subjects.forEach((s, i) => s.set(table.vars[i].value));
    for (const row of rows) row.field.set(row.el.dataset.call ?? "");
    reset.hidden = true;
    askAll();
  });

  // an answer that differs every time, such as the time, is asked for anew:
  // the one on the page is from when the site was built
  const fresh = rows.filter((row) => row.el.dataset.fresh !== undefined);
  if (fresh.length > 0) {
    const again = () => fresh.forEach((row) => askRow(row));
    if ("requestIdleCallback" in window) requestIdleCallback(again);
    else setTimeout(again, 300);
  }
  // have Evie loaded by the time the reader has typed something
  section.addEventListener("focusin", () => worker || start(), { once: true });
  section.addEventListener("pointerenter", () => worker || start(), { once: true });
}
