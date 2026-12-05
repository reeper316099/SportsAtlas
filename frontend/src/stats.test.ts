import { describe, expect, it } from "vitest";
import { byCategory, categoryName, statText } from "./stats";

describe("player stats", () => {
  const lines = [
    { category: "rushing", statType: "YDS", value: "12" },
    { category: "kickReturns", statType: "NO", value: "1" },
    { category: "rushing", statType: "TD", value: "0" },
  ];
  it("groups by category and keeps zero", () => {
    const groups = byCategory(lines);
    expect(groups.map(([name]) => name)).toEqual(["rushing", "kickReturns"]);
    expect(statText(groups[0]?.[1] ?? [])).toBe("YDS 12 · TD 0");
    expect(categoryName("kickReturns")).toBe("Kick returns");
  });
});
