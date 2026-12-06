import { h } from "../dom";
import { splitMentions } from "../text";

export const playerHref = (name: string) => `#/players/${encodeURIComponent(name)}`;

export const playerLink = (name: string, text = name) =>
  h("a", { href: playerHref(name), class: "term" }, text);

/** Play text with each of our players' names linking to their page. */
export function playText(play: {
  text: string | null;
  players: { name: string; match: string }[];
}): (Node | string)[] {
  if (play.text === null) return ["Description not available."];
  return splitMentions(play.text, play.players).map((part) =>
    part.name === undefined ? part.text : playerLink(part.name, part.text),
  );
}
