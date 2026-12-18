import { describe, expect, it } from "vitest";
import { formatNumber, goImport, goSnippet } from "./goSnippet";
import { defaultValues } from "./props";
import { nebulaOrb } from "../registry/nebula-orb";
import { animatedText } from "../registry/animated-text";

describe("formatNumber", () => {
  it("drops trailing zeros and float noise", () => {
    expect(formatNumber(2.5)).toBe("2.5");
    expect(formatNumber(1)).toBe("1");
    expect(formatNumber(0.1 + 0.2)).toBe("0.3");
    expect(formatNumber(1.456)).toBe("1.46");
  });
});

describe("goSnippet", () => {
  it("is just the call for the defaults", () => {
    expect(goSnippet(nebulaOrb, defaultValues(nebulaOrb))).toBe("p := nebula.DefaultProps()\nnebula.Orb(p)");
  });
  it("sets only what differs, in the order of the props", () => {
    const v = { ...defaultValues(nebulaOrb), size: 260, color: "#8b5cf6", speed: 2.5, paused: true };
    expect(goSnippet(nebulaOrb, v)).toBe(
      ['p := nebula.DefaultProps()', "p.Size = 260", 'p.Color = "#8b5cf6"', "p.Speed = 2.5", "p.Paused = true", "nebula.Orb(p)"].join("\n"),
    );
  });
  it("sets a highlight colour only once it is not auto", () => {
    expect(goSnippet(nebulaOrb, { ...defaultValues(nebulaOrb), highlightColor: "#ffffff" })).toContain('p.HighlightColor = "#ffffff"');
    expect(goSnippet(nebulaOrb, defaultValues(nebulaOrb))).not.toContain("HighlightColor");
  });
  it("quotes text props as Go string literals", () => {
    const v = { ...defaultValues(animatedText), text: 'Say "hi"\\n' };
    expect(goSnippet(animatedText, v)).toContain('p.Text = "Say \\"hi\\"\\\\n"');
  });
});

describe("goImport", () => {
  it("is the module path plus the package directory", () => {
    expect(goImport(nebulaOrb)).toBe("github.com/mindsgn-studio/mosaic/nebula");
  });
});
