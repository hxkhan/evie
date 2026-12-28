// A runnable example: an editor with Run and Reset, and the output under or
// beside it. The markup comes from build-content.mjs:
//
//	<div class="live" data-name="hello.ev" data-autorun>
//	  <script type="text/plain" class="live__source">…code…</script>
//	</div>
//
// The source may be a <pre> of highlighted code instead, which shows until the
// editor takes its place. Without data-autorun the output stays away, and
// Evie unloaded, until the reader runs or touches the example.
import { defaultKeymap, history as editHistory, historyKeymap, indentWithTab } from "@codemirror/commands";
import { bracketMatching, indentUnit } from "@codemirror/language";
import { EditorState, Prec } from "@codemirror/state";
import { drawSelection, EditorView, keymap, lineNumbers } from "@codemirror/view";
import { assist } from "./assist";
import { evieLanguage } from "./editor";
import { type Done, type Run, run, stop, warm } from "./runner";
import { timeline } from "./timeline";

const maxOutput = 100_000;

function formatMs(ms: number) {
  return ms < 1 ? `${(ms * 1000).toFixed(0)} µs` : ms < 1000 ? `${ms.toFixed(ms < 10 ? 2 : 1)} ms` : `${(ms / 1000).toFixed(2)} s`;
}

const el = <K extends keyof HTMLElementTagNameMap>(tag: K, className: string, text = "") => {
  const e = document.createElement(tag);
  e.className = className;
  if (text) e.textContent = text;
  return e;
};

export type Live = {
  // the code in the editor
  code(): string;
  // replaces the code; original also makes it what Reset goes back to
  setCode(code: string, original?: boolean): void;
  setName(name: string): void;
  run(): void;
  // called after each run that finished
  onDone?: (msg: Done) => void;
};

export function mountLive(root: HTMLElement): Live {
  let original = (root.querySelector(".live__source")?.textContent ?? "").replace(/^\n/, "").trimEnd();
  // what the example printed when the site was built, shown until it is run
  const built = root.querySelector(".live__out")
    ? {
        out: root.querySelector(".live__out")!.textContent ?? "",
        result: root.querySelector(".live__result")?.textContent ?? undefined,
        error: root.querySelector(".live__error")?.textContent ?? undefined,
      }
    : null;
  root.replaceChildren();

  const name = el("span", "live__name", root.dataset.name ?? "example.ev");
  const resetButton = el("button", "live__reset", "Reset");
  resetButton.type = "button";
  resetButton.hidden = true;
  const runButton = el("button", "live__run", "Run");
  runButton.type = "button";
  const bar = el("div", "live__bar");
  const buttons = el("span", "live__buttons");
  buttons.append(resetButton, runButton);
  bar.append(name, buttons);

  const editorHost = el("div", "live__editor editor");
  const outputTitle = el("div", "live__output-title", "Output");
  const output = el("div", "live__output output");
  output.setAttribute("aria-live", "polite");
  const autorun = root.dataset.autorun !== undefined;
  const outputPane = el("div", "live__output-pane");
  outputPane.append(outputTitle, output);
  outputPane.hidden = !autorun && !built;
  if (built) {
    if (built.out) output.append(el("span", "out", built.out));
    if (built.result !== undefined) output.append(el("span", "result", built.result));
    if (built.error) output.append(el("span", "error", built.error));
  }
  const codePane = el("div", "live__code-pane");
  codePane.append(bar, editorHost);
  root.append(codePane, outputPane);

  const live: Live = {
    code: () => view.state.doc.toString(),
    setCode(code, makeOriginal = false) {
      if (makeOriginal) original = code;
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: code } });
    },
    setName: (text) => (name.textContent = text),
    run: start,
  };

  const view = new EditorView({
    parent: editorHost,
    state: EditorState.create({
      doc: original,
      extensions: [
        lineNumbers(),
        drawSelection(),
        editHistory(),
        bracketMatching(),
        indentUnit.of("    "),
        evieLanguage,
        assist(`${import.meta.env.BASE_URL}evie-worker.js`),
        Prec.highest(keymap.of([{ key: "Mod-Enter", run: () => (start(), true) }])),
        keymap.of([...defaultKeymap, ...historyKeymap, indentWithTab]),
        EditorView.updateListener.of((u) => {
          if (u.docChanged) resetButton.hidden = u.state.doc.toString() === original;
        }),
        EditorView.contentAttributes.of({ "aria-label": "Evie code, editable" }),
      ],
    }),
  });

  let written = 0;
  let outNode: HTMLSpanElement | null = null;
  const line = (className: string, text: string) => output.append(el("span", className, text));

  function start() {
    if (running) stop(); // reports to the old run before this one clears the output
    outputPane.hidden = false;
    outputPane.querySelector(".timeline")?.remove();
    output.replaceChildren();
    outNode = null;
    written = 0;
    runButton.textContent = "Stop";
    runButton.classList.add("is-running");
    outputTitle.textContent = "Output · running…";
    const handlers: Run = {
      out(text) {
        if (written >= maxOutput) return;
        if (!outNode) output.append((outNode = el("span", "out")));
        const room = maxOutput - written;
        outNode.append(text.length > room ? text.slice(0, room) + "\n… output cut off here" : text);
        written += text.length;
        output.scrollTop = output.scrollHeight;
      },
      done(msg) {
        if (msg.result !== undefined) line("result", msg.result);
        if (msg.error) line("error", msg.error.trimEnd());
        if (!msg.error && msg.result === undefined && written === 0) line("meta", "The program printed nothing.");
        const drawn = msg.tasks ? timeline(msg.tasks, msg.tasksCut === true) : null;
        if (drawn) outputPane.append(drawn);
        finish(`Output · ${formatMs(msg.ms)}`);
        live.onDone?.(msg);
      },
      stopped(reason) {
        line("meta", reason === "failed" ? "Evie could not load in this browser." : "Stopped.");
        finish("Output");
      },
    };
    running = handlers;
    run(view.state.doc.toString(), handlers);
  }
  let running: Run | null = null;
  function finish(title: string) {
    running = null;
    runButton.textContent = "Run";
    runButton.classList.remove("is-running");
    outputTitle.textContent = title;
  }

  runButton.addEventListener("click", () => (running ? stop() : start()));
  resetButton.addEventListener("click", () => {
    live.setCode(original);
    start();
  });

  if (autorun) start();
  else {
    root.addEventListener("pointerenter", warm, { once: true });
    root.addEventListener("focusin", warm, { once: true });
  }
  return live;
}
