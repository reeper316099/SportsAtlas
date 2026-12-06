import { h, showTerm } from "../dom";
import {
  badges,
  clock,
  downAndDistance,
  drivePath,
  matches,
  noCriteria,
  periodName,
  spotLabel,
  type Criteria,
  type PlayFilter,
} from "../football";
import type { GameData, Play, Term } from "../schema";
import { playText } from "./mentions";
import { playBoard } from "./scoreboard";
import { describeSpot, stadium } from "./stadium";

/** Which play is selected in each game, kept while the app is open. */
export const selected = new Map<number, number>();

/** A play another screen asked to open, by game id. */
export const wanted = new Map<number, string>();

export interface Replay {
  nodes: Node[];
  step: (by: number) => void;
}

const filterLabels: Record<PlayFilter, string> = {
  all: "All plays",
  scoring: "Scoring plays",
  turnovers: "Turnovers",
  explosive: "Explosive plays (run 10+, pass 20+)",
};

/** The drop-downs above the play list: which choice each sets, and its options. */
const choices: [keyof Criteria, string, [string, string][]][] = [
  ["quick", "Filter plays", Object.entries(filterLabels)],
  [
    "quarter",
    "Quarter",
    [
      ["", "Any quarter"],
      ["1", "Q1"],
      ["2", "Q2"],
      ["3", "Q3"],
      ["4", "Q4"],
      ["ot", "Overtime"],
    ],
  ],
  [
    "side",
    "Offense or defense",
    [
      ["", "Both sides"],
      ["us", "Our offense"],
      ["them", "Our defense"],
    ],
  ],
  [
    "type",
    "Play type",
    [
      ["", "Any type"],
      ["run", "Runs"],
      ["pass", "Passes"],
      ["special", "Special teams"],
      ["penalty", "Penalties"],
    ],
  ],
  [
    "down",
    "Down",
    [
      ["", "Any down"],
      ["3", "3rd down"],
      ["4", "4th down"],
    ],
  ],
];

const speeds = { Slow: 0.65, Normal: 1, Fast: 1.8 }; // animation rate

const chips = (play: Play) =>
  badges(play).map((badge) => h("span", { class: `badge ${badge.kind}` }, badge.text));

function isNewcomer(): boolean {
  try {
    return localStorage.getItem("newbie") !== "false";
  } catch {
    return true;
  }
}

