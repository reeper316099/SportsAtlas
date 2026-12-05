import { h } from "../dom";
import { ballSpot, clock, downAndDistance, periodName, statusLabel } from "../football";
import { formatDate, formatOpponent } from "../format";
import type { GameData, Play } from "../schema";

interface Team {
  name: string;
  score: number | null;
  note: string;
  marker: string;
}

/** Away team on the left, home on the right, large scores, and details between them. */
function board(game: GameData, away: Team, home: Team, middle: string[]): HTMLElement {
  const name = (team: Team) =>
    h(
      "div",
      { class: team.name === game.team ? "who ours" : "who" },
      h("strong", {}, team.name),
      h("span", {}, team.note),
    );
  // A missing score is a dash, never a zero.
  const score = (team: Team) =>
    h(
      "div",
      { class: "points" },
      team.score === null ? "—" : String(team.score),
      h("span", { class: "marker" }, team.marker),
    );
  return h(
    "div",
    { class: "board" },
    name(away),
    score(away),
    h("div", { class: "middle" }, ...middle.filter(Boolean).map((line) => h("div", {}, line))),
    score(home),
    name(home),
  );
}

/** The top of the game screen. */
export function gameBoard(game: GameData): HTMLElement {
  const { summary, record } = game;
  const ties = record.ties > 0 ? `–${String(record.ties)}` : "";
  const team = (side: GameData["home"]): Team => {
    const ours = side.team === game.team;
    const result = ours ? summary.result : { W: "L", L: "W", T: "T", "": "" }[summary.result];
    return {
      name: side.team,
      score: side.points,
      // Only our own record is in the data.
      note: ours ? `${String(record.wins)}–${String(record.losses)}${ties} after this game` : "",
      marker: result === "W" ? "WIN" : "",
    };
  };
  const quarters = Math.max(game.home.lineScores.length, game.away.lineScores.length);
  return h(
    "section",
    { "aria-label": `${game.team} ${formatOpponent(summary)}` },
    board(game, team(game.away), team(game.home), [
      statusLabel(summary.status, quarters),
      formatDate(summary.date),
      summary.site === "neutral" ? "Neutral site" : "",
    ]),
  );
}

/** The score and situation listed with one play. */
export function playBoard(game: GameData, play: Play): HTMLElement {
  const team = (name: string, score: number): Team => ({
    name,
    score,
    note: play.offense === name ? "● has the ball" : "",
    marker: "",
  });
  const spot = play.yardsToGoal === null ? "" : `Ball at ${ballSpot(play.yardsToGoal)}`;
  return board(game, team(game.away.team, play.awayScore), team(game.home.team, play.homeScore), [
    `${periodName(play.period)} ${clock(play.clockSeconds)}`.trim(),
    downAndDistance(play),
    spot,
    play.type,
  ]);
}
