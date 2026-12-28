# Evie's website

A tour with runnable steps, the reference and a playground, all running Evie
in the browser. Everything is generated from the repository, so the site never
drifts from the code:

- the tour is the steps in [`src/tour/`](src/tour), one file each: a header,
  the lesson, the program, the tasks under "Your turn" and a solution. The
  tests run every program and solution;
- the reference comes from [`docs/syntax.md`](../docs/syntax.md), one page per
  `##` section, and Getting Started from the README's setup section.
  A block of it that runs by itself and prints something becomes an example
  that runs in place; the build finds those by running each block through
  `evie.wasm`, so it needs `npm run wasm` first;
- a page of the reference can be written for the site instead, and then takes
  the place of its section of `docs/syntax.md`. Operators, the collection
  methods and the standard library are such pages: tables of calls the reader
  can edit, described in [`src/reference/lab.mjs`](src/reference/lab.mjs) with
  one data file each beside it. The build puts each call's real result on the
  page, and the tests run every call;
- the playground's examples are the programs in [`src/samples/`](src/samples),
  listed with their titles in [`scripts/build-content.mjs`](scripts/build-content.mjs);
- the playground runs Evie compiled to WebAssembly ([`wasm/main.go`](wasm/main.go))
  inside a Web Worker, so a busy program never freezes the page and Stop can
  end any program.
- the editor shows errors as you type, completes names and package members,
  and shows a function's docs on hover. A second worker of the same build
  answers with the analysis the VS Code extension uses
  ([`wasm/analysis.go`](wasm/analysis.go), [`src/assist.ts`](src/assist.ts)).

## Working on it

Needs Go and Node 20 or newer.

```bash
cd site
npm install
npm run wasm      # build public/evie.wasm (again after changing Evie itself)
npm run dev       # generate the pages and serve them with live reload
npm run build     # everything, into dist/
npm test          # run programs through evie.wasm under Node
```

`npm run dev` regenerates the pages once; after editing `docs/syntax.md`,
`src/samples/` or `src/pages`, run `npm run content` again.

With the site built and `npx vite preview --port 4173` running,
`node scripts/test-browser.mjs` drives headless Chrome through the playground:
loading, running, stdin, errors, stopping a runaway loop, and fitting a
phone's width. `SHOTS=<dir>` also saves screenshots.

## Layout

| Path | What it is |
|---|---|
| `scripts/build-content.mjs` | writes `index.html`, `play/`, `tour/`, `docs/` and `src/generated/` (all generated, not committed) |
| `scripts/build-wasm.mjs` | builds `public/evie.wasm` and copies Go's `wasm_exec.js` |
| `src/layout.mjs` | the head, header and footer every page shares |
| `src/pages/` | the bodies of the home page and the playground |
| `src/evie-syntax.js` | Evie's highlighting, used by the docs at build time and by the editor |
| `src/styles.css` | the whole design: tokens for light and dark, then each page |
| `src/play.ts` | the playground: editor, worker, output, sharing |
| `src/live.ts`, `src/runner.ts` | a runnable example (editor, Run, output), and the worker the examples of a page share |
| `src/lab.ts` | the reference's live tables: re-runs a call as the reader edits it |
| `src/tour.ts`, `src/main.ts` | the tour's tasks and progress, and the home page's tabbed example |
| `src/assist.ts` | the editor's errors, completion and hover |
| `public/evie-worker.js` | the worker that loads and runs Evie |

## Publishing

`.github/workflows/site.yml` builds the site on every change that can affect
it and deploys `main` to GitHub Pages. Turn Pages on once under the
repository's Settings → Pages, with **GitHub Actions** as the source. The
build uses `SITE_BASE=/<repository>/` for a project page; set it to `/` for a
custom domain.
