import { h } from "../dom";
import type { Guide } from "../schema";

/** The list of sport guides. */
export function atlas(guides: Guide[]): Node[] {
  if (guides.length === 0) return [h("p", { class: "state" }, "No guides are available.")];
  return [
    h("h2", {}, "Atlas"),
    ...guides.map(({ sport }) =>
      h(
        "div",
        { class: "card" },
        h("h3", {}, h("a", { href: `#/atlas/${sport.id}`, class: "term" }, sport.name)),
        h("p", {}, sport.tagline),
        h("p", { class: "muted" }, sport.levelCovered),
      ),
    ),
    h("p", { class: "muted" }, "More sports are planned."),
  ];
}
