// The screens are written in Spanish. In any other language of the browser, each sentence they draw is looked up in
// lang-en.js on its way to the page: every JSX element of the app is made through `magellanElement` (see the build).
import React from "react";
import { EN } from "./lang-en.js";

const wanted = (typeof navigator !== "undefined" && (navigator.languages?.[0] || navigator.language)) || "es";
export const SPANISH = /^es\b/i.test(wanted);
export const LOCALE = SPANISH ? "es-ES" : "en-GB";
if (typeof document !== "undefined") document.documentElement.lang = SPANISH ? "es" : "en";

/** One text in the language of the page; anything that is not a known sentence stays as it is. */
export function inLang(text) {
  if (SPANISH || typeof text !== "string") return text;
  const bare = text.trim();
  if (!Object.hasOwn(EN, bare)) return text;
  return text.replace(bare, () => EN[bare]);
}

const SPOKEN = ["placeholder", "title", "aria-label", "aria-description", "alt", "label"];
const child = (value) => (Array.isArray(value) ? value.map(child) : inLang(value));

export function magellanElement(type, props, ...children) {
  if (SPANISH) return React.createElement(type, props, ...children);
  let shown = props;
  for (const name of SPOKEN) {
    const said = props?.[name];
    if (typeof said === "string" && inLang(said) !== said) shown = { ...shown, [name]: inLang(said) };
  }
  // An option without a value sends its text: the value stays as written when the text is translated.
  if (type === "option" && shown?.value === undefined && children.every((c) => typeof c === "string" || typeof c === "number")) shown = { ...shown, value: children.join("") };
  return React.createElement(type, shown, ...children.map(child));
}
