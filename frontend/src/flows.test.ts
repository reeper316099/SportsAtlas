// @vitest-environment happy-dom
// Click-through tests of the real screens. The Go side is replaced by a "test double": a
// stand-in with made-up answers, placed where Wails would inject the real methods.
import { beforeAll, describe, expect, it, vi } from "vitest";
import type { GameData, Guide, Player, Schedule } from "./schema";

const row: GameData["summary"] = {
  id: 1,
  week: 1,
  seasonType: "regular",
  date: "2099-09-01T20:00:00Z",
  site: "home",
  opponent: "Sample Tech",
  venue: null,
  conferenceGame: false,
  status: "final",
  teamPoints: 7,
  opponentPoints: 0,
  result: "W",
  poll: null,
};

const schedule: Schedule = {
  demo: true,
  team: "Example State",
  season: 2099,
  refreshedAt: "2099-12-01",
  wins: 1,
  losses: 0,
  ties: 0,
  games: [row],
  totals: {
    conferenceWins: 0,
    conferenceLosses: 0,
    pointsFor: 7,
    pointsAgainst: 0,
    games: 1,
    streak: "W1",
  },
};

const text = "Avery Demo run for 5 yds";
const game: GameData = {
  team: "Example State",
  summary: row,
  home: { team: "Example State", points: 7, lineScores: [] },
  away: { team: "Sample Tech", points: 0, lineScores: [] },
  record: { wins: 1, losses: 0, ties: 0 },
  plays: [
    {
      id: "p1",
      driveId: "d1",
      driveNumber: 1,
      period: 1,
      clockSeconds: 600,
      offense: "Example State",
      homeScore: 0,
      awayScore: 0,
      down: 1,
      distance: 10,
      yardsToGoal: 60,
      yardsGained: 5,
      scoring: false,
      type: "Rush",
      category: "run",
      turnover: false,
      touchdown: false,
      text,
      explanation: [],
      explosive: false,
      winChance: null,
      players: [{ name: "Avery Demo", match: "Avery Demo" }],
    },
  ],
  drives: [],
  drivePointsOk: false,
  teamStats: null,
  playerStats: [],
  swings: [],
  mismatches: [],
  orderProblems: 0,
};

const player = (name: string, jersey: number, position: string): Player => ({
  name,
  jersey,
  position,
  season: [],
  games: [],
  plays:
    name === "Avery Demo"
      ? [{ gameId: 1, opponent: "Sample Tech", playId: "p1", period: 1, clockSeconds: 600, text }]
      : [],
});

const term = { id: "snap", term: "Snap", definition: "Starts a play.", example: "On the snap." };
const topic = { title: "Goal", text: "Score points.", refs: [] };
const guide = {
  sport: {
    id: "football",
    name: "American Football",
    tagline: "Made up for tests.",
    levelCovered: "test",
    lastVerified: "2099-01-01",
    sources: [],
    goal: topic,
    howItWorks: [],
    scoring: [],
    fieldOrCourt: { description: "A field.", diagramId: "x", refs: [] },
    positions: [],
    keyRules: [],
    commonPenaltiesOrViolations: [],
    howToWatch: [],
    quiz: [{ prompt: "Pick two.", choices: ["One", "Two"], answer: 1, explanation: "Two." }],
    cheatSheet: [],
    funFacts: [],
  },
  terms: [{ ...term, aliases: [] }],
  diagram: "",
} satisfies Guide;

const double = {
  Info: vi.fn(() =>
    Promise.resolve({ name: "SportsAtlas", disclaimer: "Unofficial.", demo: true }),
  ),
  Guides: vi.fn(() => Promise.resolve([guide])),
  Schedule: vi.fn(() => Promise.resolve(schedule)),
  Game: vi.fn((id: number) =>
    id === 1 ? Promise.resolve(game) : Promise.reject(new Error("unknown game")),
  ),
  Highlights: vi.fn(() => Promise.resolve([])),
  Players: vi.fn(() =>
    Promise.resolve([player("Avery Demo", 2, "QB"), player("Kit Fixture", 44, "LB")]),
  ),
  ExportCheatSheet: vi.fn(() => Promise.resolve("")),
  Search: vi.fn<(query: string) => Promise<never[]>>(() => Promise.resolve([])),
  Grade: vi.fn<(sport: string, chosen: number[]) => Promise<unknown>>(() =>
    Promise.resolve({ score: 1, results: [{ correct: true, answer: 1, explanation: "Two." }] }),
  ),
};

/** Waits for something to appear on screen and returns it. */
const find = <T extends Element>(selector: string, containing = "") =>
  vi.waitFor(() => {
    const found = [...document.querySelectorAll<T>(selector)].find((element) =>
      element.textContent.includes(containing),
    );
    if (!found) throw new Error(`no ${selector} with "${containing}"`);
    return found;
  });

const open = (hash: string) => {
  location.hash = hash;
};

beforeAll(async () => {
  window.go = { main: { App: double } };
  document.body.innerHTML = '<div id="app"></div>';
  await import("./main");
  await find("nav a", "Players");
});

describe("screen flows", () => {
  it("goes from the schedule into a game", async () => {
    open("#/schedule");
    (await find<HTMLAnchorElement>("a.game", "Sample Tech")).click();
    await find("button.play", text);
    expect(double.Game).toHaveBeenCalledWith(1);
    expect(document.querySelector(".banner")?.textContent).toContain("DEMO DATA");
  });

  it("searches players, opens one, jumps to a play and follows the name back", async () => {
    open("#/players");
    const search = await find<HTMLInputElement>('input[aria-label="Search players"]');
    search.value = "#44";
    search.dispatchEvent(new Event("input"));
    expect([...document.querySelectorAll(".player strong")].map((e) => e.textContent)).toEqual([
      "Kit Fixture",
    ]);
    search.value = "";
    search.dispatchEvent(new Event("input"));
    (await find<HTMLAnchorElement>("a.player", "Avery Demo")).click();
    (await find<HTMLButtonElement>("button.moment", text)).click();
    (await find<HTMLAnchorElement>("p.call a", "Avery Demo")).click();
    await find(".player-head h2", "Avery Demo");
  });

  it("sends quiz choices to Go and shows the score", async () => {
    open("#/atlas/football/quiz");
    const second = await find<HTMLLabelElement>("label", "Two");
    second.querySelector("input")?.click();
    (await find<HTMLButtonElement>("button", "Check answers")).click();
    await find('p[role="status"]', "Score: 1 of 1");
    expect(double.Grade).toHaveBeenCalledWith("football", [1]);
  });

  it("says so when nothing matches a glossary search", async () => {
    open("#/glossary");
    const search = await find<HTMLInputElement>("#search");
    search.value = "zzz";
    search.dispatchEvent(new Event("input"));
    await find("p.state", "No terms match.");
    expect(double.Search).toHaveBeenCalledWith("zzz");
  });

  it("shows an error, not a blank screen, when Go fails", async () => {
    vi.spyOn(console, "error").mockImplementation(() => undefined);
    open("#/game/999");
    await find("p.error", "Could not load this game.");
  });
});
