// The reference's live tables: a value the reader can change and calls to try
// on it, each answered by Evie as they type. The page arrives with every
// answer already in it, put there by the build, so this only has work to do
// once something is edited.
import { answer, answerHTML, before, escapeHTML, highlight, kinds, parts, pictureHTML } from "./reference/collections.mjs";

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
    w.onerror = () => reject(new Error("Evie stopped unexpectedly"));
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
  const kind = kinds.find((k) => k.id === section.dataset.kind);
  if (!kind) continue;
  const picture = section.querySelector<HTMLElement>(".lab__picture")!;
  const reset = section.querySelector<HTMLButtonElement>(".lab__reset")!;
  let round = 0; // answers from an earlier value are dropped

  const edited = () =>
    subject.input.value !== kind.value || rows.some((row) => row.field.input.value !== row.el.dataset.call);

  async function askRow(row: (typeof rows)[number], start?: Awaited<ReturnType<typeof before>>) {
    const mine = ++row.asked;
    const value = subject.input.value;
    row.el.classList.add("is-pending");
    const a = await answer(run, kind!, row.field.input.value, value, start);
    if (mine !== row.asked) return;
    row.gives.innerHTML = answerHTML(kind!, a);
    row.el.classList.remove("is-pending");
  }

  async function askAll() {
    const mine = ++round;
    const value = subject.input.value;
    const start = await before(run, kind!, value);
    if (mine !== round) return;
    picture.innerHTML = start.error ? `<span class="lab__error">${escapeHTML(start.error)}</span>` : pictureHTML(kind!, await parts(run, kind!, value));
    for (const row of rows) {
      if (mine !== round) return;
      await askRow(row, start);
    }
  }

  const subject = field(section.querySelector<HTMLElement>(".lab__subject .lab__field")!, () => {
    reset.hidden = !edited();
    askAll();
  });
  const rows = [...section.querySelectorAll<HTMLElement>(".lab__row")].map((el) => {
    const row = {
      el,
      asked: 0,
      gives: el.querySelector<HTMLElement>(".lab__gives")!,
      field: field(el.querySelector<HTMLElement>(".lab__field")!, () => {
        reset.hidden = !edited();
        askRow(row);
      }),
    };
    return row;
  });

  reset.addEventListener("click", () => {
    subject.set(kind.value);
    for (const row of rows) row.field.set(row.el.dataset.call ?? "");
    reset.hidden = true;
    askAll();
  });
  // have Evie loaded by the time the reader has typed something
  section.addEventListener("focusin", () => worker || start(), { once: true });
}
