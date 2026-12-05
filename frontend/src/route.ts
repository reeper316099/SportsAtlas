export const guideTabs = ["learn", "field", "penalties", "watch", "quiz", "cheat"] as const;
export type GuideTab = (typeof guideTabs)[number];
export const gameTabs = ["plays", "drives", "chance", "box", "key"] as const;
export type GameTab = (typeof gameTabs)[number];

/** Which screen is showing. */
export type Route =
  | { page: "atlas" }
  | { page: "guide"; sport: string; tab: GuideTab }
  | { page: "glossary"; term?: string }
  | { page: "game"; id: number; tab: GameTab }
  | { page: "schedule" }
  | { page: "about" }
  | { page: "highlights" }
  | { page: "compare" }
  | { page: "players"; name?: string };

/** Undoes percent-encoding; a malformed address is used as it is. */
function decode(value: string): string {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
}

/** Reads the part of the address after "#"; anything unknown goes to the Atlas. */
export function parseRoute(hash: string): Route {
  const [page, sport, tab] = hash.replace(/^#\/?/, "").split("/");
  if (page === "glossary") return sport ? { page, term: sport } : { page };
  if (page === "schedule" || page === "about") return { page };
  if (page === "highlights" || page === "compare") return { page };
  if (page === "players") return sport ? { page, name: decode(sport) } : { page };
  if (page === "game" && /^\d+$/.test(sport ?? "")) {
    return { page, id: Number(sport), tab: gameTabs.find((name) => name === tab) ?? "plays" };
  }
  if (page === "atlas" && sport) {
    return { page: "guide", sport, tab: guideTabs.find((name) => name === tab) ?? "learn" };
  }
  return { page: "atlas" };
}
