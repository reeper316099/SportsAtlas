import type { Game } from "./schema";

/** Shows a stored date, or says it is not available. */
export function formatDate(iso: string): string {
  const date = new Date(iso);
  if (Number.isNaN(date.getTime())) return "not available";
  return date.toLocaleDateString("en-US", { month: "short", day: "numeric", year: "numeric" });
}

/** The score column: never shows a number we do not have. */
export function formatScore(game: Game): string {
  if (game.status === "cancelled") return "Cancelled";
  if (game.status === "scheduled") return "Not played yet";
  if (game.teamPoints === null || game.opponentPoints === null) return "Score not available";
  const score = `${String(game.teamPoints)}–${String(game.opponentPoints)}`;
  return game.status === "in_progress" ? `${score} (unfinished when fetched)` : score;
}

/** How the opponent is written: "at X" away, "vs X" otherwise. */
export function formatOpponent(game: Game): string {
  const neutral = game.site === "neutral" ? " (neutral site)" : "";
  return `${game.site === "away" ? "at" : "vs"} ${game.opponent}${neutral}`;
}
