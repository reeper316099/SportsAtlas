import type { StatLine } from "./schema";

/** Groups a player's numbers by category, keeping the provider's order. */
export function byCategory(lines: StatLine[]): [string, StatLine[]][] {
  const groups = new Map<string, StatLine[]>();
  for (const line of lines) {
    const group = groups.get(line.category) ?? [];
    group.push(line);
    groups.set(line.category, group);
  }
  return [...groups];
}

/** "YDS 120 · TD 1" */
export const statText = (lines: StatLine[]) =>
  lines.map((line) => `${line.statType} ${line.value}`).join(" · ");

/** "kickReturns" becomes "Kick returns". */
export function categoryName(category: string): string {
  const words = category.replace(/([a-z])([A-Z])/g, "$1 $2").toLowerCase();
  return words.charAt(0).toUpperCase() + words.slice(1);
}
