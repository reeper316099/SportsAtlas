import { api } from "../bridge";
import { h } from "../dom";
import { clock, periodName } from "../football";
import {
  filterPlayers,
  leaders,
  positionName,
  statNumber,
  units,
  unitOf,
  type Filter,
} from "../roster";
import type { Player } from "../schema";
import { s } from "../svg";
import { byCategory, categoryName, statText } from "../stats";
import { later } from "./loading";
import { playerHref, playerLink } from "./mentions";
import { wanted } from "./replay";

/** The list's search and filter choices, kept while the app is open. */
const filter: Filter = { search: "", unit: "", sort: "number" };

const jersey = (player: Player) =>
  h("span", { class: "jersey" }, player.jersey === null ? "–" : String(player.jersey));

const card = (player: Player) =>
  h(
    "a",
    { href: playerHref(player.name), class: "player" },
    jersey(player),
    h(
      "span",
      {},
      h("strong", {}, player.name),
      h("span", { class: "muted" }, positionName(player.position)),
    ),
  );

function leaderCards(all: Player[]): Node[] {
  const found = leaders(all);
  if (found.length === 0) return [];
  return [
    h("h3", {}, "Season leaders"),
    h(
      "div",
      { class: "stat-grid" },
      ...found.map((leader) =>
        h(
          "div",
          { class: "stat" },
          h("span", { class: "muted" }, leader.title),
          h("strong", {}, String(leader.value)),
          ...leader.players.map((player) => playerLink(player.name)),
        ),
      ),
    ),
  ];
}

function listPage(all: Player[]): Node[] {
  const search = h("input", {
    type: "search",
    placeholder: "Name, position or #number",
    "aria-label": "Search players",
  });
  search.value = filter.search;
  const unit = h("select", { "aria-label": "Unit" }, h("option", { value: "" }, "All units"));
  for (const name of units) unit.append(h("option", { value: name }, name));
  unit.value = filter.unit;
  const sort = h(
    "select",
    { "aria-label": "Sort by" },
    h("option", { value: "number" }, "By number"),
    h("option", { value: "name" }, "By name"),
  );
  sort.value = filter.sort;
  const count = h("p", { class: "muted", "aria-live": "polite" });
  const results = h("div");

  const draw = () => {
    const found = filterPlayers(all, filter);
    count.textContent = `${String(found.length)} of ${String(all.length)} players`;
    results.replaceChildren(
      ...units.flatMap((name) => {
        const group = found.filter((player) => unitOf(player.position) === name);
        if (group.length === 0) return [];
        return [h("h3", {}, name), h("div", { class: "roster" }, ...group.map(card))];
      }),
      ...(found.length ? [] : [h("p", { class: "state" }, "No player matches.")]),
    );
  };
  search.addEventListener("input", () => {
    filter.search = search.value;
    draw();
  });
  unit.addEventListener("change", () => {
    filter.unit = units.find((name) => name === unit.value) ?? "";
    draw();
  });
  sort.addEventListener("change", () => {
    filter.sort = sort.value === "name" ? "name" : "number";
    draw();
  });
  draw();
  return [
    h("h2", {}, "Players"),
    h(
      "p",
      { class: "muted" },
      "Everyone with a recorded number or named in a play this season. Not the full roster.",
    ),
    ...leaderCards(all),
    h("h3", {}, "Find a player"),
    h("p", { class: "controls" }, search, unit, sort),
    count,
    results,
  ];
}

