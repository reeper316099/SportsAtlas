import { h } from "../dom";

/** Shows a loading line, then whatever `draw` makes from the data, or an error. */
export function later<T>(
  load: Promise<T>,
  draw: (data: T) => Node[],
  failure: string,
): HTMLElement {
  const root = h("div", {}, h("p", { class: "state" }, "Loading…"));
  load
    .then((data) => {
      root.replaceChildren(...draw(data));
    })
    .catch((error: unknown) => {
      root.replaceChildren(h("p", { class: "state error" }, failure));
      console.error(error);
    });
  return root;
}