/** The field, the step controls and the play list. */
export function replay(game: GameData, terms: Term[]): Replay {
  const id = game.summary.id;
  const scoreboard = h("div");
  const field = stadium(game.team, game.summary.opponent);
  const caption = h("p", { class: "caption" });
  const details = h("div", { "aria-live": "polite" });
  const counter = h("span", { class: "counter" });
  const scrub = h("input", {
    type: "range",
    min: "0",
    max: String(game.plays.length - 1),
    class: "scrub",
    "aria-label": "Choose a play",
  });
  const speed = h("select", { "aria-label": "Replay speed" });
  for (const [label, wait] of Object.entries(speeds)) {
    speed.append(h("option", { value: String(wait) }, label));
  }
  speed.value = String(speeds.Normal);
  const rows: HTMLButtonElement[] = [];
  const asked = game.plays.findIndex((play) => play.id === wanted.get(id));
  wanted.delete(id);
  let index = asked >= 0 ? asked : Math.min(selected.get(id) ?? 0, game.plays.length - 1);
  let timer = 0;
  let playing = false;

  const newbie = h("input", { type: "checkbox" });
  newbie.checked = isNewcomer();

  const when = (play: Play) =>
    [
      periodName(play.period),
      clock(play.clockSeconds),
      downAndDistance(play),
      spotLabel(play, game.team),
    ]
      .filter(Boolean)
      .join(" · ");

  const explain = (play: Play) => {
    if (!newbie.checked) return [];
    if (play.explanation.length === 0) {
      return [h("p", { class: "muted" }, "No plain-language explanation for this entry.")];
    }
    return play.explanation.map((sentence) => {
      const buttons = sentence.terms.flatMap((termId) => {
        const term = terms.find((t) => t.id === termId);
        if (!term) return [];
        const button = h("button", { type: "button", class: "term" }, term.term);
        button.addEventListener("click", () => {
          showTerm(term);
        });
        return [" ", button];
      });
      return h("p", { class: "explain" }, sentence.text, ...buttons);
    });
  };

  const list = h("div", { class: "plays" });
  // Scrolls only the play list; scrollIntoView would move the whole page away from the field.
  const keepVisible = (row?: HTMLElement) => {
    if (!row) return;
    const top = row.offsetTop - list.offsetTop;
    const bottom = top + row.offsetHeight;
    if (top < list.scrollTop) list.scrollTop = top;
    else if (bottom > list.scrollTop + list.clientHeight)
      list.scrollTop = bottom - list.clientHeight;
  };

  const show = (next: number, animate = true) => {
    const play = game.plays[next];
    if (!play) return;
    window.clearTimeout(timer);
    rows[index]?.removeAttribute("aria-current");
    index = next;
    selected.set(id, index);
    rows[index]?.setAttribute("aria-current", "true");
    keepVisible(rows[index]);
    scrub.value = String(index);
    counter.textContent = `Play ${String(index + 1)} of ${String(game.plays.length)}`;
    scoreboard.replaceChildren(playBoard(game, play));
    caption.textContent = describeSpot(play, game.team);
    field.show(
      play,
      drivePath(game.plays, index, game.team),
      Number(speed.value),
      animate,
      playing ? advance : undefined,
    );
    details.replaceChildren(
      h("p", { class: "badges" }, ...chips(play)),
      h("p", { class: "call" }, ...playText(play)),
      ...explain(play),
    );
  };

  const stop = () => {
    window.clearTimeout(timer);
    playing = false;
    playButton.textContent = "▶ Play";
  };
  // Called when an animation ends during playback.
  const advance = () => {
    if (!playing) return;
    // Stop on the last play, or when the user has left this screen.
    if (!field.element.isConnected || index >= game.plays.length - 1) stop();
    else {
      timer = window.setTimeout(() => {
        if (field.element.isConnected) show(index + 1);
        else stop();
      }, 250);
    }
  };
  const control = (label: string, action: () => void) => {
    const button = h("button", { type: "button" }, label);
    button.addEventListener("click", action);
    return button;
  };
  const playButton = control("▶ Play", () => {
    if (playing) {
      stop();
      return;
    }
    playing = true;
    playButton.textContent = "❚❚ Pause";
    show(index);
  });
  playButton.classList.add("primary");
  scrub.addEventListener("input", () => {
    stop();
    show(Number(scrub.value), false); // dragging should be instant
  });
  scrub.addEventListener("change", () => {
    show(Number(scrub.value));
  });
  const step = (by: number) => {
    stop();
    show(Math.min(game.plays.length - 1, Math.max(0, index + by)));
  };

  newbie.addEventListener("change", () => {
    try {
      localStorage.setItem("newbie", String(newbie.checked));
    } catch {
      // Not remembering the choice is harmless.
    }
    show(index, false);
  });

  let drive = "";
  const groups: { heading: HTMLElement; members: number[] }[] = [];
  game.plays.forEach((play, i) => {
    if (play.driveId !== drive) {
      drive = play.driveId;
      const info = game.drives.find((d) => d.id === play.driveId);
      const summary = info
        ? [
            info.result || "result not available",
            info.plays === null
              ? ""
              : `${String(info.plays)} ${Math.abs(info.plays) === 1 ? "play" : "plays"}`,
            info.yards === null
              ? ""
              : `${String(info.yards)} ${Math.abs(info.yards) === 1 ? "yard" : "yards"}`,
            clock(info.elapsedSeconds),
            game.drivePointsOk ? `${String(info.points)} points` : "",
          ]
        : [];
      const heading = h(
        "h4",
        {},
        `Drive ${String(play.driveNumber)}: ${play.offense}`,
        h("span", { class: "muted" }, summary.filter(Boolean).join(" · ")),
      );
      groups.push({ heading, members: [] });
      list.append(heading);
    }
    groups.at(-1)?.members.push(i);
    const row = h(
      "button",
      { type: "button", class: "play" },
      h("span", { class: "when" }, when(play)),
      ...chips(play),
      h("span", {}, play.text ?? play.type),
    );
    row.addEventListener("click", () => {
      stop();
      show(i);
    });
    rows.push(row);
    list.append(row);
  });

  const empty = h("p", { class: "state" }, "No plays match.");
  empty.hidden = true;
  const found = h("span", { class: "counter", "aria-live": "polite" });
  const search = h("input", {
    type: "search",
    placeholder: "Search this game",
    "aria-label": "Search this game",
  });
  const selects = choices.map(([key, label, options]) => {
    const select = h("select", { "aria-label": label });
    for (const [value, text] of options) select.append(h("option", { value }, text));
    return [key, select] as const;
  });
  const apply = () => {
    // Each select only offers values that Criteria allows, so the fields can be copied across.
    const want: Criteria = { ...noCriteria, search: search.value };
    for (const [key, select] of selects) Object.assign(want, { [key]: select.value });
    game.plays.forEach((play, i) => {
      const row = rows[i];
      if (row) row.hidden = !matches(play, want, game.team);
    });
    for (const group of groups) {
      group.heading.hidden = group.members.every((i) => rows[i]?.hidden);
    }
    const count = rows.filter((row) => !row.hidden).length;
    found.textContent = `${String(count)} of ${String(rows.length)} plays listed`;
    empty.hidden = count > 0;
  };
  for (const [, select] of selects) select.addEventListener("change", apply);
  search.addEventListener("input", apply);

  const scores = game.plays.flatMap((play, i) => {
    if (!play.scoring) return [];
    const button = h(
      "button",
      { type: "button", class: "score-step" },
      h("span", {}, `${periodName(play.period)} ${clock(play.clockSeconds)}`),
      h("strong", {}, `${String(play.awayScore)}–${String(play.homeScore)}`),
      h("span", {}, play.offense),
    );
    button.addEventListener("click", () => {
      stop();
      show(i);
    });
    return [button];
  });
  const timeline = scores.length
    ? [
        h(
          "div",
          { class: "timeline", "aria-label": "Scoring plays" },
          h("p", { class: "muted" }, `Scoring plays (${game.away.team}–${game.home.team})`),
          ...scores,
        ),
      ]
    : [];

  show(index);
  // On first draw the list is not on the page yet, so position it once it is.
  window.requestAnimationFrame(() => {
    keepVisible(rows[index]);
  });
  return {
    step,
    nodes: [
      h("p", { class: "controls" }, h("label", {}, newbie, " New to football?")),
      ...timeline,
      h(
        "div",
        { class: "arena" },
        scoreboard,
        field.element,
        h(
          "div",
          { class: "controls transport" },
          control("◀ Previous", () => {
            step(-1);
          }),
          playButton,
          control("Next ▶", () => {
            step(1);
          }),
          control("↻ Again", () => {
            stop();
            show(index);
          }),
          scrub,
          counter,
          speed,
        ),
        caption,
      ),
      h("div", { class: "card" }, details),
      h("p", { class: "controls" }, ...selects.map(([, select]) => select), search, found),
      empty,
      list,
    ],
  };
}
