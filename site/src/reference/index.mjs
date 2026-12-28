// The pages of the reference, in order. A page is prose, <file>.md beside
// this file, in which every example stands alone so that it runs; or, with
// lab set, a set of tables of calls the reader can edit, <file>.mjs (see
// lab.mjs). A page's address comes from its title, so changing a title moves
// the page. overview.md opens the reference, above Getting Started.
export default [
  { title: "Packages & Imports", file: "packages-imports" },
  { title: "Bindings & Mutability", file: "bindings-mutability" },
  { title: "Data Types & Literals", file: "data-types-literals" },
  { title: "Operators", file: "operators", lab: true },
  { title: "Functions & Closures", file: "functions-closures" },
  { title: "Control Flow", file: "control-flow" },
  { title: "Classes & Object-Oriented Programming", file: "classes-object-oriented-programming" },
  { title: "Built-in Collection Methods", file: "collections", lab: true },
  { title: "Error Handling", file: "error-handling" },
  { title: "Concurrency: `go`, `await`, & `Task`", file: "concurrency-go-await-task" },
  { title: "Go Host Embedding", file: "go-host-embedding" },
  { title: "Standard Library", file: "stdlib", lab: true },
];
