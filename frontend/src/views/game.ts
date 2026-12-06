import { api } from "../bridge";
import { h } from "../dom";
import { clock, periodName } from "../football";
import { formatDate, formatOpponent } from "../format";
import { gameTabs, type GameTab } from "../route";
import type { GameData, Guide, Term } from "../schema";
import { chanceView } from "./chance";
import { playText } from "./mentions";
import { replay, selected, type Replay } from "./replay";
import { gameBoard } from "./scoreboard";
import { boxView, drivesView } from "./tables";

const labels: Record<GameTab, string> = {
  plays: "Play-by-play",
  drives: "Drives",
  chance: "Win probability",
  box: "Box score",
  key: "Key plays",
};

let active: { replay: Replay; root: HTMLElement } | null = null;

/** Moves the replay if one is on screen; reports whether it did. */
export function stepReplay(by: number): boolean {
  if (!active?.root.isConnected) return false;
  active.replay.step(by);
  return true;
}

/** Opens the play-by-play on a particular play. */
function openPlay(game: GameData, playId: string): void {
  const index = game.plays.findIndex((play) => play.id === playId);
  if (index >= 0) selected.set(game.summary.id, index);
  location.hash = `#/game/${String(game.summary.id)}/plays`;
}

function keyView(game: GameData): Node[] {
  const swings = new Set(game.swings.map((swing) => swing.playId));
  const cards = game.plays.flatMap((play) => {
    const why = [
      play.scoring ? "Scoring play" : "",
      play.turnover ? "Turnover" : "",
      play.explosive ? "Explosive gain" : "",
      swings.has(play.id) ? "Large win probability change (model estimate)" : "",
    ].filter(Boolean);
    if (why.length === 0) return [];
    const button = h("button", { type: "button" }, "Show on the field");
    button.addEventListener("click", () => {
      openPlay(game, play.id);
    });
    return [
      h(
        "div",
        { class: "card" },
        h("h3", {}, `${periodName(play.period)} ${clock(play.clockSeconds)} · ${play.offense}`),
        h("p", { class: "muted" }, why.join(" · ")),
        h("p", {}, ...playText(play)),
        button,
      ),
    ];
  });
  return [
    h(
      "p",
      { class: "muted" },
      "A key play here is a score, a turnover, a run of 10+ or pass of 20+ yards, or one of the five largest win probability changes.",
    ),
    ...(cards.length ? cards : [h("p", { class: "state" }, "No key plays recorded.")]),
  ];
}

function body(game: GameData, tab: GameTab, terms: Term[], root: HTMLElement): Node[] {
  switch (tab) {
    case "plays": {
      if (game.plays.length === 0) {
        return [h("p", { class: "state" }, "No play-by-play is available for this game.")];
      }
      const view = replay(game, terms);
      active = { replay: view, root };
      return view.nodes;
    }
    case "drives":
      return drivesView(game);
    case "chance":
      return chanceView(game, (playId) => {
        openPlay(game, playId);
      });
    case "box":
      return boxView(game);
    case "key":
      return keyView(game);
  }
}

/** One game. Data arrives from Go after the screen appears, so it starts in a loading state. */
export function gamePage(id: number, tab: GameTab, guides: Guide[]): Node[] {
  const root = h("div", {}, h("p", { class: "state" }, "Loading game…"));
  const terms = guides.find((g) => g.sport.id === "football")?.terms ?? [];
  active = null;
  api
    .game(id)
    .then((game) => {
      const warnings = game.orderProblems
        ? [
            h(
              "p",
              { class: "muted" },
              `This game's feed has ${String(game.orderProblems)} places where the clock or score goes backwards. Plays are shown as recorded.`,
            ),
          ]
        : [];
      root.replaceChildren(
        // Screen readers jump between headings; the scoreboard already shows this visually.
        h(
          "h2",
          { class: "sr-only" },
          `${formatOpponent(game.summary)}, ${formatDate(game.summary.date)}: ${labels[tab]}`,
        ),
        gameBoard(game),
        ...warnings,
        h(
          "div",
          { class: "tabs" },
          ...gameTabs.map((name) =>
            h(
              "a",
              {
                href: `#/game/${String(id)}/${name}`,
                ...(name === tab ? { "aria-current": "page" } : {}),
              },
              labels[name],
            ),
          ),
        ),
        ...body(game, tab, terms, root),
      );
    })
    .catch((error: unknown) => {
      root.replaceChildren(h("p", { class: "state error" }, "Could not load this game."));
      console.error(error);
    });
  return [h("p", {}, h("a", { href: "#/schedule", class: "term" }, "← Schedule")), root];
}
