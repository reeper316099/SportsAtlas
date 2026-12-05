import { describe, expect, it } from "vitest";
import { formatDate, formatOpponent, formatScore } from "./format";
import { parseRoute } from "./route";
import { infoSchema, type Game } from "./schema";
import { splitLinks } from "./text";

const game: Game = {
  id: 1,
  week: 1,
  seasonType: "regular",
  date: "2099-09-01T19:00:00.000Z",
  site: "away",
  opponent: "Sample Tech",
  venue: null,
  conferenceGame: false,
  status: "final",
  teamPoints: 0,
  opponentPoints: 7,
  result: "L",
  poll: null,
};

describe("format", () => {
  it("keeps zero as a real score and never invents one", () => {
    expect(formatScore(game)).toBe("0–7");
    expect(formatScore({ ...game, teamPoints: null })).toBe("Score not available");
    expect(formatScore({ ...game, status: "scheduled" })).toBe("Not played yet");
    expect(formatScore({ ...game, status: "cancelled" })).toBe("Cancelled");
    expect(formatDate("junk")).toBe("not available");
  });
  it("names the site", () => {
    expect(formatOpponent(game)).toBe("at Sample Tech");
    expect(formatOpponent({ ...game, site: "neutral" })).toBe("vs Sample Tech (neutral site)");
  });
});

describe("splitLinks", () => {
  const name = () => "Down";
  it("splits plain and linked text", () => {
    expect(splitLinks("One [[down|try]] more [[down]].", name)).toEqual([
      { text: "One " },
      { text: "try", term: "down" },
      { text: " more " },
      { text: "down", term: "down" },
      { text: "." },
    ]);
  });
  it("capitalizes a term that starts a sentence", () => {
    expect(splitLinks("[[down]] one. [[down]] two.", name).map((p) => p.text)).toContain("Down");
  });
});

describe("parseRoute", () => {
  it("reads guide tabs and falls back safely", () => {
    expect(parseRoute("#/atlas/football/quiz")).toEqual({
      page: "guide",
      sport: "football",
      tab: "quiz",
    });
    expect(parseRoute("#/atlas/football/nope")).toMatchObject({ tab: "learn" });
    expect(parseRoute("#/<script>")).toEqual({ page: "atlas" });
  });
});

describe("schema", () => {
  it("rejects a missing field", () => {
    expect(() => infoSchema.parse({ name: "A" })).toThrow();
  });
});
