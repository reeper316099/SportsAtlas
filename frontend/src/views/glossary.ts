import { api } from "../bridge";
import { h } from "../dom";
import type { Guide, Term } from "../schema";

/** Searchable glossary across all guides. */
export function glossary(guides: Guide[], termId?: string): Node[] {
  const input = h("input", {
    type: "search",
    id: "search",
    "aria-label": "Search the glossary",
    placeholder: "Search terms",
  });
  const results = h("div", { "aria-live": "polite" });
  const sportName = (id: string) => guides.find((g) => g.sport.id === id)?.sport.name ?? id;

  const show = (items: { sport: string; term: Term }[]) => {
    results.replaceChildren(
      ...(items.length === 0
        ? [h("p", { class: "state" }, "No terms match.")]
        : items.map(({ sport, term }) =>
            h(
              "div",
              { class: "card" },
              h("h3", {}, term.term),
              h("p", {}, term.definition),
              h("p", { class: "muted" }, `${sportName(sport)} · Example: ${term.example}`),
            ),
          )),
    );
  };
  const everything = guides
    .flatMap((g) => g.terms.map((term) => ({ sport: g.sport.id, term })))
    .sort((a, b) => a.term.term.localeCompare(b.term.term));
  const picked = everything.filter((item) => item.term.id === termId);
  show(picked.length > 0 ? picked : everything);
  input.value = picked[0]?.term.term ?? "";

  let latest = 0;
  input.addEventListener("input", () => {
    const request = ++latest; // ignore answers that arrive after a newer keystroke
    if (input.value.trim() === "") {
      show(everything);
      return;
    }
    api
      .search(input.value)
      .then((hits) => {
        if (request === latest) show(hits);
      })
      .catch((error: unknown) => {
        results.replaceChildren(h("p", { class: "error" }, "Search failed."));
        console.error(error);
      });
  });
  return [h("h2", {}, "Glossary"), input, results];
}
