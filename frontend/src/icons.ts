import { s } from "./svg";

// Original line icons drawn on a 24x24 grid.
const paths: Record<string, string> = {
  atlas: "M4 5a2 2 0 0 1 2-2h14v16H6a2 2 0 0 0-2 2zM4 21V5M8 7h8",
  glossary: "M10.5 4a6.5 6.5 0 1 0 0 13a6.5 6.5 0 0 0 0-13M15.5 15.5L21 21",
  schedule: "M4 6h16v15H4zM4 10h16M8 3v5M16 3v5",
  about: "M12 3a9 9 0 1 0 0 18a9 9 0 0 0 0-18M12 11v6M12 7.5v.5",
};

/** A decorative icon; the link's own label names it. */
export function icon(name: string): SVGElement {
  return s(
    "svg",
    { viewBox: "0 0 24 24", "aria-hidden": "true" },
    s("path", { d: paths[name] ?? "" }),
  );
}
