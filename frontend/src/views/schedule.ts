import { formatDate, formatOpponent, formatScore } from "../format";
import { h } from "../dom";
import type { Schedule } from "../schema";

/** The season schedule and results. */
export function schedule(season: Schedule): Node[] {
  const title = h("h2", {}, `${season.team} football, ${String(season.season)}`);
  if (season.games.length === 0) return [title, h("p", { class: "state" }, "No games available.")];
  const ties = season.ties > 0 ? `–${String(season.ties)}` : "";
  const head = ["Week", "Date", "Opponent", "Result", "Score"];
  return [
    title,
    h("p", {}, `Record in finished games: ${String(season.wins)}–${String(season.losses)}${ties}`),
    h(
      "table",
      {},
      h("thead", {}, h("tr", {}, ...head.map((name) => h("th", { scope: "col" }, name)))),
      h(
        "tbody",
        {},
        ...season.games.map((game) =>
          h(
            "tr",
            {},
            h("td", {}, game.seasonType === "postseason" ? "Postseason" : String(game.week)),
            h("td", {}, formatDate(game.date)),
            h("td", {}, formatOpponent(game)),
            // The letter carries the meaning; color only repeats it.
            h("td", { class: game.result }, game.result || "—"),
            h("td", {}, formatScore(game)),
          ),
        ),
      ),
    ),
  ];
}
