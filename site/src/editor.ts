// Evie in a CodeMirror editor: the language and its highlighting, shared by
// the playground and the runnable examples.
import { HighlightStyle, StreamLanguage, syntaxHighlighting } from "@codemirror/language";
import type { Extension } from "@codemirror/state";
import { tags } from "@lezer/highlight";
import { startState, token } from "./evie-syntax.js";

const evie = StreamLanguage.define<ReturnType<typeof startState>>({
  name: "evie",
  startState: () => startState(),
  copyState: (s) => ({ ...s, braces: [...s.braces] }),
  token: (stream, state) => token(stream, state),
  languageData: { commentTokens: { line: "//", block: { open: "/*", close: "*/" } } },
  tokenTable: {
    function: tags.function(tags.variableName),
    type: tags.typeName,
    builtin: tags.standard(tags.variableName),
    property: tags.propertyName,
  },
});

const highlighting = HighlightStyle.define([
  { tag: tags.keyword, class: "t-keyword" },
  { tag: tags.atom, class: "t-atom" },
  { tag: tags.string, class: "t-string" },
  { tag: tags.number, class: "t-number" },
  { tag: tags.comment, class: "t-comment" },
  { tag: tags.function(tags.variableName), class: "t-function" },
  { tag: tags.typeName, class: "t-type" },
  { tag: tags.standard(tags.variableName), class: "t-builtin" },
  { tag: tags.propertyName, class: "t-property" },
  { tag: tags.operator, class: "t-operator" },
  { tag: tags.punctuation, class: "t-punctuation" },
]);

// evieLanguage is what an editor needs to read Evie and colour it
export const evieLanguage: Extension[] = [evie, syntaxHighlighting(highlighting)];
