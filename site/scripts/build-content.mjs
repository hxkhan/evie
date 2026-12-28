// Generates the site's pages from the repository: the guide from
// docs/syntax.md and docs/getting-started.md, the playground's examples
// from src/samples, and the home and playground pages from src/pages, each
// with the shared header and footer, and the tour from src/tour. Run it
// before vite; it writes index.html, play/, docs/, tour/ and src/generated/,
// which are not committed.
//
//	node scripts/build-content.mjs        (SITE_BASE=/evie/ for a project page)
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { Marked } from "marked";
import { tokenize } from "../src/evie-syntax.js";
import { footer, head, header, mark, repoURL } from "../src/layout.mjs";

const site = fileURLToPath(new URL("..", import.meta.url));
const repo = join(site, "..");
const base = process.env.SITE_BASE ?? "/";

const read = (p) => readFileSync(join(repo, p), "utf8").replaceAll("\r\n", "\n");
const write = (p, s) => {
  mkdirSync(dirname(join(site, p)), { recursive: true });
  writeFileSync(join(site, p), s);
};

// ---------------------------------------------------------------- helpers

const escapeHTML = (s) => s.replaceAll("&", "&amp;").replaceAll("<", "&lt;").replaceAll(">", "&gt;").replaceAll('"', "&quot;");

export function highlight(code, lang = "evie") {
  return tokenize(code, lang)
    .map(([text, type]) => (type ? `<span class="t-${type}">${escapeHTML(text)}</span>` : escapeHTML(text)))
    .join("");
}

