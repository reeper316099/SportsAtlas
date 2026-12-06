import { api } from "../bridge";
import { h, rich } from "../dom";
import { guideTabs, type GuideTab } from "../route";
import type { Guide } from "../schema";
import { quiz } from "./quiz";

const labels: Record<GuideTab, string> = {
  learn: "How it works",
  field: "Field and positions",
  penalties: "Rules and fouls",
  watch: "How to watch",
  quiz: "Quiz",
  cheat: "Cheat sheet",
};

/** The button that saves the cheat sheet as a web page, which a browser can print to PDF. */
function exporter(sportId: string): Node[] {
  const status = h("span", { class: "muted", "aria-live": "polite" });
  const button = h("button", { type: "button" }, "Save as a web page");
  button.addEventListener("click", () => {
    status.textContent = "";
    api
      .exportCheatSheet(sportId)
      .then((path) => {
        status.textContent = path ? `Saved to ${path}. Open it and print to make a PDF.` : "";
      })
      .catch((error: unknown) => {
        status.textContent = "Could not save the cheat sheet.";
        console.error(error);
      });
  });
  return [h("p", { class: "controls" }, button, status)];
}

/** Draws the body of one tab. */
function body(guide: Guide, tab: GuideTab): Node[] {
  const { sport, terms } = guide;
  const text = (value: string) => rich(value, terms);
  const card = (title: string, ...children: Node[]) =>
    h("div", { class: "card" }, h("h3", {}, title), ...children);
  const para = (value: string) => h("p", {}, ...text(value));
  switch (tab) {
    case "learn":
      return [
        card(sport.goal.title, para(sport.goal.text)),
        ...sport.howItWorks.map((topic) => card(topic.title, para(topic.text))),
        h("h2", {}, "Scoring"),
        ...sport.scoring.map((score) =>
          card(`${score.name}: ${String(score.points)}`, para(score.how)),
        ),
      ];
    case "field": {
      // Shown as an image so nothing inside the drawing can ever run.
      const picture = h("img", {
        class: "diagram",
        alt: `Diagram of the playing area. ${sport.fieldOrCourt.description.replace(/\[\[[^\]|]*\|?|\]\]/g, "")}`,
        src: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(guide.diagram)}`,
      });
      return [
        ...(guide.diagram ? [picture] : []),
        para(sport.fieldOrCourt.description),
        h("h2", {}, "Positions"),
        ...sport.positions.map((p) => card(p.name, para(p.job), para(p.where))),
      ];
    }
    case "penalties":
      return [
        ...sport.keyRules.map((rule) => card(rule.title, para(rule.text))),
        h("h2", {}, "Common penalties and violations"),
        ...sport.commonPenaltiesOrViolations.map((p) =>
          card(p.name, para(p.what), para(p.consequence)),
        ),
      ];
    case "watch":
      return [
        h("ol", {}, ...sport.howToWatch.map((tip) => h("li", {}, ...text(tip)))),
        ...sport.funFacts.map((fact) => card(fact.title, para(fact.text))),
      ];
    case "quiz":
      return quiz(guide);
    case "cheat":
      return [
        ...exporter(sport.id),
        h(
          "div",
          { class: "cheat" },
          ...sport.cheatSheet.map((block) =>
            card(
              block.heading,
              h("ul", {}, ...block.lines.map((line) => h("li", {}, ...text(line)))),
            ),
          ),
        ),
      ];
  }
}

/** One sport guide with its tabs and the sources it was checked against. */
export function guidePage(guide: Guide, tab: GuideTab): Node[] {
  const { sport } = guide;
  return [
    h("h2", {}, sport.name),
    h("p", { class: "muted" }, `${sport.levelCovered} Last checked ${sport.lastVerified}.`),
    h(
      "div",
      { class: "tabs" },
      ...guideTabs.map((name) =>
        h(
          "a",
          {
            href: `#/atlas/${sport.id}/${name}`,
            ...(name === tab ? { "aria-current": "page" } : {}),
          },
          labels[name],
        ),
      ),
    ),
    ...body(guide, tab),
    h(
      "details",
      {},
      h("summary", {}, "Sources"),
      // Addresses are plain text on purpose: the app never opens the network.
      ...sport.sources.map((s) => h("p", {}, `${s.title} (accessed ${s.accessed}): ${s.url}`)),
    ),
  ];
}
