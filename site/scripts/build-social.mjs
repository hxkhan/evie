// Renders public/social.png, the 1280x640 card that link previews show for the
// site and, uploaded under the repository's Settings > Social preview, for the
// repository. It uses the site's fonts, colours and highlighter, and headless
// Chrome to draw it.
//
//	node scripts/build-social.mjs [chrome path]
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { mark } from "../src/layout.mjs";
import { tokenize } from "../src/evie-syntax.js";

const site = join(dirname(fileURLToPath(import.meta.url)), "..");
const chrome = process.argv[2] ?? "C:/Program Files/Google/Chrome/Application/chrome.exe";
const out = join(site, "public", "social.png");

const sample = `package main imports("io", "time")

fn fetch(name) {
    time.wait(100)
    return \`{name} is ready\`
}

fn main() {
    users := go fetch("users")
    orders := go fetch("orders")
    for line in await.all(users, orders) {
        io.println(line)
    }
}`;

const escapeHTML = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;");
const code = tokenize(sample)
  .map(([text, type]) => (type ? `<span class="t-${type}">${escapeHTML(text)}</span>` : escapeHTML(text)))
  .join("");

const font = (pkg, file) => pathToFileURL(join(site, "node_modules/@fontsource-variable", pkg, "files", file)).href;

const html = `<!doctype html>
<html><head><meta charset="utf-8"><style>
@font-face { font-family: "Serif"; src: url("${font("source-serif-4", "source-serif-4-latin-wght-normal.woff2")}"); font-weight: 200 900; }
@font-face { font-family: "Sans"; src: url("${font("dm-sans", "dm-sans-latin-wght-normal.woff2")}"); font-weight: 100 1000; }
@font-face { font-family: "Mono"; src: url("${font("jetbrains-mono", "jetbrains-mono-latin-wght-normal.woff2")}"); font-weight: 100 800; }
* { box-sizing: border-box; }
html, body { margin: 0; width: 1280px; height: 640px; overflow: hidden; }
body {
  display: flex; align-items: center; gap: 56px; padding: 0 80px;
  background: #faf9f5; color: #1f1e1b; font-family: "Sans";
}
.text { flex: 1; min-width: 0; }
.brand { display: flex; align-items: center; gap: 20px; font: 600 92px/1 "Serif"; letter-spacing: -0.03em; }
.mark { width: 84px; height: 84px; }
.mark circle { fill: #c96442; }
.mark path { fill: none; stroke: #fff; stroke-width: 2.6; stroke-linecap: round; }
.line { margin: 34px 0 0; font: 400 38px/1.25 "Serif"; letter-spacing: -0.01em; color: #3d3a34; }
.url { margin: 34px 0 0; font: 600 21px "Sans"; letter-spacing: 0.06em; text-transform: uppercase; color: #c96442; }
.card {
  flex: none; width: 560px; border: 1px solid #e3ded2; border-radius: 18px; background: #f3efe6;
  box-shadow: 0 1px 2px rgb(31 30 27 / 0.04), 0 12px 32px rgb(31 30 27 / 0.08); overflow: hidden;
}
.card header { padding: 14px 24px; border-bottom: 1px solid #e3ded2; font: 500 17px "Mono"; color: #6e6a60; }
pre { margin: 0; padding: 22px 24px; font: 400 19.5px/1.6 "Mono"; color: #2c2a25; tab-size: 4; }
.t-keyword { color: #a8452a; font-weight: 500; } .t-atom { color: #a8452a; } .t-string { color: #4f7a3a; }
.t-number { color: #8a4f9a; } .t-comment { color: #948e81; font-style: italic; } .t-function { color: #2c5d8a; }
.t-type { color: #8a5e14; } .t-builtin { color: #6b4fa1; } .t-property { color: #2c2a25; }
.t-operator { color: #7a6f60; } .t-punctuation { color: #8b8475; }
</style></head><body>
<div class="text">
  <div class="brand">${mark}<span>evie</span></div>
  <p class="line">A fast scripting language for Go programs, with fibers you can await</p>
  <p class="url">hxkhan.github.io/evie</p>
</div>
<div class="card"><header>tasks.ev</header><pre>${code}</pre></div>
</body></html>`;

const dir = mkdtempSync(join(tmpdir(), "evie-social-"));
try {
  const page = join(dir, "social.html");
  writeFileSync(page, html);
  execFileSync(chrome, [
    "--headless=new", "--disable-gpu", "--hide-scrollbars", "--force-device-scale-factor=1",
    "--allow-file-access-from-files", "--virtual-time-budget=3000", `--user-data-dir=${join(dir, "profile")}`,
    "--window-size=1280,640", `--screenshot=${out}`, pathToFileURL(page).href,
  ], { stdio: "ignore" });
  console.log(`wrote ${out}`);
} finally {
  rmSync(dir, { recursive: true, force: true });
}
