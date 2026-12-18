import { MODULE_PATH } from "../registry/site";
import { isDefault } from "./props";
import type { ComponentDef, PropValues } from "../registry/types";

/** Numbers as Go source: no trailing zeros, no float noise. */
export function formatNumber(n: number): string {
  return String(+n.toFixed(2));
}

/** A string as a Go double-quoted literal. */
export function goString(s: string): string {
  return JSON.stringify(s);
}

/** The Go that builds the component with the given values: only what differs from the defaults is set. */
export function goSnippet(def: ComponentDef, values: PropValues): string {
  const lines = [`p := ${def.goPackage}.DefaultProps()`];
  for (const p of def.props) {
    const v = values[p.key];
    if (v === undefined || isDefault(p, v)) continue;
    if (p.kind === "number") lines.push(`p.${p.goField} = ${formatNumber(Number(v))}`);
    else if (p.kind === "color" || p.kind === "text") lines.push(`p.${p.goField} = ${goString(String(v))}`);
    else lines.push(`p.${p.goField} = ${v ? "true" : "false"}`);
  }
  lines.push(`${def.goPackage}.${def.goFunc}(p)`);
  return lines.join("\n");
}

/** `import "github.com/.../nebula"` for the component. */
export function goImport(def: Pick<ComponentDef, "goDir">): string {
  return `${MODULE_PATH}/${def.goDir}`;
}
