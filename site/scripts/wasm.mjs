// Evie's evie.wasm under Node, loaded the way the browser worker loads it.
// Build the wasm first: npm run wasm
import { readFile } from "node:fs/promises";
import { execFileSync } from "node:child_process";
import { join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

const here = fileURLToPath(new URL(".", import.meta.url));
const goroot = execFileSync("go", ["env", "GOROOT"]).toString().trim();
await import(pathToFileURL(join(goroot, "lib", "wasm", "wasm_exec.js")).href);

let listener = null;
globalThis.postMessage = (msg) => listener?.(msg);

const go = new globalThis.Go();
const bytes = await readFile(join(here, "..", "public", "evie.wasm"));
const { instance } = await WebAssembly.instantiate(bytes, go.importObject);
const ready = new Promise((resolve) => (listener = (m) => m.type === "ready" && resolve(m)));
go.run(instance);
await ready;

// run runs code with all of its input given up front as stdin, or, with typed,
// the way the page runs it: each read the program asks for gets the next
// typed line, and the end of the input once there are none
export function run(code, { stdin = "", typed } = {}) {
  return new Promise((resolve) => {
    let out = "";
    let reads = 0;
    const lines = [...(typed ?? [])];
    listener = (m) => {
      if (m.type === "out") out += m.text;
      if (m.type === "read") {
        reads++;
        if (lines.length > 0) globalThis.evieInput(lines.shift());
        else globalThis.evieEOF();
      }
      if (m.type === "done") resolve({ ...m, out, reads });
    };
    if (typed) globalThis.evieRun(code);
    else globalThis.evieRun(code, stdin);
  });
}
