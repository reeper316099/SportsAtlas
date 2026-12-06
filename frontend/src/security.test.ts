import { describe, expect, it } from "vitest";
import page from "../index.html?raw";

const sources: Record<string, string> = import.meta.glob(["./**/*.ts", "!./**/*.test.ts"], {
  query: "?raw",
  import: "default",
  eager: true,
});

/** The directives of the page's content security policy, by name. */
function policy(): Map<string, string> {
  const content = /http-equiv="Content-Security-Policy"\s+content="([^"]+)"/.exec(page)?.[1] ?? "";
  return new Map(
    content.split(";").map((part) => {
      const [name = "", ...values] = part.trim().split(" ");
      return [name, values.join(" ")];
    }),
  );
}

describe("content security policy", () => {
  it("only lets the page load its own files", () => {
    const rules = policy();
    expect(rules.get("default-src")).toBe("'self'");
    for (const name of ["object-src", "frame-src", "form-action", "base-uri"]) {
      expect(rules.get(name)).toBe("'none'");
    }
    // Inline styles are the one allowance; scripts get none and no remote host is listed.
    expect(rules.get("style-src")).toBe("'self' 'unsafe-inline'");
    expect(rules.get("img-src")).toBe("'self' data:");
    expect(rules.has("script-src")).toBe(false);
  });
});

describe("frontend source", () => {
  it("has no way to call the network or to run text as HTML or code", () => {
    expect(Object.keys(sources).length).toBeGreaterThan(10);
    const banned =
      /\b(fetch\(|XMLHttpRequest|WebSocket|EventSource|sendBeacon|innerHTML|outerHTML|insertAdjacentHTML|eval\(|new Function)/;
    // The SVG namespace is a name, not an address that gets loaded.
    const address = /https?:\/\/(?!www\.w3\.org\/2000\/svg)/;
    const found = Object.entries(sources).filter(
      ([, text]) => banned.test(text) || address.test(text),
    );
    expect(found.map(([file]) => file)).toEqual([]);
  });
});
