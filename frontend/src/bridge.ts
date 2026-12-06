import {
  cardsSchema,
  gameSchema,
  playersSchema,
  guidesSchema,
  hitsSchema,
  infoSchema,
  quizResultSchema,
  savedPathSchema,
  scheduleSchema,
} from "./schema";

/** The Go methods Wails injects into the page. */
interface GoApp {
  Info: () => Promise<unknown>;
  Guides: () => Promise<unknown>;
  Schedule: () => Promise<unknown>;
  Game: (id: number) => Promise<unknown>;
  Highlights: () => Promise<unknown>;
  Players: () => Promise<unknown>;
  ExportCheatSheet: (sport: string) => Promise<unknown>;
  Search: (query: string) => Promise<unknown>;
  Grade: (sport: string, chosen: number[]) => Promise<unknown>;
}

declare global {
  interface Window {
    /** Absent when the page is opened without the desktop app. */
    go?: { main?: { App?: GoApp } };
  }
}

/** Returns the Go methods or explains why there are none. */
function go(): GoApp {
  const app = window.go?.main?.App;
  if (!app) throw new Error("not running inside the desktop app");
  return app;
}

export const api = {
  info: async () => infoSchema.parse(await go().Info()),
  guides: async () => guidesSchema.parse(await go().Guides()),
  schedule: async () => scheduleSchema.parse(await go().Schedule()),
  game: async (id: number) => gameSchema.parse(await go().Game(id)),
  highlights: async () => cardsSchema.parse(await go().Highlights()),
  players: async () => playersSchema.parse(await go().Players()),
  exportCheatSheet: async (sport: string) =>
    savedPathSchema.parse(await go().ExportCheatSheet(sport)),
  search: async (query: string) => hitsSchema.parse(await go().Search(query)),
  grade: async (sport: string, chosen: number[]) =>
    quizResultSchema.parse(await go().Grade(sport, chosen)),
};
