import { h } from "../dom";
import { playerLink } from "./mentions";
import { ballSpot, clock, periodName } from "../football";
import type { GameData } from "../schema";
import { s } from "../svg";

const orMissing = (value: number | null) => (value === null ? "not available" : String(value));

function table(head: string[], rows: (Node | string)[][]): HTMLElement {
  return h(
    "table",
    {},
    h("thead", {}, h("tr", {}, ...head.map((name) => h("th", { scope: "col" }, name)))),
    h("tbody", {}, ...rows.map((row) => h("tr", {}, ...row.map((cell) => h("td", {}, cell))))),
  );
}

/** One bar per drive, from where it started to where it ended. Our team moves right. */
function driveChart(game: GameData): SVGElement {
  const gap = 16;
  const x = (offense: string, toGoal: number) =>
    60 + (offense === game.team ? 100 - toGoal : toGoal) * 6;
  const bars = game.drives.flatMap((drive, i) => {
    const y = i * gap + 4;
    const label = s("text", { x: 0, y: y + 9 }, String(drive.number));
    if (drive.startYardsToGoal === null || drive.endYardsToGoal === null) {
      return [label, s("text", { x: 64, y: y + 9 }, "spot not available")];
    }
    const from = x(drive.offense, drive.startYardsToGoal);
    const to = x(drive.offense, drive.endYardsToGoal);
    return [
      label,
      s("rect", {
        x: Math.min(from, to),
        y,
        width: Math.max(2, Math.abs(to - from)),
        height: 10,
        class: drive.offense === game.team ? "bar us" : "bar them",
      }),
      s("circle", { cx: to, cy: y + 5, r: 4 }),
      s("text", { x: 668, y: y + 9 }, drive.result),
    ];
  });
  const height = game.drives.length * gap + 4;
  return s(
    "svg",
    { viewBox: `0 0 800 ${String(height)}`, class: "chart drives", role: "img" },
    s("title", {}, "Where each drive started and ended; the table below lists the same drives"),
    s("line", { x1: 360, x2: 360, y1: 0, y2: height, class: "half" }),
    ...bars,
  );
}

export function drivesView(game: GameData): Node[] {
  if (game.drives.length === 0) return [h("p", { class: "state" }, "No drive data available.")];
  const note = game.drivePointsOk
    ? []
    : [
        h(
          "p",
          { class: "muted" },
          "Drive points are hidden for this game: they do not add up to the final score.",
        ),
      ];
  return [
    ...note,
    h(
      "p",
      { class: "muted" },
      `Filled bars: ${game.team}, moving right. Outlined bars: ${game.summary.opponent}, moving left. The dot marks the end; the middle line is midfield.`,
    ),
    driveChart(game),
    table(
      ["#", "Team", "Started", "From", "Plays", "Yards", "Time", "Result", "Points"],
      game.drives.map((drive) => [
        String(drive.number),
        drive.offense,
        `${periodName(drive.startPeriod)} ${clock(drive.startClockSeconds)}`,
        ballSpot(drive.startYardsToGoal),
        orMissing(drive.plays),
        orMissing(drive.yards),
        clock(drive.elapsedSeconds) || "not available",
        drive.result || "not available",
        game.drivePointsOk ? String(drive.points) : "not available",
      ]),
    ),
  ];
}

export const statLabels: Record<string, string> = {
  firstDowns: "First downs",
  totalYards: "Total yards",
  netPassingYards: "Passing yards",
  completionAttempts: "Completions-attempts",
  rushingYards: "Rushing yards",
  rushingAttempts: "Rushing attempts",
  thirdDownEff: "Third downs (made-tried)",
  fourthDownEff: "Fourth downs (made-tried)",
  turnovers: "Turnovers",
  totalPenaltiesYards: "Penalties-yards",
  possessionTime: "Time of possession",
};

export function boxView(game: GameData): Node[] {
  const teams = [game.away.team, game.home.team];
  const stats = game.teamStats ?? {};
  const keys = [...new Set(teams.flatMap((team) => Object.keys(stats[team] ?? {})))];
  const known = Object.keys(statLabels);
  keys.sort((a, b) => (known.indexOf(a) + 1 || 999) - (known.indexOf(b) + 1 || 999));
  const quarters = Math.max(game.home.lineScores.length, game.away.lineScores.length);
  const lines = quarters
    ? [
        table(
          ["Team", ...Array.from({ length: quarters }, (_, i) => periodName(i + 1)), "Final"],
          [game.away, game.home].map((side) => [
            side.team,
            ...Array.from({ length: quarters }, (_, i) => orMissing(side.lineScores[i] ?? null)),
            orMissing(side.points),
          ]),
        ),
      ]
    : [];
  if (keys.length === 0 && lines.length === 0) {
    return [h("p", { class: "state" }, "No box score available.")];
  }
  const mismatches = game.mismatches.map((m) =>
    h(
      "p",
      { class: "muted" },
      `${m.team}: the official box score has ${String(m.box)} total yards; adding up its plays gives ${String(m.plays)}. Both are shown as recorded.`,
    ),
  );
  const players = game.playerStats.length
    ? [
        h("h3", {}, "Players"),
        table(
          ["Team", "Player", "Category", "Stat", "Value"],
          game.playerStats.map((p) => [
            p.team,
            p.team === game.team ? playerLink(p.name) : p.name,
            p.category,
            p.statType,
            p.value,
          ]),
        ),
      ]
    : [h("p", { class: "muted" }, "Player statistics are not available.")];
  return [
    ...lines,
    h("h3", {}, "Team statistics"),
    table(
      ["Statistic", ...teams],
      keys.map((key) => [
        statLabels[key] ?? key,
        ...teams.map((team) => stats[team]?.[key] ?? "not available"),
      ]),
    ),
    ...mismatches,
    ...players,
  ];
}
