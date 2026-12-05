import { api } from "../bridge";
import { h } from "../dom";
import type { Card } from "../schema";
import { later } from "./loading";
import { wanted } from "./replay";

function card(item: Card): HTMLElement {
  const plays = item.plays.map((moment) => {
    const button = h("button", { type: "button", class: "moment" }, moment.label);
    button.addEventListener("click", () => {
      wanted.set(moment.gameId, moment.playId);
      location.hash = `#/game/${String(moment.gameId)}/plays`;
    });
    return button;
  });
  return h(
    "section",
    { class: "highlight" },
    h("h3", {}, item.title),
    h("p", { class: "big" }, item.value),
    h("p", { class: "muted" }, item.sample),
    h("p", {}, item.meaning),
    ...plays,
    h(
      "details",
      {},
      h("summary", {}, "How was this calculated?"),
      h("ul", {}, ...item.steps.map((step) => h("li", {}, step))),
    ),
  );
}

/** The season highlights board. */
export function highlights(): Node[] {
  return [
    h("h2", {}, "Highlights"),
    h(
      "p",
      { class: "muted" },
      "Computed only from this season's data. No comparison with other teams or seasons.",
    ),
    later(
      api.highlights(),
      (cards) =>
        cards.length === 0
          ? [h("p", { class: "state" }, "No finished games yet.")]
          : [h("div", { class: "board-grid" }, ...cards.map(card))],
      "Could not load the highlights.",
    ),
  ];
}
