import "../css/tokens.css";
import "../css/app.css";
import { api } from "./bridge";
import { icon } from "./icons";
import { h, popup } from "./dom";
import { formatDate } from "./format";
import { parseRoute, type Route } from "./route";
import type { Guide, Info, Schedule } from "./schema";
import { about } from "./views/about";
import { gamePage, stepReplay } from "./views/game";
import { atlas } from "./views/atlas";
import { compare } from "./views/compare";
import { highlights } from "./views/highlights";
import { players } from "./views/players";
import { glossary } from "./views/glossary";
import { guidePage } from "./views/guide";
import { schedule } from "./views/schedule";

interface Data {
  info: Info;
  guides: Guide[];
  season: Schedule;
}

/** Small settings kept on this computer; storage can be unavailable, which is not fatal. */
function remember(key: string, value?: string): string | null {
  try {
    if (value !== undefined) localStorage.setItem(key, value);
    return localStorage.getItem(key);
  } catch {
    return null;
  }
}

/** Picks the screen for a route. */
function screen(route: Route, data: Data): Node[] {
  switch (route.page) {
    case "atlas":
      return atlas(data.guides);
    case "guide": {
      const guide = data.guides.find((g) => g.sport.id === route.sport);
      return guide ? guidePage(guide, route.tab) : atlas(data.guides);
    }
    case "glossary":
      return glossary(data.guides, route.term);
    case "game":
      return gamePage(route.id, route.tab, data.guides);
    case "schedule":
      return schedule(data.season);
    case "about":
      return about(data.info);
    case "highlights":
      return highlights();
    case "players":
      return players(route.name);
    case "compare":
      return compare(data.season);
  }
}

/** The screens that show the team's data. */
const teamPages = ["schedule", "game", "highlights", "players", "compare"];

/** The footer; Utah screens add where the data came from and how old it is. */
function footerText(route: Route, data: Data): string {
  if (!teamPages.includes(route.page)) return data.info.disclaimer;
  const source = data.info.demo
    ? "Made-up demo data, not from any real source."
    : "Data provided by CollegeFootballData.com.";
  return `${data.info.disclaimer} ${source} Data last refreshed ${formatDate(`${data.season.refreshedAt}T12:00:00`)}.`;
}

/** Switches between dark and light; until the user picks, the operating system decides. */
function toggleTheme(): void {
  const root = document.documentElement;
  const systemLight = window.matchMedia("(prefers-color-scheme: light)").matches;
  const current = root.dataset["theme"] ?? (systemLight ? "light" : "dark");
  const next = current === "light" ? "dark" : "light";
  root.dataset["theme"] = next;
  remember("theme", next);
}

/** Lists the keyboard shortcuts. */
function shortcuts(): void {
  popup(
    "Keyboard shortcuts",
    h("p", {}, "/ searches the glossary."),
    h("p", {}, "Left and right arrows step through a game."),
    h("p", {}, "? shows this."),
  );
}

/** Loads everything once, draws the shell, then redraws the middle when the address changes. */
async function start(root: HTMLElement): Promise<void> {
  const [info, guides, season] = await Promise.all([api.info(), api.guides(), api.schedule()]);
  const data: Data = { info, guides, season };
  document.title = info.name;

  const button = (label: string, action: () => void) => {
    const element = h("button", { type: "button" }, label);
    element.addEventListener("click", action);
    return element;
  };
  const header = h(
    "header",
    {},
    button("☰ Menu", () => {
      remember("collapsed", String(root.classList.toggle("collapsed")));
    }),
    h("h1", {}, info.name),
    button("Theme", toggleTheme),
    button("Shortcuts (?)", shortcuts),
  );
  const links = [
    { href: "#/atlas", page: "atlas", label: "Atlas" },
    { href: "#/glossary", page: "glossary", label: "Glossary" },
    { href: "#/schedule", page: "schedule", label: "Schedule" },
    { href: "#/highlights", page: "highlights", label: "Highlights" },
    { href: "#/players", page: "players", label: "Players" },
    { href: "#/compare", page: "compare", label: "Compare" },
    { href: "#/about", page: "about", label: "About" },
  ].map(({ href, page, label }) => ({
    page,
    element: h(
      "a",
      { href, title: label, "aria-label": label },
      icon(page),
      h("span", { class: "label" }, label),
    ),
  }));
  const main = h("main", { tabindex: "-1" });
  const footer = h("footer");
  root.replaceChildren(
    header,
    h(
      "nav",
      { "aria-label": "Sections" },
      ...links.flatMap((link) =>
        link.page === "schedule"
          ? [
              h("p", { class: "nav-heading" }, info.demo ? "Team (demo)" : "Utah football"),
              link.element,
            ]
          : [link.element],
      ),
    ),
    main,
    footer,
  );
  root.classList.toggle("collapsed", remember("collapsed") === "true");

  const draw = () => {
    const route = parseRoute(location.hash);
    const section =
      route.page === "guide" ? "atlas" : route.page === "game" ? "schedule" : route.page;
    for (const link of links) {
      if (link.page === section) link.element.setAttribute("aria-current", "page");
      else link.element.removeAttribute("aria-current");
    }
    const banner =
      teamPages.includes(route.page) && info.demo
        ? [h("p", { class: "banner" }, "DEMO DATA: these teams and games are made up.")]
        : [];
    main.replaceChildren(...banner, ...screen(route, data));
    main.scrollTop = 0;
    // A short fade between screens; it is skipped when the system asks for less motion.
    if (!window.matchMedia("(prefers-reduced-motion: reduce)").matches) {
      main.animate(
        [
          { opacity: 0, translate: "0 8px" },
          { opacity: 1, translate: "0 0" },
        ],
        { duration: 220, easing: "ease-out" },
      );
    }
    footer.textContent = footerText(route, data);
    remember("view", location.hash);
  };

  window.addEventListener("hashchange", draw);
  window.addEventListener("keydown", (event) => {
    const typing = event.target instanceof HTMLInputElement && event.target.type !== "radio";
    if (typing || event.ctrlKey || event.metaKey || event.altKey) return;
    if (event.key === "ArrowLeft" || event.key === "ArrowRight") {
      // Arrows keep their normal job inside lists, radio buttons and sliders.
      const control =
        event.target instanceof HTMLInputElement || event.target instanceof HTMLSelectElement;
      if (!control && stepReplay(event.key === "ArrowLeft" ? -1 : 1)) event.preventDefault();
    } else if (event.key === "/") {
      event.preventDefault();
      if (location.hash !== "#/glossary") {
        location.hash = "#/glossary";
        window.addEventListener("hashchange", () => document.getElementById("search")?.focus(), {
          once: true,
        });
      } else document.getElementById("search")?.focus();
    } else if (event.key === "?") shortcuts();
  });

  const last = remember("view");
  if (!location.hash && last) history.replaceState(null, "", last);
  draw();
}

const theme = remember("theme");
if (theme === "dark" || theme === "light") document.documentElement.dataset["theme"] = theme;

const root = document.getElementById("app");
if (root) {
  start(root).catch((error: unknown) => {
    root.replaceChildren(h("p", { class: "state error" }, "Could not start the app."));
    console.error(error);
  });
}
