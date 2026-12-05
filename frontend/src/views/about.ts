import { h } from "../dom";
import type { Info } from "../schema";

const limitations = [
  "Covers University of Utah football for one season only. The other content is general sport guides.",
  "No live scores. Data is built into the app and only changes with a new version.",
  "Missing information is shown as not available; it is never estimated.",
  "Play-by-play from a data provider can disagree with official box scores. Official school records win.",
  "The guide covers college rules; professional and high school rules differ.",
];

/** About and limitations. */
export function about(info: Info): Node[] {
  return [
    h("h2", {}, `About ${info.name}`),
    h("p", {}, info.disclaimer),
    h("p", {}, "Data provided by CollegeFootballData.com."),
    ...(info.demo
      ? [h("p", { class: "banner" }, "This build contains made-up demo data, not real games.")]
      : []),
    h("p", {}, "Code is MIT licensed. Guide text and diagrams are CC BY 4.0."),
    h("h2", {}, "Limitations"),
    h("ul", {}, ...limitations.map((item) => h("li", {}, item))),
  ];
}
