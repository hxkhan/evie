// A step of the tour: the runnable example, the tasks the reader ticks off,
// a solution to load, and the rail's ticks for the steps already run.
import "./common";
import { mountLive } from "./live";

type Progress = { ran: string[]; tasks: Record<string, boolean[]> };
const storageKey = "evie-tour";

function load(): Progress {
  try {
    const saved = JSON.parse(localStorage.getItem(storageKey) ?? "null");
    if (saved && Array.isArray(saved.ran)) return { ran: saved.ran, tasks: saved.tasks ?? {} };
  } catch {
    // nothing saved, or storage unavailable
  }
  return { ran: [], tasks: {} };
}

function save(p: Progress) {
  try {
    localStorage.setItem(storageKey, JSON.stringify(p));
  } catch {
    // the progress then lasts for this page only
  }
}

const progress = load();
const step = document.querySelector<HTMLElement>(".tour")?.dataset.step ?? "";

function markRail() {
  for (const a of document.querySelectorAll<HTMLAnchorElement>(".tour-rail a[data-step]")) {
    a.classList.toggle("is-done", progress.ran.includes(a.dataset.step!));
  }
}
markRail();

const host = document.querySelector<HTMLElement>(".live");
if (host) {
  const live = mountLive(host);
  // a step counts as done once its program has been run after an edit, or
  // run at all when the step has no tasks
  let edited = false;
  const original = live.code();
  live.onDone = () => {
    edited ||= live.code() !== original;
    if (!progress.ran.includes(step) && (edited || !document.querySelector(".turn"))) {
      progress.ran.push(step);
      save(progress);
      markRail();
    }
  };

  const solution = document.getElementById("solution")?.textContent?.replace(/^\n/, "").trimEnd();
  const button = document.querySelector<HTMLButtonElement>(".turn__solution");
  if (button && solution) {
    button.addEventListener("click", () => {
      live.setCode(solution);
      live.run();
    });
  }
}

// the step that has nothing to run is done by reading it
if (!host && step && !progress.ran.includes(step)) {
  progress.ran.push(step);
  save(progress);
  markRail();
}

const boxes = [...document.querySelectorAll<HTMLInputElement>(".turn input[type=checkbox]")];
const ticked = progress.tasks[step] ?? [];
boxes.forEach((box, i) => {
  box.checked = ticked[i] === true;
  box.addEventListener("change", () => {
    progress.tasks[step] = boxes.map((b) => b.checked);
    save(progress);
  });
});
