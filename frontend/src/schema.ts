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
export const scheduleSchema = z.object({
  demo: z.boolean(),
  team: z.string(),
  season: z.number(),
  refreshedAt: z.string(),
  wins: z.number(),
  losses: z.number(),
  ties: z.number(),
  games: list(
    z.object({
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
    }),
  ),
});
export const hitsSchema = list(z.object({ sport: z.string(), term }));
export const quizResultSchema = z.object({
  score: z.number(),
  results: list(z.object({ correct: z.boolean(), answer: z.number(), explanation: z.string() })),
});

export type Info = z.infer<typeof infoSchema>;
export type Guide = z.infer<typeof guidesSchema>[number];
export type Term = z.infer<typeof term>;
export type Schedule = z.infer<typeof scheduleSchema>;
export type Game = Schedule["games"][number];
