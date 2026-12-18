import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, expect, it } from "vitest";
import type { ComponentDef } from "./types";
import { components } from ".";
import { exists, repoRoot, findConfSource, parseClamps, parseDefaults, parseProps } from "../test/goSource";
import { defaultValues, normalizeValues } from "../lib/props";
import { MODULE_PATH } from "./site";

// The registry is the website's single list of components, and these tests
// keep it honest: every entry is complete, matches the Go source it documents,
// and has the example the WebAssembly tab builds.

describe("registry", () => {
  it("has at least one component", () => expect(components.length).toBeGreaterThan(0));

  it("has unique, kebab-case slugs", () => {
    const slugs = components.map((c) => c.slug);
    expect(new Set(slugs).size).toBe(slugs.length);
    for (const s of slugs) expect(s).toMatch(/^[a-z0-9]+(-[a-z0-9]+)*$/);
  });

  it("matches the module path used in go.mod", () => {
    expect(readFileSync(join(repoRoot, "go.mod"), "utf8")).toContain(`module ${MODULE_PATH}`);
  });
});

describe.each(components.map((c): [string, ComponentDef] => [c.slug, c]))("component %s", (_slug, def) => {
  it("is fully described", () => {
    for (const field of [def.title, def.summary, def.goPackage, def.goDir, def.goFunc, def.origin.name, def.origin.url]) {
      expect(field.trim().length).toBeGreaterThan(0);
    }
    expect(def.origin.url).toMatch(/^https:\/\//);
    expect(def.props.length).toBeGreaterThan(0);
    expect(typeof def.Preview).toBe("function");
  });

  it("has unique prop keys and Go field names", () => {
    expect(new Set(def.props.map((p) => p.key)).size).toBe(def.props.length);
    expect(new Set(def.props.map((p) => p.goField)).size).toBe(def.props.length);
  });

  it("has defaults inside their ranges and sliders inside their ranges", () => {
    for (const p of def.props) {
      if (p.kind !== "number") continue;
      expect(p.default).toBeGreaterThanOrEqual(p.range[0]);
      expect(p.default).toBeLessThanOrEqual(p.range[1]);
      expect(p.slider.min).toBeGreaterThanOrEqual(p.range[0]);
      expect(p.slider.max).toBeLessThanOrEqual(p.range[1]);
      expect(p.slider.step).toBeGreaterThan(0);
    }
  });

  it("keeps the defaults, the playground values and the thumbnail values valid", () => {
    const d = defaultValues(def);
    expect(normalizeValues(def, d)).toEqual(d);
    for (const extra of [def.playgroundValues, def.thumbnailValues]) {
      const v = { ...d, ...extra };
      expect(normalizeValues(def, v)).toEqual(v);
    }
  });

  it("shows only snippets that use its own package", () => {
    for (const u of def.usage) expect(u.code).toContain(`${def.goPackage}.`);
  });

  it("has a Go package, a runnable example and a conf package", () => {
    expect(exists(def.goDir)).toBe(true);
    expect(exists("examples", def.slug, "main.go")).toBe(true);
    expect(findConfSource(def.goDir)).not.toBeNull();
  });

  describe("against the Go Props", () => {
    const src = findConfSource(def.goDir) ?? "";
    const fields = parseProps(src);
    const defaults = parseDefaults(src);
    const clamps = parseClamps(src);

    it("documents every Go field and no field the Go does not have", () => {
      expect(def.props.map((p) => p.goField).sort()).toEqual(fields.map((f) => f.name).sort());
    });

    it("has the same Go types", () => {
      for (const p of def.props) {
        const want = p.kind === "number" ? p.goType : p.kind === "color" || p.kind === "text" ? "string" : "bool";
        expect(fields.find((f) => f.name === p.goField)?.type).toBe(want);
      }
    });

    it("has the same defaults (a field Defaults() leaves out is zero)", () => {
      for (const p of def.props) {
        const zero = p.kind === "number" ? 0 : p.kind === "color" || p.kind === "text" ? "" : false;
        expect(defaults[p.goField] ?? zero, p.goField).toBe(p.default);
      }
    });

    it("has the same ranges where Normalize clamps", () => {
      for (const p of def.props) {
        const clamp = clamps[p.goField];
        if (p.kind === "number" && clamp) expect(p.range, p.goField).toEqual(clamp);
      }
    });
  });
});
