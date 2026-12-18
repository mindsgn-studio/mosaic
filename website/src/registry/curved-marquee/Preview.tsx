import { useEffect, useRef } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// A browser port of the Go component's maths: the same quadratic Bezier,
// spacing, copies, offset wrap and glyph placement. Keep the constants in
// step with curvedmarquee/curvedmarqueeconf/curvedmarqueeconf.go and
// curvedmarquee.go.

const W = 620;
const H = 390;
const VIEW_W = 1040;
const VIEW_H = 190;
const PATH_START_X = -100;
const PATH_END_X = 1140;
const PATH_CONTROL_X = 500;
const PATH_Y = 50;

type RGB = [number, number, number];
type Sample = { dist: number; x: number; y: number; angle: number };
type State = { offset: number };

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

function normalizeText(s: string): string {
  return s.replace(/\s+$/u, "") + "\u00A0";
}

function utf16Len(s: string): number {
  let n = 0;
  for (const ch of s) n += ch.codePointAt(0)! > 0xffff ? 2 : 1;
  return n;
}

function spacing(text: string, fontSize: number): number {
  return utf16Len(text) * 2 * (fontSize * 2);
}

function copies(text: string, fontSize: number, wanted: number): number {
  const sp = spacing(text, fontSize);
  const need = sp > 0 ? Math.ceil(1800 / sp) + 2 : 1;
  return Math.max(Math.round(wanted), need, 1);
}

function advanceOffset(offset: number, speed: number, dt: number, sp: number, direction: string): number {
  if (sp <= 0) return 0;
  const distance = speed * dt;
  offset += direction === "right" ? distance : -distance;
  offset = offset % sp;
  if (offset > 0) offset -= sp;
  return offset;
}

function pathPoint(curve: number, t: number): [number, number] {
  const mt = 1 - t;
  const cy = PATH_Y + curve;
  return [
    mt * mt * PATH_START_X + 2 * mt * t * PATH_CONTROL_X + t * t * PATH_END_X,
    mt * mt * PATH_Y + 2 * mt * t * cy + t * t * PATH_Y,
  ];
}

function tangentAngle(curve: number, t: number): number {
  const cy = PATH_Y + curve;
  const dx = 2 * (1 - t) * (PATH_CONTROL_X - PATH_START_X) + 2 * t * (PATH_END_X - PATH_CONTROL_X);
  const dy = 2 * (1 - t) * (cy - PATH_Y) + 2 * t * (PATH_Y - cy);
  return (Math.atan2(dy, dx) * 180) / Math.PI;
}

function buildPath(curve: number): { samples: Sample[]; total: number } {
  const n = 256;
  const samples: Sample[] = [];
  let [px, py] = pathPoint(curve, 0);
  samples.push({ dist: 0, x: px, y: py, angle: tangentAngle(curve, 0) });
  let dist = 0;
  for (let i = 1; i <= n; i++) {
    const t = i / n;
    const [x, y] = pathPoint(curve, t);
    dist += Math.hypot(x - px, y - py);
    samples.push({ dist, x, y, angle: tangentAngle(curve, t) });
    px = x;
    py = y;
  }
  return { samples, total: dist };
}

function at(path: { samples: Sample[]; total: number }, d: number): [number, number, number] {
  const { samples, total } = path;
  if (samples.length === 0) return [0, 0, 0];
  if (d <= 0) return [samples[0]!.x, samples[0]!.y, samples[0]!.angle];
  if (d >= total) {
    const s = samples[samples.length - 1]!;
    return [s.x, s.y, s.angle];
  }
  let lo = 0;
  let hi = samples.length - 1;
  while (lo < hi) {
    const mid = (lo + hi) >> 1;
    if (samples[mid]!.dist < d) lo = mid + 1;
    else hi = mid;
  }
  const a = samples[Math.max(lo - 1, 0)]!;
  const b = samples[lo]!;
  const span = b.dist - a.dist;
  if (span <= 0) return [b.x, b.y, b.angle];
  const f = (d - a.dist) / span;
  return [a.x + (b.x - a.x) * f, a.y + (b.y - a.y) * f, a.angle + (b.angle - a.angle) * f];
}

