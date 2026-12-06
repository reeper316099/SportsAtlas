import { describe, expect, it } from "vitest";
import {
  badges,
  ballSpot,
  clock,
  downAndDistance,
  fieldMarks,
  periodName,
  playFilters,
  statusLabel,
  drivePath,
  matches,
  noCriteria,
  spotLabel,
} from "./football";
import { parseRoute } from "./route";
import type { Play } from "./schema";

const play: Play = {
  id: "1",
  driveId: "d",
  driveNumber: 1,
  period: 1,
  clockSeconds: 65,
  offense: "Us",
  homeScore: 0,
  awayScore: 0,
  down: 3,
  distance: 7,
  yardsToGoal: 60,
  yardsGained: 12,
  scoring: false,
  type: "Rush",
  category: "run",
  turnover: false,
  touchdown: false,
  text: null,
  explanation: [],
  explosive: true,
  winChance: null,
  players: [],
};

describe("play labels", () => {
  it("formats known values and leaves missing ones out", () => {
    expect([periodName(4), periodName(6), clock(65), clock(null)]).toEqual([
      "Q4",
      "OT2",
      "1:05",
      "",
    ]);
    expect(downAndDistance(play)).toBe("3rd & 7");
    expect(downAndDistance({ ...play, yardsToGoal: 5 })).toBe("3rd & goal");
    expect(downAndDistance({ ...play, down: null })).toBe("");
    expect([ballSpot(75), ballSpot(50), ballSpot(10), ballSpot(null)]).toEqual([
      "own 25",
      "midfield",
      "opponent's 10",
      "not available",
    ]);
  });
});

describe("statusLabel", () => {
  it("marks overtime only for finished games", () => {
    expect([statusLabel("final", 4), statusLabel("final", 6), statusLabel("scheduled", 0)]).toEqual(
      ["Final", "Final / OT", "Not played yet"],
    );
  });
});

describe("badges", () => {
  it("labels only what the play records", () => {
    expect(badges(play).map((b) => b.text)).toEqual(["BIG PLAY", "+12 yards"]);
    expect(badges({ ...play, explosive: false, yardsGained: -1 })).toEqual([
      { text: "-1 yard", kind: "loss" },
    ]);
    expect(badges({ ...play, explosive: false, yardsGained: null })).toEqual([]);
  });
});

describe("fieldMarks", () => {
  it("draws our team moving right and the opponent moving left", () => {
    expect(fieldMarks(play, "Us")).toEqual({ direction: 1, start: 40, toGain: 47, end: 52 });
    expect(fieldMarks(play, "Them")).toEqual({ direction: -1, start: 60, toGain: 53, end: 48 });
  });
  it("draws no movement or position it does not have", () => {
    expect(fieldMarks({ ...play, yardsGained: null }, "Us")?.end).toBeNull();
    expect(fieldMarks({ ...play, turnover: true }, "Us")?.end).toBeNull();
    expect(fieldMarks({ ...play, yardsToGoal: null }, "Us")).toBeNull();
    expect(fieldMarks({ ...play, yardsGained: 500 }, "Us")?.end).toBe(100);
  });
});

describe("filters and routes", () => {
  it("filters plays", () => {
    expect(playFilters.explosive(play)).toBe(true);
    expect(playFilters.scoring(play)).toBe(false);
  });
  it("reads game and glossary routes", () => {
    expect(parseRoute("#/game/42/box")).toEqual({ page: "game", id: 42, tab: "box" });
    expect(parseRoute("#/game/abc")).toEqual({ page: "atlas" });
    expect(parseRoute("#/glossary/down")).toEqual({ page: "glossary", term: "down" });
  });
});

describe("play list choices", () => {
  const base = {
    id: "1",
    driveId: "d",
    driveNumber: 1,
    period: 5,
    clockSeconds: null,
    offense: "Us",
    homeScore: 0,
    awayScore: 0,
    down: 4,
    distance: 2,
    yardsToGoal: 68,
    yardsGained: 1,
    scoring: false,
    type: "Rush",
    category: "run",
    turnover: false,
    touchdown: false,
    text: "Sample run",
    explanation: [],
    explosive: false,
    winChance: null,
    players: [],
  };
  it("labels the spot from our point of view", () => {
    expect(spotLabel(base, "Us")).toBe("US 32");
    expect(spotLabel({ ...base, offense: "Them" }, "Us")).toBe("OPP 32");
    expect(spotLabel({ ...base, yardsToGoal: 41 }, "Us")).toBe("OPP 41");
    expect(spotLabel({ ...base, yardsToGoal: null }, "Us")).toBe("");
  });
  it("combines filters and search", () => {
    const want = { ...noCriteria, quarter: "ot", side: "us", down: "4", search: "SAMPLE" } as const;
    expect(matches(base, want, "Us")).toBe(true);
    expect(matches(base, { ...want, side: "them" }, "Us")).toBe(false);
    expect(matches(base, { ...noCriteria, quarter: "4" }, "Us")).toBe(false);
  });
  it("marks a failed fourth down and traces the drive", () => {
    expect(badges(base).map((badge) => badge.text)).toContain("4TH DOWN STOPPED");
    expect(drivePath([base, { ...base, id: "2" }], 1, "Us")).toEqual([{ from: 32, to: 33 }]);
  });
});
