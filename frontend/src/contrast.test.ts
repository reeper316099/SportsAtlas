import { describe, expect, it } from "vitest";
import css from "../css/tokens.css?raw";

/** Relative brightness of a #rrggbb color, as defined by WCAG. */
function luminance(hex: string): number {
  const [r = 0, g = 0, b = 0] = [1, 3, 5].map((start) => {
    const value = Number.parseInt(hex.slice(start, start + 2), 16) / 255;
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  });
  return 0.2126 * r + 0.7152 * g + 0.0722 * b;
}

describe("theme contrast", () => {
  const blocks = css
    .split(/^\s*color-scheme: /m)
    .slice(1)
    .map(
      (block) =>
        new Map([...block.matchAll(/--([a-z0-9-]+): (#[0-9a-f]{6});/g)].map((m) => [m[1], m[2]])),
    );

  it("has dark, system-light and chosen-light blocks", () => {
    expect(blocks).toHaveLength(3);
    expect(blocks[1]).toEqual(blocks[2]);
  });

  it("keeps every text color at 4.5:1 or better on every background", () => {
    const failures: string[] = [];
    for (const tokens of blocks) {
      for (const fg of [
        "text",
        "text-muted",
        "primary-text",
        "accent",
        "success",
        "warning",
        "danger",
      ]) {
        for (const bg of ["bg", "surface", "surface-2"]) {
          const [low = 0, high = 0] = [tokens.get(fg), tokens.get(bg)]
            .map((color) => luminance(color ?? ""))
            .sort((a, b) => a - b);
          const ratio = (high + 0.05) / (low + 0.05);
          if (!(ratio >= 4.5)) failures.push(`${fg} on ${bg}: ${ratio.toFixed(2)}`);
        }
      }
    }
    expect(failures).toEqual([]);
  });
});
