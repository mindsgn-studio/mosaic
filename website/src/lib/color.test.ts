import { describe, expect, it } from "vitest";
import { deriveHighlight, mix, parseHex } from "./color";

// These cases mirror nebula/orbconf/orbconf_test.go: the Go and the preview
// must read colours the same way.
describe("parseHex", () => {
  it("reads #rrggbb, #rgb and #rrggbbaa", () => {
    expect(parseHex("#000000")).toEqual([0, 0, 0]);
    expect(parseHex("#ffffff")).toEqual([1, 1, 1]);
    expect(parseHex("#fff")).toEqual([1, 1, 1]);
    expect(parseHex("1a73f2")).toEqual([26 / 255, 115 / 255, 242 / 255]);
    expect(parseHex("#1a73f2cc")).toEqual([26 / 255, 115 / 255, 242 / 255]);
  });
  it("rejects anything else", () => {
    for (const bad of ["#12", "#gggggg", "", "#12345"]) expect(parseHex(bad)).toBeNull();
  });
});

describe("mix and deriveHighlight", () => {
  it("blends linearly", () => {
    expect(mix([0, 0, 0], [1, 1, 1], 0.5)).toEqual([0.5, 0.5, 0.5]);
  });
  it("never darkens the base", () => {
    const base = parseHex("#1a73f2")!;
    const hl = deriveHighlight(base);
    hl.forEach((c, i) => expect(c).toBeGreaterThanOrEqual(base[i]!));
  });
});
