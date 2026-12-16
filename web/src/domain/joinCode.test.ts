import { describe, expect, it } from "vitest";

import { codeFrom } from "./joinCode";

describe("codeFrom", () => {
  it.each([
    ["k7m2p", "k7m2p"],
    ["  K7M2P ", "k7m2p"],
    ["k7 m2p", "k7m2p"],
    ["https://example.org/k7m2p", "k7m2p"],
    ["example.org/k7m2p/", "k7m2p"],
    ["   ", ""],
  ])("turns %j into %j", (typed, code) => {
    expect(codeFrom(typed)).toBe(code);
  });
});
