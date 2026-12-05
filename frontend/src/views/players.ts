import { api } from "../bridge";
import { h } from "../dom";
import type { Player } from "../schema";
import { byCategory, categoryName, statText } from "../stats";
import { later } from "./loading";

const label = (player: Player) =>
  [player.jersey === null ? "" : `#${String(player.jersey)}`, player.name, player.position ?? ""]
    .filter(Boolean)
    .join(" ");

function detail(player: Player): Node[] {
  const season = byCategory(player.season).map(([category, lines]) =>
    h("div", { class: "card" }, h("h3", {}, categoryName(category)), h("p", {}, statText(lines))),
  );
  const games = player.games.map((game) =>
    h(
      "tr",
      {},
      h(
        "td",
        {},
        h("a", { href: `#/game/${String(game.gameId)}/box`, class: "term" }, game.opponent),
      ),
      h(
        "td",
        {},
        ...byCategory(game.lines).map(([category, lines]) =>
          h("div", {}, `${categoryName(category)}: ${statText(lines)}`),
        ),
      ),
    ),
  );
  return [
    h("h2", {}, label(player)),
    h("h3", {}, "Season totals"),
    ...(season.length ? season : [h("p", { class: "muted" }, "Season totals are not available.")]),
    h("h3", {}, "Game by game"),
    games.length
      ? h("table", {}, h("tbody", {}, ...games))
      : h("p", { class: "muted" }, "Game numbers are not available."),
  ];
}

/** The player list, or one player's page. */
export function players(name?: string): Node[] {
  return [
    later(
      api.players(),
      (all) => {
        const chosen = all.find((player) => player.name === name);
        if (chosen) {
          return [
            h("p", {}, h("a", { href: "#/players", class: "term" }, "← Players")),
            ...detail(chosen),
          ];
        }
        if (all.length === 0) return [h("p", { class: "state" }, "No player numbers available.")];
        return [
          h("h2", {}, "Players"),
          h("p", { class: "muted" }, "Everyone with at least one recorded number this season."),
          h(
            "div",
            { class: "games" },
            ...all.map((player) =>
              h(
                "a",
                { href: `#/players/${encodeURIComponent(player.name)}`, class: "guide-lite" },
                label(player),
              ),
            ),
          ),
        ];
      },
      "Could not load the players.",
    ),
  ];
}
