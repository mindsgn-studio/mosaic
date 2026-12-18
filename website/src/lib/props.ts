import { parseHex } from "./color";
import type { ComponentDef, PropDef, PropValue, PropValues } from "../registry/types";

/** The defaults of the Go Defaults(). */
export function defaultValues(def: Pick<ComponentDef, "props">): PropValues {
  return Object.fromEntries(def.props.map((p) => [p.key, p.default]));
}

function clamp(v: number, lo: number, hi: number): number {
  if (Number.isNaN(v)) return lo;
  return Math.min(hi, Math.max(lo, v));
}

function normalizeOne(p: PropDef, v: PropValue | undefined): PropValue {
  switch (p.kind) {
    case "number":
      return clamp(Number(v ?? p.default), p.range[0], p.range[1]);
    case "color": {
      const s = typeof v === "string" ? v : p.default;
      if (s === "" && p.optional) return "";
      return parseHex(s) ? s : p.default;
    }
    case "boolean":
      return v === undefined ? p.default : Boolean(v);
    case "text": {
      const s = typeof v === "string" ? v : p.default;
      if (p.options && !p.options.includes(s)) return p.default;
      return s;
    }
  }
}

/** Fills in missing values and clamps the rest, like the Go Normalize. */
export function normalizeValues(def: Pick<ComponentDef, "props">, values: PropValues): PropValues {
  return Object.fromEntries(def.props.map((p) => [p.key, normalizeOne(p, values[p.key])]));
}

/** Whether a value equals the prop's default (colours compare without case). */
export function isDefault(p: PropDef, v: PropValue | undefined): boolean {
  if (v === undefined) return true;
  if (p.kind === "color") return String(v).toLowerCase() === p.default.toLowerCase();
  return v === p.default;
}