function rgba(c: RGB, a = 1): string {
  return `rgba(${Math.round(c[0] * 255)},${Math.round(c[1] * 255)},${Math.round(c[2] * 255)},${clamp(a, 0, 1)})`;
}

function draw(ctx: CanvasRenderingContext2D, canvas: HTMLCanvasElement, values: PreviewProps["values"], st: State, reduce: boolean): void {
  const dpr = window.devicePixelRatio || 1;
  if (canvas.width !== Math.round(W * dpr) || canvas.height !== Math.round(H * dpr)) {
    canvas.width = Math.round(W * dpr);
    canvas.height = Math.round(H * dpr);
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, W, H);

  const text = normalizeText(String(values.text ?? ""));
  const fontSize = num(values.fontSize, 100);
  const sp = spacing(text, fontSize);
  if (sp <= 0) return;
  const curve = num(values.curve, -500);
  const path = buildPath(curve);
  const nCopies = copies(text, fontSize, num(values.copies, 50));
  const color = parseHex(String(values.textColor ?? "")) ?? [1, 1, 1];
  const offset = reduce ? 0 : st.offset;

  ctx.font = `400 ${fontSize}px system-ui, sans-serif`;
  ctx.textAlign = "center";
  ctx.textBaseline = "alphabetic";
  ctx.fillStyle = rgba(color);

  const chars = Array.from(text);
  const widths = chars.map((ch) => ctx.measureText(ch).width);
  const textWidth = widths.reduce((a, b) => a + b, 0);
  if (textWidth <= 0) return;

  const scale = Math.min(W / VIEW_W, H / VIEW_H);
  const ox = (W - VIEW_W * scale) / 2;
  const oy = (H - VIEW_H * scale) / 2;

  ctx.save();
  ctx.translate(ox, oy);
  ctx.scale(scale, scale);
  for (let k = 0; k < nCopies; k++) {
    const base = offset + k * textWidth;
    if (base > path.total || base + textWidth < 0) continue;
    let x = 0;
    for (let i = 0; i < chars.length; i++) {
      const advance = widths[i]!;
      const d = base + x + advance / 2;
      if (d >= 0 && d <= path.total) {
        const [px, py, angle] = at(path, d);
        ctx.save();
        ctx.translate(px, py);
        ctx.rotate((angle * Math.PI) / 180);
        ctx.fillText(chars[i]!, 0, 0);
        ctx.restore();
      }
      x += advance;
    }
  }
  ctx.restore();
}

export function CurvedMarqueePreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const state = useRef<State>({ offset: 0 });
  const wakeRef = useRef<() => void>(() => {});

  useEffect(() => {
    const el = canvas.current;
    if (!el) return;
    const ctx = el.getContext("2d");
    if (!ctx) return;

    let raf = 0;
    let last = performance.now();

    const frame = (now: number) => {
      raf = 0;
      const dt = clamp((now - last) / 1000, 0, 0.1);
      last = now;
      const v = valuesRef.current;
      const st = state.current;
      const reduceNow = reduceRef.current;
      const paused = Boolean(v.paused);
      if (!paused && !reduceNow) {
        const text = normalizeText(String(v.text ?? ""));
        const sp = spacing(text, num(v.fontSize, 100));
        st.offset = advanceOffset(st.offset, num(v.speed, 500), dt, sp, String(v.direction ?? "left"));
      }
      draw(ctx, el, v, st, reduceNow);
      if (!paused && !reduceNow) raf = requestAnimationFrame(frame);
    };

    const wake = () => {
      if (raf) return;
      last = performance.now();
      raf = requestAnimationFrame(frame);
    };
    wakeRef.current = wake;
    wake();

    return () => {
      if (raf) cancelAnimationFrame(raf);
      wakeRef.current = () => {};
    };
  }, []);

  useEffect(() => {
    wakeRef.current();
  }, [values, reduce]);

  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Curved Marquee"
      data-testid="curved-marquee-canvas"
      style={{ width: W, maxWidth: "100%", height: H, display: "block" }}
    />
  );
}
