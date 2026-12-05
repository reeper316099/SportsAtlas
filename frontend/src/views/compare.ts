import { api } from "../bridge";
import { h } from "../dom";
import { formatDate, formatOpponent, formatScore } from "../format";
import type { Game, GameData, Schedule } from "../schema";
import { later } from "./loading";
import { statLabels } from "./tables";

/** Our numbers and the opponent's for one game, keyed by row name. */
function column(game: GameData): Map<string, string> {
  const opponent = game.summary.opponent;
  const stats = game.teamStats ?? {};
  const rows = new Map<string, string>([
    ["Date", formatDate(game.summary.date)],
    ["Result", `${game.summary.result} ${formatScore(game.summary)}`.trim()],
  ]);
  for (const [key, name] of Object.entries(statLabels)) {
    rows.set(name, stats[game.team]?.[key] ?? "not available");
    rows.set(`Opponent: ${name.toLowerCase()}`, stats[opponent]?.[key] ?? "not available");
  }
  return rows;
}

function table(left: GameData, right: GameData): Node[] {
  const a = column(left);
  const b = column(right);
  const title = (game: GameData) => h("th", { scope: "col" }, formatOpponent(game.summary));
  return [
    h(
      "table",
      {},
      h(
        "thead",
        {},
        h("tr", {}, h("th", { scope: "col" }, "Statistic"), title(left), title(right)),
      ),
      h(
        "tbody",
        {},
        ...[...a].map(([name, value]) =>
          h(
            "tr",
            {},
            h("th", { scope: "row" }, name),
            h("td", {}, value),
            h("td", {}, b.get(name) ?? ""),
          ),
        ),
      ),
    ),
  ];
}

/** Side by side official numbers for two finished games. */
export function compare(season: Schedule): Node[] {
  const finished = season.games.filter((game) => game.status === "final");
  const [first, second] = finished;
  if (!first || !second) {
    return [
      h("h2", {}, "Compare games"),
      h("p", { class: "state" }, "Two finished games are needed to compare."),
    ];
  }
  const picker = (label: string, start: Game) => {
    const select = h("select", { "aria-label": label });
    for (const game of finished) {
      select.append(
        h(
          "option",
          { value: String(game.id) },
          `${formatOpponent(game)}, ${formatDate(game.date)}`,
        ),
      );
    }
    select.value = String(start.id);
    return select;
  };
  const left = picker("First game", first);
  const right = picker("Second game", second);
  const result = h("div");
  const draw = () => {
    result.replaceChildren(
      later(
        Promise.all([api.game(Number(left.value)), api.game(Number(right.value))]),
        ([a, b]) => table(a, b),
        "Could not load those games.",
      ),
    );
  };
  left.addEventListener("change", draw);
  right.addEventListener("change", draw);
  draw();
  return [h("h2", {}, "Compare games"), h("p", { class: "controls" }, left, right), result];
}
