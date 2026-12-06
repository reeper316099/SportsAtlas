import { h } from "../dom";
import type { Guide } from "../schema";

/** The list of sport guides. */
export function atlas(guides: Guide[]): Node[] {
  if (guides.length === 0) return [h("p", { class: "state" }, "No guides are available.")];
  return [
    h("h2", {}, "Atlas"),
    h(
      "div",
      { class: "guides" },
      ...guides.map(({ sport, terms }) =>
        h(
          "a",
          { href: `#/atlas/${sport.id}`, class: "guide" },
          h("h3", {}, sport.name),
          h("p", {}, sport.tagline),
          h(
            "p",
            { class: "facts" },
            `${String(terms.length)} terms · ${String(sport.quiz.length)} quiz questions`,
          ),
          h("p", { class: "facts" }, sport.levelCovered),
        ),
      ),
    ),
    h("p", { class: "muted" }, "Ice hockey, tennis and volleyball are planned."),
  ];
}
