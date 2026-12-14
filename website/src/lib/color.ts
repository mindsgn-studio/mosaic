export type RGB = [number, number, number];

/** Reads "#rgb", "#rrggbb" or "#rrggbbaa" (alpha ignored); null if invalid. Same rules as the Go orbconf.ParseHex. */
export function parseHex(input: string): RGB | null {
  let h = input.trim().replace(/^#/, "");
  if (h.length === 3) h = h[0]! + h[0]! + h[1]! + h[1]! + h[2]! + h[2]!;
  else if (h.length === 8) h = h.slice(0, 6);
  if (!/^[0-9a-fA-F]{6}$/.test(h)) return null;
  return [0, 2, 4].map((i) => parseInt(h.slice(i, i + 2), 16) / 255) as RGB;
}

/** Blends a toward b by t (0 gives a, 1 gives b). */
export function mix(a: RGB, b: RGB, t: number): RGB {
  return a.map((v, i) => v + (b[i]! - v) * t) as RGB;
}

/** The highlight the Go side derives when HighlightColor is empty: the base lightened toward white. */
export function deriveHighlight(base: RGB): RGB {
  return mix(base, [1, 1, 1], 0.62);
}
