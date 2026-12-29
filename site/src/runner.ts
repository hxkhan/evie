// Runs Evie programs for the runnable examples: one worker for the page,
// one program at a time. A program that is still running when another starts
// is stopped first, by ending its worker and starting a fresh one.

import type { Step } from "./timeline";

// tasks are the steps of the run's tasks, when it started any
export type Done = { ms: number; result?: string; error?: string; tasks?: Step[]; tasksCut?: boolean };
export type Run = {
  out(text: string): void;
  done(msg: Done): void;
  // the program was stopped, or Evie could not load
  stopped(reason: "stopped" | "failed"): void;
};

const url = `${import.meta.env.BASE_URL}evie-worker.js`;

// what a run ends with when the interpreter itself gave out under it
export const crashed = "error: Evie ran out of room and stopped; this is usually calls or values nested too deeply";

let worker: Worker | null = null;
let ready: Promise<void> | null = null;
let current: Run | null = null;

function start() {
  const w = new Worker(url);
  worker = w;
  ready = new Promise((resolve, reject) => {
    w.onmessage = (event) => {
      const msg = event.data;
      switch (msg.type) {
        case "ready":
          resolve();
          break;
        case "out":
          current?.out(msg.text);
          break;
        case "read":
          // an example has no terminal to type into: its input is at an end
          w.postMessage({ type: "eof" });
          break;
        case "done": {
          const run = current;
          current = null;
          run?.done(msg);
          break;
        }
        case "failed":
          reject(new Error(msg.error));
          break;
      }
    };
    w.onerror = () => {
      reject(new Error("Evie stopped unexpectedly"));
      // a worker that fails while a program runs never reports it done
      if (worker !== w || !current) return;
      const run = current;
      current = null;
      w.terminate();
      worker = null;
      ready = null;
      run.done({ ms: 0, error: crashed });
    };
  });
  ready.catch(() => {
    const run = current;
    current = null;
    worker = null;
    ready = null;
    run?.stopped("failed");
  });
}

// warm loads Evie ahead of the first run
export function warm() {
  if (!worker) start();
}

// stop ends the program that is running, if any
export function stop() {
  if (!current) return;
  const run = current;
  current = null;
  worker?.terminate();
  worker = null;
  ready = null;
  run.stopped("stopped");
  start();
}

// run runs code and reports to handlers; it returns once the program started
export async function run(code: string, handlers: Run) {
  stop();
  warm();
  current = handlers;
  try {
    await ready;
  } catch {
    return; // stopped("failed") was already reported
  }
  // another run may have taken over while Evie loaded
  if (current === handlers) worker?.postMessage({ type: "run", code });
}

export const isRunning = (handlers: Run) => current === handlers;
