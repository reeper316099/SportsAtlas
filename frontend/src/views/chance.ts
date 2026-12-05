import { h } from "../dom";
import { clock, periodName } from "../football";
import type { GameData, Play } from "../schema";
import { s } from "../svg";

const percent = (value: number) => `${String(Math.round(value * 100))}%`;

/** The provider's win probability estimate over the game, as a line and as a table. */
export function chanceView(game: GameData, open: (playId: string) => void): Node[] {
  const known = game.plays.filter((play) => play.winChance !== null);
  if (known.length === 0) {
    return [h("p", { class: "state" }, "Win probability is not available for this game.")];
  }
  const width = 800;
  const step = width / Math.max(1, game.plays.length - 1);
  // A missing estimate breaks the line instead of being guessed across.
  let path = "";
  let drawing = false;
  game.plays.forEach((play, i) => {
    if (play.winChance === null) {
      drawing = false;
      return;
    }
    path += `${drawing ? "L" : "M"}${(i * step).toFixed(1)} ${((1 - play.winChance) * 200).toFixed(1)}`;
    drawing = true;
  });
  const picture = s(
    "svg",
    { viewBox: `0 -8 ${String(width)} 216`, class: "chart clickable", role: "img" },
    s("title", {}, `${game.team} win probability by play, model estimate`),
    s("line", { x1: 0, x2: width, y1: 100, y2: 100, class: "half" }),
    s("path", { d: path, class: "series" }),
    s("text", { x: 4, y: 12 }, "100%"),
    s("text", { x: 4, y: 96 }, "50%"),
    s("text", { x: 4, y: 196 }, "0%"),
  );
  // Clicking the chart opens the nearest play. The swing buttons below do this by keyboard.
  picture.addEventListener("click", (event) => {
    const box = picture.getBoundingClientRect();
    const index = Math.round(((event.clientX - box.left) / box.width) * (game.plays.length - 1));
    const play = game.plays[index];
    if (play && play.winChance !== null) open(play.id);
  });
  const byId = new Map<string, Play>(game.plays.map((play) => [play.id, play]));
  const swings = game.swings.flatMap((swing) => {
    const play = byId.get(swing.playId);
    if (!play) return [];
    const button = h(
      "button",
      { type: "button", class: "term" },
      `${periodName(play.period)} ${clock(play.clockSeconds)}`,
    );
    button.addEventListener("click", () => {
      open(play.id);
    });
    return [
      h(
        "tr",
        {},
        h("td", {}, button),
        h("td", {}, `${percent(swing.before)} → ${percent(swing.after)}`),
        h("td", {}, play.text ?? "Description not available"),
      ),
    ];
  });
  return [
    h(
      "p",
      {},
      `A model estimate of ${game.team}'s chance to win, made by the data provider. It is not a fact or a prediction by this app.`,
    ),
    picture,
    h("p", { class: "muted" }, "Click the line to open that play."),
    h("h3", {}, "Largest changes"),
    h(
      "p",
      { class: "muted" },
      "The feed does not say exactly when it measures, so read these as changes around a play.",
    ),
    h("table", {}, h("tbody", {}, ...swings)),
    h(
      "details",
      {},
      h("summary", {}, "All estimates as text"),
      h(
        "ul",
        {},
        ...known.map((play) =>
          h(
            "li",
            {},
            `${periodName(play.period)} ${clock(play.clockSeconds)}: ${percent(play.winChance ?? 0)}`,
          ),
        ),
      ),
    ),
  ];
}
