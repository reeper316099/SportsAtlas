export const guideTabs = ["learn", "field", "penalties", "watch", "quiz", "cheat"] as const;
export type GuideTab = (typeof guideTabs)[number];

/** Which screen is showing. */
export type Route =
  | { page: "atlas" }
  | { page: "guide"; sport: string; tab: GuideTab }
  | { page: "glossary" }
  | { page: "schedule" }
  | { page: "about" };

/** Reads the part of the address after "#"; anything unknown goes to the Atlas. */
export function parseRoute(hash: string): Route {
  const [page, sport, tab] = hash.replace(/^#\/?/, "").split("/");
  if (page === "glossary" || page === "schedule" || page === "about") return { page };
  if (page === "atlas" && sport) {
    return { page: "guide", sport, tab: guideTabs.find((name) => name === tab) ?? "learn" };
  }
  return { page: "atlas" };
}
