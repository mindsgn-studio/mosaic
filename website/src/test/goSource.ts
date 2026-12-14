// Reads facts out of the Go source, so the docs can't drift from it. Only
// used by tests (it needs the filesystem).
import { existsSync, readdirSync, readFileSync, statSync } from "node:fs";
import { join } from "node:path";
import { fileURLToPath } from "node:url";

/** The repository root: website/src/test/ is three levels down. */
export const repoRoot = fileURLToPath(new URL("../../../", import.meta.url));

export const exists = (...parts: string[]): boolean => existsSync(join(repoRoot, ...parts));

export interface GoField { name: string; type: string }

/** The `<goDir>/<x>conf/` package with a Props struct, which every component has (see the port-component skill). */
export function findConfSource(goDir: string): string | null {
  const dir = join(repoRoot, goDir);
  if (!existsSync(dir)) return null;
  for (const entry of readdirSync(dir)) {
    const sub = join(dir, entry);
    if (!entry.endsWith("conf") || !statSync(sub).isDirectory()) continue;
    for (const file of readdirSync(sub)) {
      if (file.endsWith(".go") && !file.endsWith("_test.go")) {
        const src = readFileSync(join(sub, file), "utf8");
        if (/type Props struct \{/.test(src)) return src;
      }
    }
  }
  return null;
}

export function parseProps(src: string): GoField[] {
  const body = /type Props struct \{\n([\s\S]*?)\n\}/.exec(src)?.[1] ?? "";
  const fields: GoField[] = [];
  for (const line of body.split("\n")) {
    const m = /^\s+([A-Z]\w*)\s+(\w+)/.exec(line);
    if (m) fields.push({ name: m[1]!, type: m[2]! });
  }
  return fields;
}

/** The literal values in `func Defaults() Props { return Props{ ... } }`. Fields it leaves out are zero. */
export function parseDefaults(src: string): Record<string, string | number | boolean> {
  const body = /func Defaults\(\) Props \{\s*return Props\{\n([\s\S]*?)\n\t\}\n\}/.exec(src)?.[1] ?? "";
  const out: Record<string, string | number | boolean> = {};
  for (const m of body.matchAll(/^\s+([A-Z]\w*):\s*("[^"]*"|-?[\d.]+|true|false),/gm)) {
    const raw = m[2]!;
    out[m[1]!] = raw.startsWith('"') ? raw.slice(1, -1) : raw === "true" ? true : raw === "false" ? false : Number(raw);
  }
  return out;
}

/** The ranges Normalize clamps to: `p.Speed = clamp(p.Speed, 0, 10)`. */
export function parseClamps(src: string): Record<string, [number, number]> {
  const out: Record<string, [number, number]> = {};
  for (const m of src.matchAll(/p\.(\w+) = (?:kit\.)?[Cc]lamp\(p\.\1, (-?[\d.]+), (-?[\d.]+)\)/g)) {
    out[m[1]!] = [Number(m[2]), Number(m[3])];
  }
  return out;
}
