import type { ComponentType } from "react";

export type PropValue = number | string | boolean;
export type PropValues = Record<string, PropValue>;

interface PropBase {
  /** Key in the values object the playground and the preview share. */
  key: string;
  /** Field name on the Go Props struct. A test checks it exists there. */
  goField: string;
  label: string;
  description: string;
}

export interface NumberProp extends PropBase {
  kind: "number";
  /** Go type of the field. A test checks it matches the Props struct. */
  goType: "float32" | "float64";
  default: number;
  /** The valid range: what the Go Normalize clamps to. A test checks it. */
  range: [min: number, max: number];
  /** What the playground slider offers (may be narrower than range). */
  slider: { min: number; max: number; step: number };
  /** Shown in the props table next to the description. */
  note?: string;
}

export interface ColorProp extends PropBase {
  kind: "color";
  default: string;
  /** An optional colour can be unset: "" means "derive it", and the playground offers an auto switch. */
  optional?: boolean;
  swatches?: { label: string; value: string }[];
}

export interface BooleanProp extends PropBase {
  kind: "boolean";
  default: boolean;
}

export interface TextProp extends PropBase {
  kind: "text";
  default: string;
  /** When set, the playground offers a select with these values and Normalize falls back to the default for anything else. */
  options?: string[];
  placeholder?: string;
}

export type PropDef = NumberProp | ColorProp | BooleanProp | TextProp;

export interface PreviewProps {
  /** Already normalized: every value is inside its range. */
  values: PropValues;
}

export interface UsageSection {
  title: string;
  description?: string;
  code: string;
}

export interface ComponentDef {
  /** Kebab-case. Also the route (/components/<slug>), the example directory (examples/<slug>) and the WebAssembly demo directory. */
  slug: string;
  title: string;
  summary: string;
  /** The Go package name, as used at a call site: `nebula` in nebula.Orb. */
  goPackage: string;
  /** The Go package's directory under the module root. */
  goDir: string;
  /** The Go function that builds the component: `Orb` in nebula.Orb. */
  goFunc: string;
  /** The reacticx component this is ported from. */
  origin: { name: string; url: string };
  props: PropDef[];
  /** Values the playground starts from, over the defaults (so the preview is big enough to look at). */
  playgroundValues?: PropValues;
  /** Values the gallery card and hero use. */
  thumbnailValues?: PropValues;
  /** A browser rendering of the component (WebGL, canvas, ...) for the docs. */
  Preview: ComponentType<PreviewProps>;
  usage: UsageSection[];
  notes: { title: string; body: string }[];
}
