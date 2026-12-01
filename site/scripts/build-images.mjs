// Renders the images that show Evie outside the site, with the site's fonts,
// colours and highlighter, and headless Chrome to draw them:
//
//   - public/social.png, the 1280x640 card that link previews show for the
//     site and, uploaded under the repository's Settings > Social preview, for
//     the repository;
//   - ../docs/images/example-light.png and example-dark.png, the README's
//     example, since GitHub cannot highlight Evie.
//
//	node scripts/build-images.mjs [chrome path]
import { execFileSync } from "node:child_process";
import { mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import { mark } from "../src/layout.mjs";
import { tokenize } from "../src/evie-syntax.js";

const site = join(dirname(fileURLToPath(import.meta.url)), "..");
const chrome = process.argv[2] ?? "C:/Program Files/Google/Chrome/Application/chrome.exe";

// the example both images show; the README links its image to the playground
// with this code, so keep the two in step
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
const fonts = `
@font-face { font-family: "Serif"; src: url("${font("source-serif-4", "source-serif-4-latin-wght-normal.woff2")}"); font-weight: 200 900; }
@font-face { font-family: "Sans"; src: url("${font("dm-sans", "dm-sans-latin-wght-normal.woff2")}"); font-weight: 100 1000; }
@font-face { font-family: "Mono"; src: url("${font("jetbrains-mono", "jetbrains-mono-latin-wght-normal.woff2")}"); font-weight: 100 800; }
* { box-sizing: border-box; }
html, body { margin: 0; overflow: hidden; }`;

// the site's code colours, light and dark
const themes = {
  light: {
    bg: "#f3efe6", line: "#e3ded2", muted: "#6e6a60", ink: "#2c2a25",
    keyword: "#a8452a", string: "#4f7a3a", number: "#8a4f9a", comment: "#948e81", function: "#2c5d8a",
    type: "#8a5e14", builtin: "#6b4fa1", operator: "#7a6f60", punctuation: "#8b8475",
  },
  dark: {
    bg: "#22211e", line: "#34322d", muted: "#a39d91", ink: "#e6e1d6",
    keyword: "#ec8f6b", string: "#a8c98a", number: "#d1a3df", comment: "#7f796e", function: "#8dbbe6",
    type: "#e4bf73", builtin: "#b9a3e6", operator: "#b3aa9a", punctuation: "#8f887a",
  },
};

const tokenCSS = (t) => `
.t-keyword { color: ${t.keyword}; font-weight: 500; } .t-atom { color: ${t.keyword}; } .t-string { color: ${t.string}; }
.t-number { color: ${t.number}; } .t-comment { color: ${t.comment}; font-style: italic; } .t-function { color: ${t.function}; }
.t-type { color: ${t.type}; } .t-builtin { color: ${t.builtin}; } .t-property { color: ${t.ink}; }
.t-operator { color: ${t.operator}; } .t-punctuation { color: ${t.punctuation}; }`;

// a code card of a fixed size, so that the screenshot is exactly the card
const lines = sample.split("\n").length;
const card = { width: 600, header: 46, padding: 20, lineHeight: 30 };
card.height = card.header + 1 + 2 * card.padding + lines * card.lineHeight + 2;

const cardCSS = (t, width) => `
.card { width: ${width}px; height: ${card.height}px; border: 1px solid ${t.line}; border-radius: 14px; background: ${t.bg}; overflow: hidden; }
.card header { height: ${card.header}px; display: flex; align-items: center; padding: 0 22px; border-bottom: 1px solid ${t.line}; font: 500 16px "Mono"; color: ${t.muted}; }
pre { margin: 0; padding: ${card.padding}px 22px; font: 400 18px/${card.lineHeight}px "Mono"; color: ${t.ink}; tab-size: 4; }`;

const cardHTML = `<div class="card"><header>tasks.ev</header><pre>${code}</pre></div>`;

function render(html, out, { width, height, scale = 1, transparent = false }) {
  const dir = mkdtempSync(join(tmpdir(), "evie-image-"));
  try {
    const page = join(dir, "page.html");
    writeFileSync(page, html);
    execFileSync(chrome, [
      "--headless=new", "--disable-gpu", "--hide-scrollbars", `--force-device-scale-factor=${scale}`,
      "--allow-file-access-from-files", "--virtual-time-budget=3000", `--user-data-dir=${join(dir, "profile")}`,
      ...(transparent ? ["--default-background-color=00000000"] : []),
      `--window-size=${width},${height}`, `--screenshot=${out}`, pathToFileURL(page).href,
    ], { stdio: "ignore" });
    console.log(`wrote ${out}`);
  } finally {
    rmSync(dir, { recursive: true, force: true });
  }
}

// the README's example, at twice the size it is shown at so it stays sharp
for (const [name, t] of Object.entries(themes)) {
  render(
    `<!doctype html><html><head><meta charset="utf-8"><style>${fonts}
html, body { background: transparent; }${cardCSS(t, card.width)}${tokenCSS(t)}
</style></head><body>${cardHTML}</body></html>`,
    join(site, "..", "docs", "images", `example-${name}.png`),
    { width: card.width, height: card.height, scale: 2, transparent: true },
  );
}

// the social card
const light = themes.light;
render(
  `<!doctype html><html><head><meta charset="utf-8"><style>${fonts}
html, body { width: 1280px; height: 640px; }
body { display: flex; align-items: center; gap: 56px; padding: 0 80px; background: #faf9f5; color: #1f1e1b; font-family: "Sans"; }
.text { flex: 1; min-width: 0; }
.brand { display: flex; align-items: center; gap: 20px; font: 600 92px/1 "Serif"; letter-spacing: -0.03em; }
.mark { width: 84px; height: 84px; }
.mark circle { fill: #c96442; }
.mark path { fill: none; stroke: #fff; stroke-width: 2.6; stroke-linecap: round; }
.line { margin: 34px 0 0; font: 400 38px/1.25 "Serif"; letter-spacing: -0.01em; color: #3d3a34; }
.url { margin: 34px 0 0; font: 600 21px "Sans"; letter-spacing: 0.06em; text-transform: uppercase; color: #c96442; }
${cardCSS(light, 560)}
.card { flex: none; height: auto; box-shadow: 0 1px 2px rgb(31 30 27 / 0.04), 0 12px 32px rgb(31 30 27 / 0.08); }
pre { font-size: 19.5px; line-height: 1.6; padding: 22px 24px; }
${tokenCSS(light)}
</style></head><body>
<div class="text">
  <div class="brand">${mark}<span>evie</span></div>
  <p class="line">A fast scripting language for Go programs, with fibers you can await</p>
  <p class="url">hxkhan.github.io/evie</p>
</div>
${cardHTML}
</body></html>`,
  join(site, "public", "social.png"),
  { width: 1280, height: 640 },
);