const slugify = (s) =>
  s
    .replace(/<[^>]+>/g, "")
    .replace(/`/g, "")
    .replace(/^\d+\.\s*/, "")
    .toLowerCase()
    .replace(/&amp;|&/g, "")
    .replace(/[^a-z0-9]+/g, "-")
    .replace(/^-|-$/g, "");

// Evie code can open in the playground, which runs a program with a package
// main header as it is and anything else as a session; Go host code cannot
const isGoCode = (code) => /^\s*import\s*\(|\bfunc\s|\bvm\.[A-Z]|\bevie\.[A-Z]/m.test(code);

const playLink = (code) => `${base}play/#code=${Buffer.from(code, "utf8").toString("base64url")}`;

// links in the markdown point at files in the repository; on the site they go to GitHub
function resolveLink(href, from) {
  if (/^(https?:|mailto:|#)/.test(href)) return href;
  // a page of the site itself, in a page written for the site
  if (href.startsWith("/")) return `${base}${href.slice(1)}`;
  const path = new URL(href, `https://x/${from}`).pathname.slice(1);
  return `${repoURL}/blob/main/${path}`;
}

// A block of the reference that is a program by itself can be run where it
// stands: one that runs without an error and prints something, or one fenced
// as `evie error`, which shows an error on purpose and has to raise one. That
// is found by running each block through evie.wasm, so a block is never
// offered to run unless it does, and what it printed goes on the page as its
// output until the reader runs it again. The rest are fragments, which stay
// as they are.
const fences = (text) => [...text.matchAll(/^```([\w ]*)\n([\s\S]*?)^```$/gm)].map((m) => ({ info: m[1].split(" "), code: m[2].trimEnd() }));
const runnable = new Map(); // code -> { out, error }
let run;
try {
  ({ run } = await import("./wasm.mjs"));
} catch (err) {
  throw new Error(`cannot load public/evie.wasm to find the runnable examples; run "npm run wasm" first (${err.message})`);
}
async function findRunnable(file, text) {
  for (const { info, code } of fences(text)) {
    const [lang, wanted] = info;
    if ((lang && lang !== "go" && lang !== "evie") || isGoCode(code) || runnable.has(code)) continue;
    const r = await run(code);
    if (wanted === "error" && !r.error) throw new Error(`${file}: an example fenced as an error runs without one:\n${code}`);
    if (wanted === "error" || (!r.error && r.out.length > 0)) runnable.set(code, { out: r.out, error: r.error ?? "", result: r.result });
    else if (wanted === "run") throw new Error(`${file}: an example fenced to run ${r.error ? `fails: ${r.error}` : "prints nothing"}:\n${code}`);
  }
}

function markdown(from) {
  const md = new Marked();
  md.use({
    renderer: {
      code({ text, lang: info }) {
        const lang = (info ?? "").split(" ")[0];
        const evie = !lang || lang === "go" || lang === "evie";
        const goHost = evie && isGoCode(text);
        const body = evie ? highlight(text, goHost ? "go" : "evie") : escapeHTML(text);
        // the highlighted code is what shows until the editor takes its place
        const ran = evie && !goHost ? runnable.get(text.trimEnd()) : undefined;
        if (ran) {
          const result = ran.result !== undefined ? `<pre class="live__result" hidden>${escapeHTML(ran.result)}</pre>` : "";
          const error = ran.error ? `<pre class="live__error" hidden>${escapeHTML(ran.error.trimEnd())}</pre>` : "";
          return `<div class="live live--doc" data-name="example.ev"><pre class="code live__source"><code>${body}</code></pre><pre class="live__out" hidden>${escapeHTML(ran.out)}</pre>${result}${error}</div>\n`;
        }
        const run = evie && !goHost ? `<a class="code-run" href="${playLink(text)}">Open in playground</a>` : "";
        return `<div class="code-block"><pre class="code"><code>${body}</code></pre>${run}<button class="code-copy" type="button" aria-label="Copy code">Copy</button></div>\n`;
      },
      heading({ tokens, depth, text }) {
        const html = this.parser.parseInline(tokens);
        const id = slugify(text);
        if (depth === 1) return "";
        return `<h${depth} id="${id}"><a class="anchor" href="#${id}" aria-hidden="true">#</a>${html}</h${depth}>\n`;
      },
      link({ href, title, tokens }) {
        const t = title ? ` title="${escapeHTML(title)}"` : "";
        const target = resolveLink(href, from);
        const ext = target.startsWith("http") && !target.startsWith(base) ? ' rel="noopener"' : "";
        return `<a href="${target}"${t}${ext}>${this.parser.parseInline(tokens)}</a>`;
      },
    },
  });
  // tables scroll on their own on narrow screens
  return {
    parse: (text) => md.parse(text).replaceAll("<table>", '<div class="table-wrap"><table>').replaceAll("</table>", "</table></div>"),
  };
}

const pageHTML = ({ title, description, active, entry, body }) =>
  `${head({ title, description, base, entry: `/src/${entry}` })}
<body class="page page--${active || "home"}">
${header({ base, active })}
${body}
${active === "play" ? "" : footer({ base })}
</body>
</html>
`;

// ---------------------------------------------------------------- the guide

const guide = read("docs/syntax.md");
const parts = guide.split(/^## /m);
const intro = parts[0].replace(/^# .*\n/, "").replace(/\n---\s*$/, "").trim();
const sections = parts.slice(1).map((chunk, i) => {
  const nl = chunk.indexOf("\n");
  const rawTitle = chunk.slice(0, nl).trim();
  const title = rawTitle.replace(/^\d+\.\s*/, "");
  const md = chunk.slice(nl + 1).replace(/\n---\s*$/, "").trim();
  const subs = [...md.matchAll(/^### (.+)$/gm)].map((m) => ({ title: m[1], id: slugify(m[1]) }));
  return { number: i + 1, rawTitle, title, slug: slugify(rawTitle), md, subs };
});

// Getting started comes from docs/getting-started.md, its sections one level down
const setup = read("docs/getting-started.md").replace(/^# .*\n/, "").replace(/^## /gm, "### ").trim();

const inline = (s) => new Marked().parseInline(s);

function docsNav(current) {
  const item = (href, label, key, subs) => {
    const here = key === current;
    const children =
      here && subs?.length
        ? `<ul>${subs.map((s) => `<li><a href="#${s.id}">${inline(s.title)}</a></li>`).join("")}</ul>`
        : "";
    return `<li${here ? ' class="is-current"' : ""}><a href="${base}${href}"${here ? ' aria-current="page"' : ""}>${label}</a>${children}</li>`;
  };
  return `<nav class="docs-nav__list" aria-label="Reference">
  <p class="docs-nav__heading">Start</p>
  <ul>${item("docs/", "Overview &amp; setup", "overview")}</ul>
  <p class="docs-nav__heading">Reference</p>
  <ol>${sections.map((s) => item(`docs/${s.slug}/`, inline(s.title), s.slug, s.subs)).join("")}</ol>
</nav>`;
}

function docsPage({ key, title, eyebrow, html, subs, prev, next, source }) {
  const toc = subs?.length
    ? `<aside class="toc" aria-label="On this page"><p class="toc__heading">On this page</p><ul>${subs
        .map((s) => `<li><a href="#${s.id}">${inline(s.title)}</a></li>`)
        .join("")}</ul></aside>`
    : `<aside class="toc" aria-hidden="true"></aside>`;
  const pager = `<nav class="pager" aria-label="Pages">
  ${prev ? `<a class="pager__prev" href="${base}${prev.href}"><span>Previous</span>${prev.label}</a>` : "<span></span>"}
  ${next ? `<a class="pager__next" href="${base}${next.href}"><span>Next</span>${next.label}</a>` : "<span></span>"}
</nav>`;
  const body = `<div class="docs">
  <aside class="docs-nav">
    <details class="docs-nav__mobile"><summary>Contents</summary>${docsNav(key)}</details>
    <div class="docs-nav__desktop">${docsNav(key)}</div>
  </aside>
  <article class="prose">
    <p class="eyebrow">${eyebrow}</p>
    <h1>${title}</h1>
    ${html}
    <p class="edit"><a href="${repoURL}/blob/main/${source}" rel="noopener">Edit this page on GitHub</a></p>
    ${pager}
  </article>
  ${toc}
</div>`;
  return pageHTML({
    title: `${title.replace(/<[^>]+>/g, "")} · Evie`,
    description: "The Evie language reference",
    active: "docs",
    entry: "docs.ts",
    body,
  });
}

// A page of the reference that is written for the site takes the place of
// its section of docs/syntax.md. These are tables of calls the reader can
// edit (src/reference/lab.mjs), each with the result it really gives.
const lab = await import("../src/reference/lab.mjs");
const field = (code, label) =>
  `<span class="lab__field"><pre aria-hidden="true"><code>${lab.highlight(code)}</code></pre><input value="${escapeHTML(code)}" aria-label="${label}" spellcheck="false" autocapitalize="off" autocomplete="off"></span>`;

async function labPage(file) {
  const page = (await import(`../src/reference/${file}.mjs`)).default;
  const text = markdown(`site/src/reference/${file}.mjs`);
  let html = text.parse(page.intro);
  for (const table of page.tables) {
    html += `<h3 id="${table.id}"><a class="anchor" href="#${table.id}" aria-hidden="true">#</a>${inline(table.title)}</h3>\n${table.intro ? text.parse(table.intro) : ""}`;
    if (table.groups.length === 0) continue;
    const start = await lab.before(run, table);
    if (start.error) throw new Error(`${file}: the values of ${table.id} fail: ${start.error}`);
    if (table.setup) html += `<div class="code-block"><pre class="code"><code>${lab.highlight(table.setup)}</code></pre></div>\n`;
    // the values stay in view while the reader works down the calls
    html += `<section class="lab" data-table="${table.id}">\n${table.vars.length ? `<div class="lab__head">\n` : ""}`;
    for (const [i, v] of table.vars.entries()) {
      html += `  <div class="lab__subject"><label><code>${v.mutable ? "var " : ""}${v.name} :=</code>${field(v.value, `The value of ${v.name}`)}</label></div>\n`;
      if (v.view) html += `  <div class="lab__picture" data-var="${i}" aria-live="polite">${lab.pictureHTML(v.view, await lab.parts(run, table, i))}</div>\n`;
    }
    if (table.vars.length) html += `</div>\n`;
    for (const group of table.groups) {
      if (group.title) html += `  <h4>${inline(group.title)}</h4>\n`;
      if (group.note) html += `  <p class="lab__note">${inline(group.note)}</p>\n`;
      for (const [call, what, options] of group.rows) {
        const a = await lab.answer(run, table, call, undefined, start);
        if (Boolean(a.error) !== Boolean(options?.fails)) throw new Error(`${file}: ${call} ${a.error ? `fails: ${a.error}` : "was meant to fail"}`);
        html += `  <div class="lab__row" data-call="${escapeHTML(call)}"${options?.fresh ? " data-fresh" : ""}>${field(call, "A call to try")}<span class="lab__gives" aria-live="polite">${lab.answerHTML(a)}</span>${what ? `<p class="lab__what">${inline(what)}</p>` : ""}</div>\n`;
      }
    }
    html += `  <button class="lab__reset" type="button" hidden>Reset</button>\n</section>\n`;
  }
  return { html, source: `site/src/reference/${file}.mjs`, subs: page.tables.map((t) => ({ title: t.title, id: t.id })) };
}
const written = {
  operators: await labPage("operators"),
  "built-in-collection-methods": await labPage("collections"),
  "standard-library": await labPage("stdlib"),
};
for (const s of sections) {
  if (!written[s.slug]) continue;
  s.subs = written[s.slug].subs;
}
if (Object.keys(written).some((slug) => !sections.some((s) => s.slug === slug))) throw new Error("a written page has no section of docs/syntax.md to take the place of");

// A section can also be written for the site as prose: src/reference/<slug>.md
// then takes the place of the section of docs/syntax.md, with every example
// in it made to stand alone so that it runs.
for (const s of sections) {
  const file = `site/src/reference/${s.slug}.md`;
  if (written[s.slug] || !existsSync(join(repo, file))) continue;
  const text = read(file).trim();
  await findRunnable(file, text);
  written[s.slug] = { html: markdown(file).parse(text), source: file };
  s.subs = [...text.matchAll(/^### (.+)$/gm)].map((m) => ({ title: m[1], id: slugify(m[1]) }));
}
for (const file of ["docs/syntax.md", "docs/getting-started.md"]) await findRunnable(file, read(file));

const md = markdown("docs/syntax.md");
const overviewHTML =
  md.parse(intro) +
  `<h2 id="getting-started"><a class="anchor" href="#getting-started" aria-hidden="true">#</a>Getting started</h2>\n` +
  markdown("docs/getting-started.md").parse(setup);
const overviewSubs = [{ title: "Getting started", id: "getting-started" }, ...[...setup.matchAll(/^### (.+)$/gm)].map((m) => ({ title: m[1], id: slugify(m[1]) }))];

rmSync(join(site, "docs"), { recursive: true, force: true });
write(
  "docs/index.html",
  docsPage({
    key: "overview",
    title: "The Evie reference",
    eyebrow: "Overview",
    html: overviewHTML,
    subs: overviewSubs,
    next: { href: `docs/${sections[0].slug}/`, label: inline(sections[0].title) },
    source: "docs/syntax.md",
  }),
);
sections.forEach((s, i) => {
  const prev = i === 0 ? { href: "docs/", label: "Overview &amp; setup" } : { href: `docs/${sections[i - 1].slug}/`, label: inline(sections[i - 1].title) };
  const next = i + 1 < sections.length ? { href: `docs/${sections[i + 1].slug}/`, label: inline(sections[i + 1].title) } : null;
  write(
    `docs/${s.slug}/index.html`,
    docsPage({
      key: s.slug,
      title: inline(s.title),
      eyebrow: `Reference · ${s.number} of ${sections.length}`,
      html: written[s.slug]?.html ?? md.parse(s.md),
      subs: s.subs,
      prev,
      next,
      source: written[s.slug]?.source ?? "docs/syntax.md",
    }),
  );
});

// ---------------------------------------------------------------- the tour

// A step is src/tour/NN-slug.md: a header of `key: value` lines between ---
// lines (title, section, expect, and a `ref: label | page#heading` for each
// link into the reference), the lesson, the program in a fenced block, the
// tasks as a list under "## Your turn", and a block fenced `evie solution`.
// A step whose program is Go shows it without running it.
const referenceTargets = new Set(["", ...sections.flatMap((s) => [s.slug, ...s.subs.map((sub) => `${s.slug}#${sub.id}`)])]);

const steps = readdirSync(join(site, "src/tour"))
  .filter((f) => f.endsWith(".md"))
  .sort()
  .map((file, i) => {
    const text = readFileSync(join(site, "src/tour", file), "utf8").replaceAll("\r\n", "\n");
    const m = /^---\n([\s\S]*?)\n---\n([\s\S]*)$/.exec(text);
    if (!m) throw new Error(`${file}: no header between --- lines`);
    const meta = { refs: [] };
    for (const line of m[1].split("\n")) {
      const at = line.indexOf(":");
      const key = line.slice(0, at).trim();
      const value = line.slice(at + 1).trim();
      if (key === "ref") {
        const [label, target] = value.split("|").map((part) => part.trim());
        if (!referenceTargets.has(target)) throw new Error(`${file}: the reference has no ${target}`);
        meta.refs.push({ label, href: `docs/${target.replace("#", "/#")}${target.includes("#") ? "" : "/"}` });
      } else meta[key] = value;
    }
    const blocks = [...m[2].matchAll(/^```(\w+)( solution)?\n([\s\S]*?)^```$/gm)];
    const program = blocks.find((b) => !b[2]);
    if (!meta.title || !program) throw new Error(`${file}: a step needs a title and a program`);
    const [lesson, turn = ""] = m[2].slice(0, program.index).split(/^## Your turn$/m);
    const tasks = [...m[2].slice(program.index + program[0].length).matchAll(/^- (.+)$/gm)].map((t) => t[1]);
    const slug = file.replace(/^\d+-/, "").replace(/\.md$/, "");
    return {
      number: i + 1,
      slug,
      href: i === 0 ? "tour/" : `tour/${slug}/`,
      title: meta.title,
      section: meta.section ?? "",
      expectError: meta.expect === "error",
      refs: meta.refs,
      lesson: (lesson + turn).trim(),
      lang: program[1],
      code: program[3].trimEnd(),
      tasks,
      solution: blocks.find((b) => b[2])?.[3].trimEnd() ?? "",
    };
  });

// what the tests check of the reference: which blocks can be run in place
write("src/generated/reference.json", JSON.stringify([...runnable].map(([code, ran]) => ({ code, fails: ran.error !== "" })), null, 2));

// the programs the tests run: every step's and every solution's
write(
  "src/generated/tour.json",
  JSON.stringify(steps.filter((s) => s.lang !== "go").map(({ slug, code, solution, expectError }) => ({ slug, code, solution, expectError })), null, 2),
);

// text inside a <script type="text/plain">, which ends only at a closing tag
const plainScript = (code) => code.replaceAll("</", "<\\/");

function tourPage(step) {
  const prose = markdown("site/src/tour/step.md");
  const rail = `<aside class="tour-rail">
    <p class="tour-rail__heading">The tour · ${step.number} of ${steps.length}</p>
    <div class="tour-rail__bar" role="presentation"><span style="width:${(step.number / steps.length) * 100}%"></span></div>
    <ol>${steps
      .map((s) => `<li><a href="${base}${s.href}" data-step="${s.slug}"${s === step ? ' aria-current="step"' : ""}>${inline(s.title)}</a></li>`)
      .join("")}</ol>
  </aside>`;
  const turn = step.tasks.length
    ? `<section class="turn" aria-labelledby="turn-title">
      <h2 id="turn-title">Your turn</h2>
      <ul>${step.tasks.map((t) => `<li><label><input type="checkbox"><span>${inline(t)}</span></label></li>`).join("")}</ul>
      ${step.solution ? `<button class="turn__solution" type="button">Show a solution</button>` : ""}
    </section>`
    : "";
  const refs = step.refs.length
    ? `<div class="tour-refs"><p>In the reference</p><ul>${step.refs.map((r) => `<li><a href="${base}${r.href}">${inline(r.label)}</a></li>`).join("")}</ul></div>`
    : "";
  const example =
    step.lang === "go"
      ? `<figure class="code-card"><figcaption><span>main.go</span></figcaption><pre class="code"><code>${highlight(step.code, "go")}</code></pre></figure>`
      : `<div class="live" data-name="${step.slug}.ev" data-autorun><script type="text/plain" class="live__source">\n${plainScript(step.code)}\n</script></div>
      ${step.solution ? `<script type="text/plain" id="solution">\n${plainScript(step.solution)}\n</script>` : ""}`;
  const prev = steps[step.number - 2];
  const next = steps[step.number];
  const pager = `<nav class="pager" aria-label="Steps">
    ${prev ? `<a class="pager__prev" href="${base}${prev.href}"><span>Step ${prev.number}</span>${inline(prev.title)}</a>` : "<span></span>"}
    ${
      next
        ? `<a class="pager__next" href="${base}${next.href}"><span>Step ${next.number}</span>${inline(next.title)}</a>`
        : `<a class="pager__next" href="${base}docs/"><span>Next</span>The reference</a>`
    }
  </nav>`;
  const body = `<main class="tour" data-step="${step.slug}">
  ${rail}
  <div class="tour-main">
    <div class="tour-cols">
      <article class="tour-lesson prose">
        <p class="eyebrow">Step ${step.number} · ${step.section}</p>
        <h1>${inline(step.title)}</h1>
        ${prose.parse(step.lesson)}
        ${turn}
        ${refs}
      </article>
      <div class="tour-example">${example}</div>
    </div>
    ${pager}
  </div>
</main>`;
  return pageHTML({
    title: `${step.title} · The Evie tour`,
    description: "Learn Evie in twelve short steps, each with a program you can change and run.",
    active: "tour",
    entry: "tour.ts",
    body,
  });
}

rmSync(join(site, "tour"), { recursive: true, force: true });
for (const step of steps) write(`${step.href}index.html`, tourPage(step));

// ---------------------------------------------------------------- examples

// the playground's examples, in the order the picker lists them; each is
// src/samples/<id>.ev
const samples = [
  { id: "hero", title: "Bank account" },
  { id: "words", title: "Word count" },
  { id: "shapes", title: "Shapes and inheritance" },
  { id: "closures", title: "Closures" },
  { id: "errors", title: "Handling errors" },
  { id: "parallel", title: "Waiting in parallel" },
  { id: "shared", title: "Shared state without locks" },
  { id: "temperatures", title: "Reading input" },
  { id: "fib", title: "Fibonacci" },
];
const examples = samples.map((s) => ({ ...s, code: readFileSync(join(site, "src/samples", `${s.id}.ev`), "utf8").replaceAll("\r\n", "\n") }));
write("src/generated/examples.json", JSON.stringify(examples, null, 2));

// ---------------------------------------------------------------- pages

const sample = (name) =>
  highlight(readFileSync(join(site, "src/samples", name), "utf8").replaceAll("\r\n", "\n").trimEnd(), name.endsWith(".go.txt") ? "go" : "evie");
const fill = (html) =>
  html
    .replaceAll("{{base}}", base)
    .replaceAll("{{repo}}", repoURL)
    .replaceAll("{{steps}}", String(steps.length))
    .replace(/<script type="text\/plain" ((?:id|class)="[^"]+") data-sample="([^"]+)"><\/script>/g, (_, attr, name) => `<script type="text/plain" ${attr}>\n${plainScript(readFileSync(join(site, "src/samples", name), "utf8").replaceAll("\r\n", "\n").trimEnd())}\n</script>`)
    .replace(/<pre class="code" data-sample="([^"]+)"><\/pre>/g, (_, name) => `<pre class="code"><code>${sample(name)}</code></pre>`);

write(
  "index.html",
  pageHTML({
    title: "Evie: a small, fast scripting language for Go",
    description: "Evie is a dynamically typed scripting language in pure Go, with immutable bindings, awaitable tasks, classes and easy embedding.",
    active: "",
    entry: "main.ts",
    body: fill(readFileSync(join(site, "src/pages/home.html"), "utf8")),
  }),
);
write(
  "play/index.html",
  pageHTML({
    title: "Playground · Evie",
    description: "Write and run Evie code in your browser.",
    active: "play",
    entry: "play.ts",
    body: fill(readFileSync(join(site, "src/pages/play.html"), "utf8")),
  }),
);

write("public/favicon.svg", mark.replace('class="mark"', 'xmlns="http://www.w3.org/2000/svg"').replace("<circle", '<circle fill="#b23c0b"').replace("<path", '<path fill="none" stroke="#fff" stroke-width="2.6" stroke-linecap="round"'));

console.log(`wrote the home page, the playground, ${steps.length} tour steps, ${sections.length + 1} reference pages and ${examples.length} examples (base ${base})`);
// evie.wasm keeps Node running
process.exit(0);
