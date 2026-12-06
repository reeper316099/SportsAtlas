import { describe, expect, it } from "vitest";
import { filterPlayers, leaders, statNumber, unitOf } from "./roster";
import type { Player } from "./schema";
import { splitMentions } from "./text";

const made = (name: string, jersey: number, position: string, yards: string): Player => ({
  name,
  jersey,
  position,
  season: [{ category: "rushing", statType: "YDS", value: yards }],
  games: [],
  plays: [],
});
const all = [made("Zed Sample", 4, "RB", "50"), made("Amy Example", 30, "LB", "50")];

describe("players", () => {
  it("filters by unit and number, and sorts", () => {
    expect(unitOf("LB")).toBe("Defense");
    expect(unitOf(null)).toBe("Position not available");
    const none = { search: "", unit: "", sort: "number" } as const;
    expect(filterPlayers(all, none).map((p) => p.jersey)).toEqual([4, 30]);
    expect(filterPlayers(all, { ...none, sort: "name" })[0]?.name).toBe("Amy Example");
    expect(filterPlayers(all, { ...none, search: "#3" })).toEqual([]);
    expect(filterPlayers(all, { ...none, search: "linebacker" })).toHaveLength(1);
  });

  it("lists tied leaders and ignores values that are not numbers", () => {
    expect(leaders(all)[0]?.players).toHaveLength(2);
    expect(statNumber([{ category: "a", statType: "b", value: "3/4" }], "a", "b")).toBeNull();
    expect(statNumber([], "a", "b")).toBeNull();
  });

  it("splits play text around whole-word mentions only", () => {
    const mention = { name: "Jane Doe", match: "J.Doe" };
    expect(splitMentions("J.Doering to J.Doe.", [mention])).toEqual([
      { text: "J.Doering to " },
      { text: "J.Doe", name: "Jane Doe" },
      { text: "." },
    ]);
  });
});
