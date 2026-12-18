import { describe, expect, it } from "vitest";
import { defaultValues, isDefault, normalizeValues } from "./props";
import type { PropDef } from "../registry/types";

const props: PropDef[] = [
  { key: "size", goField: "Size", goType: "float32", kind: "number", label: "Size", description: "", default: 200, range: [1, 4096], slider: { min: 80, max: 360, step: 10 } },
  { key: "speed", goField: "Speed", goType: "float64", kind: "number", label: "Speed", description: "", default: 1, range: [0, 10], slider: { min: 0, max: 4, step: 0.05 } },
  { key: "color", goField: "Color", kind: "color", label: "Color", description: "", default: "#1a73f2" },
  { key: "hl", goField: "HighlightColor", kind: "color", optional: true, label: "Highlight", description: "", default: "" },
  { key: "paused", goField: "Paused", kind: "boolean", label: "Paused", description: "", default: false },
  { key: "text", goField: "Text", kind: "text", label: "Text", description: "", default: "Hello" },
  { key: "effect", goField: "Effect", kind: "text", label: "Effect", description: "", default: "speedUp", options: ["speedUp", "slowDown"] },
];
const def = { props };

describe("defaultValues", () => {
  it("is every prop's default", () => {
    expect(defaultValues(def)).toEqual({ size: 200, speed: 1, color: "#1a73f2", hl: "", paused: false, text: "Hello", effect: "speedUp" });
  });
});

describe("normalizeValues", () => {
  it("clamps numbers to their range", () => {
    const v = normalizeValues(def, { speed: 99, size: -5 });
    expect(v.speed).toBe(10);
    expect(v.size).toBe(1);
  });
  it("turns NaN into the lower bound", () => {
    expect(normalizeValues(def, { speed: NaN }).speed).toBe(0);
  });
  it("falls back to the default for a bad colour, and keeps a valid one", () => {
    expect(normalizeValues(def, { color: "nope" }).color).toBe("#1a73f2");
    expect(normalizeValues(def, { color: "#8b5cf6" }).color).toBe("#8b5cf6");
  });
  it("keeps an optional colour unset, and drops a bad one to unset", () => {
    expect(normalizeValues(def, { hl: "" }).hl).toBe("");
    expect(normalizeValues(def, { hl: "bad!" }).hl).toBe("");
  });
  it("keeps text, falls back for a non-string, and enforces options", () => {
    expect(normalizeValues(def, { text: "Hi there" }).text).toBe("Hi there");
    expect(normalizeValues(def, { text: 42 }).text).toBe("Hello");
    expect(normalizeValues(def, { effect: "slowDown" }).effect).toBe("slowDown");
    expect(normalizeValues(def, { effect: "nope" }).effect).toBe("speedUp");
  });
  it("fills in what is missing", () => {
    expect(normalizeValues(def, {})).toEqual(defaultValues(def));
  });
  it("leaves values already in range alone", () => {
    const d = defaultValues(def);
    expect(normalizeValues(def, d)).toEqual(d);
  });
});

describe("isDefault", () => {
  it("compares colours without case", () => {
    expect(isDefault(props[2]!, "#1A73F2")).toBe(true);
    expect(isDefault(props[2]!, "#8b5cf6")).toBe(false);
  });
  it("treats a missing value as the default", () => {
    expect(isDefault(props[1]!, undefined)).toBe(true);
  });
});
