import type { Play } from "./schema";

// Pure helpers for showing plays. None of them fills in a value that is missing.

export function periodName(period: number): string {
  if (period < 1) return "period not available";
  if (period <= 4) return `Q${String(period)}`;
  return `OT${String(period - 4)}`;
}

export function clock(seconds: number | null): string {
  if (seconds === null) return "";
  return `${String(Math.floor(seconds / 60))}:${String(seconds % 60).padStart(2, "0")}`;
}

export function downAndDistance(play: Play): string {
  const names = ["1st", "2nd", "3rd", "4th"];
  const down = play.down === null ? undefined : names[play.down - 1];
  if (down === undefined || play.distance === null || play.distance < 1) return "";
  const goal = play.yardsToGoal !== null && play.distance >= play.yardsToGoal;
  return `${down} & ${goal ? "goal" : String(play.distance)}`;
}

export function ballSpot(yardsToGoal: number | null): string {
  if (yardsToGoal === null) return "not available";
  if (yardsToGoal === 50) return "midfield";
  return yardsToGoal > 50
    ? `own ${String(100 - yardsToGoal)}`
    : `opponent's ${String(yardsToGoal)}`;
}

/** Positions in yards from the left goal line. Our team is always drawn moving right. */
export interface FieldMarks {
  direction: 1 | -1;
  start: number;
  toGain: number | null;
  end: number | null;
}

export function fieldMarks(play: Play, team: string): FieldMarks | null {
  if (play.yardsToGoal === null || play.category === "admin" || !play.offense) return null;
  const direction = play.offense === team ? 1 : -1;
  const start = direction === 1 ? 100 - play.yardsToGoal : play.yardsToGoal;
  const ahead = (yards: number) => Math.min(100, Math.max(0, start + direction * yards));
  const moved = (play.category === "run" || play.category === "pass") && !play.turnover;
  return {
    direction,
    start,
    toGain: play.down !== null && play.distance !== null ? ahead(play.distance) : null,
    end: moved && play.yardsGained !== null ? ahead(play.yardsGained) : null,
  };
}

/** What the middle of the scoreboard says about the game as a whole. */
export function statusLabel(status: string, quarters: number): string {
  if (status === "final") return quarters > 4 ? "Final / OT" : "Final";
  if (status === "cancelled") return "Cancelled";
  if (status === "scheduled") return "Not played yet";
  return "Unfinished when fetched";
}

export interface Badge {
  text: string;
  kind: "score" | "turnover" | "big" | "gain" | "loss";
}

/** Short labels for a play, taken only from fields the data has. */
export function badges(play: Play): Badge[] {
  const out: Badge[] = [];
  if (play.scoring) out.push({ text: "SCORE", kind: "score" });
  if (play.turnover) out.push({ text: "TURNOVER", kind: "turnover" });
  if (play.explosive) out.push({ text: "BIG PLAY", kind: "big" });
  const moved = (play.category === "run" || play.category === "pass") && !play.turnover;
  const yards = play.yardsGained;
  if (moved && yards !== null) {
    const word = Math.abs(yards) === 1 ? "yard" : "yards";
    const sign = yards > 0 ? "+" : "";
    out.push({ text: `${sign}${String(yards)} ${word}`, kind: yards < 0 ? "loss" : "gain" });
  }
  return out;
}

export const playFilters = {
  all: () => true,
  scoring: (play: Play) => play.scoring,
  turnovers: (play: Play) => play.turnover,
  explosive: (play: Play) => play.explosive,
} satisfies Record<string, (play: Play) => boolean>;
export type PlayFilter = keyof typeof playFilters;
