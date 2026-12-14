import { describe, expect, it } from "vitest";
import { parseClamps, parseDefaults, parseProps } from "./goSource";

// The drift tests read the Go source with these parsers. If a parser silently
// read nothing, a check would pass for the wrong reason, so pin them here.
const SRC = `package xconf

type Props struct {
	Size   float32 // width and height in DIPs
	Color  string  // base colour
	Speed  float64 // speed
	Paused bool    // freezes the animation
}

func Defaults() Props {
	return Props{
		Size:  200,
		Color: "#1a73f2",
		Speed: 1.5,
	}
}

func Normalize(p Props) Props {
	p.Speed = clamp(p.Speed, 0, 10)
	p.Turbulence = kit.Clamp(p.Turbulence, -1, 3)
	return p
}
`;

describe("goSource parsers", () => {
  it("reads the Props fields and their Go types", () => {
    expect(parseProps(SRC)).toEqual([
      { name: "Size", type: "float32" },
      { name: "Color", type: "string" },
      { name: "Speed", type: "float64" },
      { name: "Paused", type: "bool" },
    ]);
  });
  it("reads the literal defaults, and leaves out what Defaults() does not set", () => {
    expect(parseDefaults(SRC)).toEqual({ Size: 200, Color: "#1a73f2", Speed: 1.5 });
  });
  it("reads clamps written as clamp(...) and as kit.Clamp(...)", () => {
    expect(parseClamps(SRC)).toEqual({ Speed: [0, 10], Turbulence: [-1, 3] });
  });
  it("reads the real nebula source", async () => {
    const { findConfSource } = await import("./goSource");
    const src = findConfSource("nebula") ?? "";
    expect(parseProps(src).length).toBeGreaterThan(5);
    expect(Object.keys(parseClamps(src)).length).toBeGreaterThan(3);
    expect(Object.keys(parseDefaults(src)).length).toBeGreaterThan(3);
  });
});
