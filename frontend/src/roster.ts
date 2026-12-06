import type { Player, StatLine } from "./schema";

export const units = ["Offense", "Defense", "Special teams", "Position not available"] as const;
export type Unit = (typeof units)[number];

/** Position abbreviations the data uses: full name and which unit they play in. */
const positions: Record<string, [string, Unit]> = {
  QB: ["Quarterback", "Offense"],
  RB: ["Running back", "Offense"],
  FB: ["Fullback", "Offense"],
  WR: ["Wide receiver", "Offense"],
  TE: ["Tight end", "Offense"],
  OL: ["Offensive line", "Offense"],
  DL: ["Defensive line", "Defense"],
  DE: ["Defensive end", "Defense"],
  DT: ["Defensive tackle", "Defense"],
  LB: ["Linebacker", "Defense"],
  CB: ["Cornerback", "Defense"],
  S: ["Safety", "Defense"],
  DB: ["Defensive back", "Defense"],
  K: ["Kicker", "Special teams"],
  PK: ["Place kicker", "Special teams"],
  P: ["Punter", "Special teams"],
  LS: ["Long snapper", "Special teams"],
};

export const unitOf = (position: string | null): Unit =>
  positions[position ?? ""]?.[1] ?? "Position not available";

export const positionName = (position: string | null): string =>
  position === null ? "Position not available" : (positions[position]?.[0] ?? position);

export interface Filter {
  search: string;
  unit: Unit | "";
  sort: "number" | "name";
}

/** The players a filter keeps, sorted. A search matches the name, position or "#number". */
export function filterPlayers(all: Player[], { search, unit, sort }: Filter): Player[] {
  const wanted = search.trim().toLowerCase();
  const found = all.filter((player) => {
    if (unit && unitOf(player.position) !== unit) return false;
    if (!wanted) return true;
    if (wanted.startsWith("#")) return `#${String(player.jersey ?? "")}` === wanted;
    return [player.name, player.position ?? "", positionName(player.position)].some((text) =>
      text.toLowerCase().includes(wanted),
    );
  });
  const number = (player: Player) => player.jersey ?? Number.MAX_SAFE_INTEGER;
  return found.sort(
    (a, b) => (sort === "number" ? number(a) - number(b) : 0) || a.name.localeCompare(b.name),
  );
}

/** A stat as a number, or null when it is missing or not a plain number. */
export function statNumber(lines: StatLine[], category: string, statType: string): number | null {
  const line = lines.find((l) => l.category === category && l.statType === statType);
  const value = line?.value.trim() ? Number(line.value) : Number.NaN;
  return Number.isFinite(value) ? value : null;
}

const leaderStats: [string, string, string][] = [
  ["Passing yards", "passing", "YDS"],
  ["Rushing yards", "rushing", "YDS"],
  ["Receiving yards", "receiving", "YDS"],
  ["Total tackles", "defensive", "TOT"],
  ["Sacks", "defensive", "SACKS"],
  ["Interceptions", "interceptions", "INT"],
  ["Points by kicking", "kicking", "PTS"],
];

export interface Leader {
  title: string;
  value: number;
  players: Player[];
}

/** The highest season total in each headline stat; ties are all listed. */
export function leaders(all: Player[]): Leader[] {
  return leaderStats.flatMap(([title, category, statType]) => {
    const totals = all.map((player) => ({
      player,
      value: statNumber(player.season, category, statType),
    }));
    const value = Math.max(0, ...totals.map((total) => total.value ?? 0));
    if (value === 0) return [];
    const players = totals.filter((total) => total.value === value).map((total) => total.player);
    return [{ title, value, players }];
  });
}
