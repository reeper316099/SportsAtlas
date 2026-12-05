import { splitLinks } from "./text";
import type { Term } from "./schema";

type Child = Node | string;

/** Builds an element. Text is always added as text, never as HTML, so content cannot run code. */
export function h<K extends keyof HTMLElementTagNameMap>(
  tag: K,
  attributes: Record<string, string> = {},
  ...children: Child[]
): HTMLElementTagNameMap[K] {
  const element = document.createElement(tag);
  for (const [name, value] of Object.entries(attributes)) element.setAttribute(name, value);
  element.append(...children);
  return element;
}

/** A modal box with a Close button; the browser handles Escape and focus. */
export function popup(title: string, ...children: Child[]): void {
  const dialog = h("dialog", { "aria-label": title }, h("h2", {}, title), ...children);
  const close = h("button", { type: "button" }, "Close");
  close.addEventListener("click", () => {
    dialog.close();
  });
  const leave = () => {
    dialog.close(); // a link inside the box moved to another screen
  };
  window.addEventListener("hashchange", leave);
  dialog.addEventListener("close", () => {
    window.removeEventListener("hashchange", leave);
    dialog.remove();
  });
  dialog.append(close);
  document.body.append(dialog);
  dialog.showModal();
}

/** Shows one glossary entry with a way into the full glossary. */
export function showTerm(term: Term): void {
  popup(
    term.term,
    h("p", {}, term.definition),
    h("p", { class: "muted" }, term.example),
    h("p", {}, h("a", { href: `#/glossary/${term.id}`, class: "term" }, "Open in the glossary")),
  );
}

/** Turns guide text into nodes, with each glossary link as a button that shows the meaning. */
export function rich(source: string, terms: Term[]): Node[] {
  const find = (id: string) => terms.find((term) => term.id === id);
  return splitLinks(source, (id) => find(id)?.term ?? id).map((part) => {
    const term = part.term === undefined ? undefined : find(part.term);
    if (!term) return document.createTextNode(part.text);
    const button = h("button", { type: "button", class: "term" }, part.text);
    button.addEventListener("click", () => {
      showTerm(term);
    });
    return button;
  });
}