/** A bar for each game in which one stat was recorded. */
function trend(player: Player): Node[] {
  const keys = new Map<string, [string, string]>();
  for (const game of player.games) {
    for (const line of game.lines) {
      if (statNumber(game.lines, line.category, line.statType) !== null) {
        keys.set(`${categoryName(line.category)} ${line.statType}`, [line.category, line.statType]);
      }
    }
  }
  const first = keys.keys().next().value;
  if (first === undefined) return [];
  const pick = h("select", { "aria-label": "Statistic to chart" });
  for (const key of keys.keys()) pick.append(h("option", { value: key }, key));
  const chart = h("div", { class: "trend" });
  const draw = () => {
    const [category, statType] = keys.get(pick.value) ?? ["", ""];
    const values = player.games.map((game) => statNumber(game.lines, category, statType));
    const most = Math.max(1, ...values.map((value) => Math.abs(value ?? 0)));
    chart.replaceChildren(
      ...player.games.map((game, i) => {
        const value = values[i] ?? null;
        const width = (Math.max(0, value ?? 0) / most) * 100;
        return h(
          "div",
          { class: "trend-row" },
          h("span", {}, game.opponent),
          s(
            "svg",
            { viewBox: "0 0 100 8", preserveAspectRatio: "none", "aria-hidden": "true" },
            s("rect", { width: String(width), height: "8", class: "trend-bar" }),
          ),
          h("span", {}, value === null ? "–" : String(value)),
        );
      }),
    );
  };
  pick.value = first;
  pick.addEventListener("change", draw);
  draw();
  return [
    h("h3", {}, "Game trend"),
    h("p", { class: "controls" }, pick),
    chart,
    h("p", { class: "muted" }, "– means nothing was recorded for that stat in that game."),
  ];
}

/** The plays whose description names this player, grouped by game. */
function mentioned(player: Player): Node[] {
  const games = new Map<number, Player["plays"]>();
  for (const play of player.plays) {
    games.set(play.gameId, [...(games.get(play.gameId) ?? []), play]);
  }
  return [
    h("h3", {}, `Plays that name this player (${String(player.plays.length)})`),
    h(
      "p",
      { class: "muted" },
      "Found by matching number and name in each play description, so some plays may be missing. A mention can be a tackle, a block or a penalty, not only a good play.",
    ),
    ...[...games.values()].map((plays) => {
      const rows = plays.map((play) => {
        const button = h(
          "button",
          { type: "button", class: "moment" },
          `${periodName(play.period)} ${clock(play.clockSeconds)} · ${play.text}`,
        );
        button.addEventListener("click", () => {
          wanted.set(play.gameId, play.playId);
          location.hash = `#/game/${String(play.gameId)}/plays`;
        });
        return button;
      });
      const summary = `${plays[0]?.opponent ?? ""} (${String(plays.length)})`;
      return h("details", { class: "card" }, h("summary", {}, summary), ...rows);
    }),
  ];
}

function detail(player: Player): Node[] {
  const season = byCategory(player.season).map(([category, lines]) =>
    h(
      "div",
      { class: "card" },
      h("h3", {}, categoryName(category)),
      h(
        "div",
        { class: "stat-grid" },
        ...lines.map((line) =>
          h(
            "div",
            { class: "stat" },
            h("span", { class: "muted" }, line.statType),
            h("strong", {}, line.value),
          ),
        ),
      ),
    ),
  );
  const games = player.games.map((game) =>
    h(
      "tr",
      {},
      h(
        "td",
        {},
        h("a", { href: `#/game/${String(game.gameId)}/box`, class: "term" }, game.opponent),
      ),
      h(
        "td",
        {},
        ...byCategory(game.lines).map(([category, lines]) =>
          h("div", {}, `${categoryName(category)}: ${statText(lines)}`),
        ),
      ),
    ),
  );
  return [
    h(
      "div",
      { class: "player-head" },
      jersey(player),
      h(
        "div",
        {},
        h("h2", {}, player.name),
        h("p", { class: "muted" }, positionName(player.position)),
      ),
    ),
    h("h3", {}, "Season totals"),
    ...(season.length ? season : [h("p", { class: "muted" }, "Season totals are not available.")]),
    ...trend(player),
    h("h3", {}, "Game by game"),
    games.length
      ? h("table", {}, h("tbody", {}, ...games))
      : h("p", { class: "muted" }, "Game numbers are not available."),
    ...mentioned(player),
  ];
}

/** The player list, or one player's page. */
export function players(name?: string): Node[] {
  return [
    later(
      api.players(),
      (all) => {
        const chosen = all.find((player) => player.name === name);
        if (chosen) {
          return [
            h("p", {}, h("a", { href: "#/players", class: "term" }, "← Players")),
            ...detail(chosen),
          ];
        }
        if (all.length === 0) return [h("p", { class: "state" }, "No player numbers available.")];
        return listPage(all);
      },
      "Could not load the players.",
    ),
  ];
}
