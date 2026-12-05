import { formatDate, formatOpponent, formatScore } from "../format";
import { h } from "../dom";
import type { Game, Schedule } from "../schema";

const results = { W: "Win", L: "Loss", T: "Tie", "": "" };

/** One game as a card that opens the game viewer. */
function gameCard(game: Game): HTMLElement {
  const week = game.seasonType === "postseason" ? "Postseason" : `Week ${String(game.week)}`;
  return h(
    "a",
    { href: `#/game/${String(game.id)}`, class: `game ${game.result}` },
    h("span", { class: "muted" }, `${week} · ${formatDate(game.date)}`),
    h("strong", {}, formatOpponent(game)),
    h("span", { class: "final" }, formatScore(game)),
    // The word carries the meaning; color only repeats it.
    h("span", { class: "result" }, results[game.result]),
  );
}

/** The season schedule and results. */
export function schedule(season: Schedule): Node[] {
  const title = h("h2", {}, `${season.team} football, ${String(season.season)}`);
  if (season.games.length === 0) return [title, h("p", { class: "state" }, "No games available.")];
  const tile = (label: string, value: number | string) =>
    h("div", { class: "tile" }, h("strong", {}, String(value)), h("span", {}, label));
  const { totals } = season;
  const margin =
    totals.games > 0 ? ((totals.pointsFor - totals.pointsAgainst) / totals.games).toFixed(1) : "—";
  return [
    title,
    h(
      "div",
      { class: "tiles", "aria-label": "Record in finished games" },
      tile("Wins", season.wins),
      tile("Losses", season.losses),
      ...(season.ties > 0 ? [tile("Ties", season.ties)] : []),
      tile("Conference", `${String(totals.conferenceWins)}–${String(totals.conferenceLosses)}`),
      tile("Points for", totals.pointsFor),
      tile("Points against", totals.pointsAgainst),
      tile("Average margin", margin),
      tile("Streak", totals.streak || "—"),
    ),
    h("div", { class: "games" }, ...season.games.map(gameCard)),
  ];
}
