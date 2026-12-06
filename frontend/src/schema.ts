import { z } from "zod";

// Shapes of what Go returns, checked at runtime because TypeScript types vanish when built.

/** Go sends an empty list as null; treat both the same. */
function list<T extends z.ZodType>(item: T) {
  return z
    .array(item)
    .nullable()
    .transform((value) => value ?? []);
}

const ref = z.object({ source: z.string(), where: z.string() });
const topic = z.object({ title: z.string(), text: z.string(), refs: list(ref) });
const term = z.object({
  id: z.string(),
  term: z.string(),
  definition: z.string(),
  example: z.string(),
  aliases: list(z.string()),
});
const sport = z.object({
  id: z.string(),
  name: z.string(),
  tagline: z.string(),
  levelCovered: z.string(),
  lastVerified: z.string(),
  sources: list(
    z.object({ id: z.string(), title: z.string(), url: z.string(), accessed: z.string() }),
  ),
  goal: topic,
  howItWorks: list(topic),
  scoring: list(
    z.object({ name: z.string(), points: z.number(), how: z.string(), refs: list(ref) }),
  ),
  fieldOrCourt: z.object({ description: z.string(), diagramId: z.string(), refs: list(ref) }),
  positions: list(z.object({ name: z.string(), job: z.string(), where: z.string() })),
  keyRules: list(topic),
  commonPenaltiesOrViolations: list(
    z.object({ name: z.string(), what: z.string(), consequence: z.string(), refs: list(ref) }),
  ),
  howToWatch: list(z.string()),
  quiz: list(
    z.object({
      prompt: z.string(),
      choices: list(z.string()),
      answer: z.number(),
      explanation: z.string(),
    }),
  ),
  cheatSheet: list(z.object({ heading: z.string(), lines: list(z.string()) })),
  funFacts: list(topic),
});

export const infoSchema = z.object({
  name: z.string().min(1),
  disclaimer: z.string().min(1),
  demo: z.boolean(),
});
export const guidesSchema = list(z.object({ sport, terms: list(term), diagram: z.string() }));
const row = z.object({
  id: z.number(),
  week: z.number(),
  seasonType: z.string(),
  date: z.string(),
  site: z.enum(["home", "away", "neutral"]),
  opponent: z.string(),
  venue: z.string().nullable(),
  conferenceGame: z.boolean(),
  status: z.enum(["final", "scheduled", "in_progress", "cancelled"]),
  teamPoints: z.number().nullable(),
  opponentPoints: z.number().nullable(),
  result: z.enum(["W", "L", "T", ""]),
  // Only schedule rows carry a poll.
  poll: z
    .object({
      name: z.string(),
      week: z.number(),
      team: z.number().nullable(),
      opponent: z.number().nullable(),
    })
    .nullable(),
});
export const scheduleSchema = z.object({
  demo: z.boolean(),
  team: z.string(),
  season: z.number(),
  refreshedAt: z.string(),
  wins: z.number(),
  losses: z.number(),
  ties: z.number(),
  games: list(row),
  totals: z.object({
    conferenceWins: z.number(),
    conferenceLosses: z.number(),
    pointsFor: z.number(),
    pointsAgainst: z.number(),
    games: z.number(),
    streak: z.string(),
  }),
});
const num = z.number().nullable();
const play = z.object({
  id: z.string(),
  driveId: z.string(),
  driveNumber: z.number(),
  period: z.number(),
  clockSeconds: num,
  offense: z.string(),
  homeScore: z.number(),
  awayScore: z.number(),
  down: num,
  distance: num,
  yardsToGoal: num,
  yardsGained: num,
  scoring: z.boolean(),
  type: z.string(),
  category: z.string(),
  turnover: z.boolean(),
  touchdown: z.boolean(),
  text: z.string().nullable(),
  explanation: list(z.object({ text: z.string(), terms: list(z.string()) })),
  explosive: z.boolean(),
  winChance: num,
  players: list(z.object({ name: z.string(), match: z.string() })),
});
const side = z.object({ team: z.string(), points: num, lineScores: list(z.number()) });
export const gameSchema = z.object({
  team: z.string(),
  summary: row,
  home: side,
  away: side,
  record: z.object({ wins: z.number(), losses: z.number(), ties: z.number() }),
  plays: list(play),
  drives: list(
    z.object({
      id: z.string(),
      number: z.number(),
      offense: z.string(),
      startPeriod: z.number(),
      startClockSeconds: num,
      startYardsToGoal: num,
      plays: num,
      endYardsToGoal: num,
      yards: num,
      elapsedSeconds: num,
      result: z.string(),
      points: z.number(),
    }),
  ),
  drivePointsOk: z.boolean(),
  teamStats: z.record(z.string(), z.record(z.string(), z.string())).nullable(),
  playerStats: list(
    z.object({
      team: z.string(),
      name: z.string(),
      category: z.string(),
      statType: z.string(),
      value: z.string(),
    }),
  ),
  swings: list(z.object({ playId: z.string(), before: z.number(), after: z.number() })),
  mismatches: list(
    z.object({ team: z.string(), stat: z.string(), box: z.number(), plays: z.number() }),
  ),
  orderProblems: z.number(),
});

export const cardsSchema = list(
  z.object({
    id: z.string(),
    title: z.string(),
    value: z.string(),
    sample: z.string(),
    meaning: z.string(),
    steps: list(z.string()),
    plays: list(z.object({ label: z.string(), gameId: z.number(), playId: z.string() })),
  }),
);
const statLine = z.object({ category: z.string(), statType: z.string(), value: z.string() });
export const playersSchema = list(
  z.object({
    name: z.string(),
    jersey: num,
    position: z.string().nullable(),
    season: list(statLine),
    games: list(z.object({ gameId: z.number(), opponent: z.string(), lines: list(statLine) })),
    plays: list(
      z.object({
        gameId: z.number(),
        opponent: z.string(),
        playId: z.string(),
        period: z.number(),
        clockSeconds: num,
        text: z.string(),
      }),
    ),
  }),
);

export const savedPathSchema = z.string();
export const hitsSchema = list(z.object({ sport: z.string(), term }));
export const quizResultSchema = z.object({
  score: z.number(),
  results: list(z.object({ correct: z.boolean(), answer: z.number(), explanation: z.string() })),
});

export type Info = z.infer<typeof infoSchema>;
export type Guide = z.infer<typeof guidesSchema>[number];
export type Term = z.infer<typeof term>;
export type Schedule = z.infer<typeof scheduleSchema>;
export type Card = z.infer<typeof cardsSchema>[number];
export type Player = z.infer<typeof playersSchema>[number];
export type StatLine = z.infer<typeof statLine>;
export type GameData = z.infer<typeof gameSchema>;
export type Play = GameData["plays"][number];
export type Game = Schedule["games"][number];
