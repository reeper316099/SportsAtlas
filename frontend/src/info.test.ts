import { describe, expect, it } from "vitest";
import { parseInfo } from "./info";

describe("parseInfo", () => {
  it("accepts a complete payload", () => {
    expect(parseInfo({ name: "A", disclaimer: "B" })).toEqual({ name: "A", disclaimer: "B" });
  });
  it("rejects a missing field", () => {
    expect(() => parseInfo({ name: "A" })).toThrow();
  });
});
