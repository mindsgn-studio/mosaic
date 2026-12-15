import { useEffect, useRef, type PointerEvent as ReactPointerEvent } from "react";
import type { PreviewProps } from "../types";

// A browser port of the Go component's maths: the same window, scale,
// gridlines, average rule, strip, lens and marks. Keep the constants in step
// with rangelens/rangelensconf/rangelensconf.go and rangelens/draw.go.

const W = 620;
const LENS_H = 52;
const HANDLE = 14;
const GAP = 4;
const AXIS = 22;
const CHART_GAP = 16;
const VALUE_AXIS = 46;

type Point = { x: number; y: number };
type Span = { start: number; end: number };
type Part = "none" | "lower" | "body" | "upper";
type RGB = { r: number; g: number; b: number };

const START = new Date(2025, 0, 1).getTime();
const DAY = 86_400_000;
const N = 365;

const samples: number[] = Array.from({ length: N }, (_, i) => {
  const v = 6400 + 2200 * Math.sin(i * 0.035) + 900 * Math.sin(i * 0.9) + ((i * 137) % 700);
  return Math.max(v, 0);
});
const dates: Date[] = Array.from({ length: N }, (_, i) => new Date(START + i * DAY));
const prefix: number[] = [0];
for (const v of samples) prefix.push(prefix[prefix.length - 1] + v);

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

function hex(s: string): RGB | null {
  let h = s.trim().replace(/^#/, "");
  if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
  if (h.length === 8) h = h.slice(0, 6);
  if (h.length !== 6 || !/^[0-9a-f]{6}$/i.test(h)) return null;
  return { r: parseInt(h.slice(0, 2), 16), g: parseInt(h.slice(2, 4), 16), b: parseInt(h.slice(4, 6), 16) };
}

const css = (c: RGB, a = 1): string => `rgba(${c.r},${c.g},${c.b},${a})`;

function mix(a: RGB, b: RGB, t: number): RGB {
  return { r: a.r + (b.r - a.r) * t, g: a.g + (b.g - a.g) * t, b: a.b + (b.b - a.b) * t };
}

function formatTime(v: number): string {
  if (Math.abs(v) >= 100 || v === Math.trunc(v)) return v.toFixed(0);
  return v.toFixed(1);
}

function thousands(s: string): string {
  const neg = s.startsWith("-");
  if (neg) s = s.slice(1);
  const [intPart, frac] = s.split(".");
  let out = "";
  for (let i = 0; i < intPart.length; i++) {
    if (i > 0 && (intPart.length - i) % 3 === 0) out += ",";
    out += intPart[i];
  }
  if (frac) out += "." + frac;
  return (neg ? "-" : "") + out;
}

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

function dateRange(a: number, b: number): string {
  const da = dates[a], db = dates[b];
  const carries = da.getFullYear() !== db.getFullYear() || db.getFullYear() !== dates[N - 1].getFullYear();
  const fmt = (d: Date) => `${d.getDate()} ${MONTHS[d.getMonth()]}${carries ? ` ${d.getFullYear()}` : ""}`;
  if (a === b) return fmt(da);
  return `${fmt(da)} – ${fmt(db)}`;
}

function scale(peak: number): { top: number; step: number } {
  if (!(peak > 0)) return { top: 1, step: 0 };
  const top = peak * 1.08;
  const magnitude = Math.pow(10, Math.floor(Math.log10(top)));
  for (const m of [0.1, 0.2, 0.5, 1, 2, 5, 10]) {
    const step = m * magnitude;
    if (top / step <= 4) return { top, step };
  }
  return { top, step: magnitude * 10 };
}

function clampSpan(span: Span, min: number): Span {
  const width = Math.min(Math.max(Math.max(span.end - span.start, min), 1), N);
  const start = Math.min(Math.max(span.start, 0), N - width);
  return { start, end: start + width };
}

function windowOf(span: Span, min: number): { lo: number; hi: number } {
  let lo = clamp(Math.round(span.start), 0, N - 1);
  let hi = clamp(Math.round(span.end) - 1, lo, N - 1);
  const width = clamp(min, 1, N);
  if (hi - lo + 1 < width) {
    hi = Math.min(lo + width - 1, N - 1);
    lo = Math.max(hi - width + 1, 0);
  }
  return { lo, hi };
}

const average = (lo: number, hi: number): number => (prefix[hi + 1] - prefix[lo]) / (hi - lo + 1);

function dashed(ctx: CanvasRenderingContext2D, x0: number, y0: number, x1: number, y1: number, dash: number, gap: number): void {
  const len = Math.hypot(x1 - x0, y1 - y0);
  if (!len) return;
  const ux = (x1 - x0) / len, uy = (y1 - y0) / len;
  for (let d = 0; d < len; d += dash + gap) {
    const e = Math.min(d + dash, len);
    ctx.beginPath();
    ctx.moveTo(x0 + ux * d, y0 + uy * d);
    ctx.lineTo(x0 + ux * e, y0 + uy * e);
    ctx.stroke();
  }
}

type State = { span: Span; grab: Part; grabX: number; origin: Span; all: boolean; previous: Span | null };

function draw(canvas: HTMLCanvasElement, values: PreviewProps["values"], st: State, min: number): void {
  const ctx = canvas.getContext("2d");
  if (!ctx) return;
  const dpr = window.devicePixelRatio || 1;
  const numeral = num(values.numeralSize, 32);
  const chartH = num(values.chartHeight, 160);
  const readoutH = 18 + numeral * 1.25 + 18;
  const detailH = chartH + 26;
  const height = readoutH + CHART_GAP + detailH + CHART_GAP + LENS_H + AXIS;

  canvas.width = Math.round(W * dpr);
  canvas.height = Math.round(height * dpr);
  canvas.style.height = `${height}px`;
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, W, height);

  const dark = typeof window !== "undefined" && !!window.matchMedia?.("(prefers-color-scheme: dark)").matches;
  const text = hex(String(values.textColor ?? "")) ?? (dark ? { r: 244, g: 243, b: 239 } : { r: 20, g: 20, b: 20 });
  const secondary = hex(String(values.secondaryColor ?? "")) ?? (dark ? { r: 166, g: 164, b: 159 } : { r: 92, g: 90, b: 86 });
  const tertiary = hex(String(values.tertiaryColor ?? "")) ?? secondary;
  const grid = hex(String(values.gridColor ?? "")) ?? (dark ? { r: 51, g: 51, b: 51 } : { r: 226, g: 224, b: 218 });
  const track = hex(String(values.trackColor ?? "")) ?? (dark ? { r: 18, g: 18, b: 18 } : { r: 243, g: 242, b: 238 });
  const dim = hex(String(values.dimColor ?? "")) ?? mix(track, text, 0.28);
  const accent = hex(String(values.accent ?? "")) ?? { r: 255, g: 0, b: 0 };
  const accentInk = hex(String(values.accentInk ?? "")) ?? { r: 20, g: 20, b: 20 };

  const { lo, hi } = windowOf(st.span, min);
  const font = (size: number, weight = 600) => `${weight} ${size}px system-ui, sans-serif`;

  // Readout.
  let y = 0;
  ctx.textBaseline = "alphabetic";
  ctx.font = font(13);
  ctx.fillStyle = css(secondary);
  ctx.fillText("Average", 0, y + 13);
  y += 18;
  ctx.font = font(numeral);
  const value = thousands(formatTime(average(lo, hi)));
  ctx.fillStyle = css(text);
  ctx.fillText(value, 0, y + numeral);
  const vw = ctx.measureText(value).width;
  ctx.font = font(15);
  ctx.fillStyle = css(secondary);
  ctx.fillText("steps a day", vw + 6, y + numeral);
  y += numeral * 1.25;
  ctx.font = font(13);
  ctx.fillStyle = css(secondary);
  ctx.fillText(dateRange(lo, hi), 0, y + 13);

  // Detail chart.
  const detailY = readoutH + CHART_GAP;
  const plot = { x: 0, y: detailY + 13, w: W - VALUE_AXIS, h: chartH };
  let peak = 0;
  for (let i = lo; i <= hi; i++) peak = Math.max(peak, samples[i]);
  const sc = scale(peak);

  ctx.font = font(10);
  ctx.strokeStyle = css(grid);
  ctx.lineWidth = 1;
  for (let v = sc.step; v <= sc.top && sc.step > 0; v += sc.step) {
    const gy = plot.y + plot.h - (v / sc.top) * plot.h;
    ctx.beginPath();
    ctx.moveTo(plot.x, gy);
    ctx.lineTo(plot.x + plot.w, gy);
    ctx.stroke();
    ctx.fillStyle = css(tertiary);
    ctx.fillText(formatTime(v), plot.x + plot.w + 6, gy + 3.5);
  }
  ctx.beginPath();
  ctx.moveTo(plot.x, plot.y + plot.h);
  ctx.lineTo(plot.x + plot.w, plot.y + plot.h);
  ctx.stroke();

  const count = hi - lo + 1;
  const slot = plot.w / count;
  const barW = Math.max(slot - 1, 1);
  ctx.fillStyle = css(text);
  for (let i = 0; i < count; i++) {
    const bh = Math.max((samples[lo + i] / sc.top) * plot.h, samples[lo + i] > 0 ? 1 : 0);
    ctx.beginPath();
    ctx.roundRect(plot.x + i * slot, plot.y + plot.h - bh, barW, bh, Math.min(barW / 2, 3));
    ctx.fill();
  }

  const mean = average(lo, hi);
  const avgY = plot.y + plot.h - (mean / sc.top) * plot.h;
  ctx.strokeStyle = css(accent);
  ctx.lineWidth = 1.5;
  dashed(ctx, plot.x, avgY, plot.x + plot.w, avgY, 4, 3);
  ctx.font = font(10);
  const chipW = ctx.measureText("avg").width + 8;
  ctx.fillStyle = css(accent);
  ctx.beginPath();
  ctx.roundRect(plot.x + plot.w + 2, avgY - 8, chipW, 16, 8);
  ctx.fill();
  ctx.fillStyle = css(accentInk);
  ctx.fillText("avg", plot.x + plot.w + 6, avgY + 3.5);

  // Strip.
  const stripY = detailY + detailH + CHART_GAP;
  ctx.fillStyle = css(track);
  ctx.beginPath();
  ctx.roundRect(0, stripY, W, LENS_H, 8);
  ctx.fill();

  const maxV = Math.max(...samples, 1e-9);
  const inset = HANDLE + GAP;
  const gslot = Math.max(W - inset * 2, 1) / N;
  const sBarW = Math.max(gslot * 0.55, 1);
  for (let i = 0; i < N; i++) {
    const bh = Math.max((samples[i] / maxV) * (LENS_H - 14), samples[i] > 0 ? 1 : 0);
    ctx.fillStyle = css(i >= lo && i <= hi ? text : dim);
    ctx.beginPath();
    ctx.roundRect(inset + i * gslot + (gslot - sBarW) / 2, stripY + LENS_H - 8 - bh, sBarW, bh, sBarW / 2);
    ctx.fill();
  }
  ctx.strokeStyle = css(grid);
  ctx.beginPath();
  ctx.moveTo(0, stripY + LENS_H - 8);
  ctx.lineTo(W, stripY + LENS_H - 8);
  ctx.stroke();

  const lens = lensFrame(st.span);
  const swell = st.grab === "body" ? 2 : 0;
  const slab = { x: lens.lo, y: stripY - 2 - swell, w: lens.hi - lens.lo, h: LENS_H + 4 + swell * 2 };
  ctx.fillStyle = dark ? "rgba(40,40,40,0.92)" : "rgba(255,255,255,0.92)";
  ctx.beginPath();
  ctx.roundRect(slab.x, slab.y, slab.w, slab.h, 12);
  ctx.fill();
  ctx.strokeStyle = css(grid);
  ctx.lineWidth = 1.5;
  ctx.stroke();

  for (const [i, hp] of (["lower", "upper"] as Part[]).entries()) {
    const hx = i === 0 ? slab.x : slab.x + slab.w - HANDLE;
    const held = st.grab === hp;
    ctx.fillStyle = held ? css(accent) : css(secondary, 0.15);
    ctx.beginPath();
    ctx.roundRect(hx, slab.y, HANDLE, slab.h, HANDLE / 2);
    ctx.fill();
    ctx.fillStyle = held ? css(accentInk) : css(secondary);
    ctx.beginPath();
    ctx.roundRect(hx + HANDLE / 2 - 1.5, slab.y + slab.h / 2 - 8, 3, 16, 1.5);
    ctx.fill();
  }

  // Marks.
  ctx.font = font(10);
  let lastRight = -1e9;
  for (let i = 0; i < N; i++) {
    if (i > 0 && dates[i].getMonth() === dates[i - 1].getMonth()) continue;
    const x = inset + i * gslot;
    const label = MONTHS[dates[i].getMonth()];
    const lw = ctx.measureText(label).width;
    if (x < lastRight + 10) continue;
    ctx.fillStyle = css(tertiary);
    ctx.fillText(label, x, stripY + LENS_H + 4 + 10);
    lastRight = x + lw;
  }
}

function stripTop(values: PreviewProps["values"]): number {
  const numeral = num(values.numeralSize, 32);
  const readoutH = 18 + numeral * 1.25 + 18;
  const detailH = num(values.chartHeight, 160) + 26;
  return readoutH + CHART_GAP + detailH + CHART_GAP;
}

function lensFrame(span: Span): { lo: number; hi: number } {
  const inset = HANDLE + GAP;
  const slot = Math.max(W - inset * 2, 1) / N;
  let lo = inset + span.start * slot;
  let hi = inset + span.end * slot;
  const width = Math.max(hi - lo, 20);
  lo = clamp((lo + hi) / 2 - width / 2, inset, W - inset - width);
  return { lo, hi: lo + width };
}

function partAt(x: number, span: Span): Part {
  const { lo, hi } = lensFrame(span);
  const reach = Math.min(22, (hi - lo) / 3);
  const outer = HANDLE + GAP + 12;
  if (x >= lo - outer && x <= lo + reach) return "lower";
  if (x <= hi + outer && x >= hi - reach) return "upper";
  if (x > lo + reach && x < hi - reach) return "body";
  return "none";
}

export function RangeLensPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const state = useRef<State>({ span: { start: N - 42, end: N }, grab: "none", grabX: 0, origin: { start: N - 42, end: N }, all: false, previous: null });

  const paint = () => {
    if (canvas.current) draw(canvas.current, valuesRef.current, state.current, num(valuesRef.current.minimumSpan, 7));
  };

  useEffect(() => {
    paint();
  });

  const local = (e: ReactPointerEvent<HTMLCanvasElement>): Point => {
    const rect = e.currentTarget.getBoundingClientRect();
    return { x: (e.clientX - rect.left) * (W / rect.width), y: e.clientY - rect.top };
  };

  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Range Lens"
      data-testid="range-lens-canvas"
      style={{ width: W, maxWidth: "100%", display: "block", touchAction: "none", cursor: "pointer" }}
      onPointerDown={(e) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        const at = local(e);
        const st = state.current;
        const inset = HANDLE + GAP;
        const slot = Math.max(W - inset * 2, 1) / N;
        const top = stripTop(valuesRef.current);
        if (at.y < top || at.y > top + LENS_H + AXIS) return;
        let held = partAt(at.x, st.span);
        if (held === "none") {
          const width = st.span.end - st.span.start;
          const start = (at.x - inset) / slot - width / 2;
          st.span = clampSpan({ start, end: start + width }, num(valuesRef.current.minimumSpan, 7));
          held = "body";
        }
        st.grab = held;
        st.grabX = at.x;
        st.origin = st.span;
        paint();
      }}
      onPointerMove={(e) => {
        const st = state.current;
        if (st.grab === "none") return;
        const at = local(e);
        const inset = HANDLE + GAP;
        const slot = Math.max(W - inset * 2, 1) / N;
        const dx = (at.x - st.grabX) / slot;
        const min = num(valuesRef.current.minimumSpan, 7);
        switch (st.grab) {
          case "body": {
            const width = st.origin.end - st.origin.start;
            const start = clamp(st.origin.start + dx, 0, N - width);
            st.span = { start, end: start + width };
            break;
          }
          case "lower":
            st.span = { start: clamp(st.origin.start + dx, 0, st.origin.end - min), end: st.origin.end };
            break;
          case "upper":
            st.span = { start: st.origin.start, end: clamp(st.origin.end + dx, st.origin.start + min, N) };
            break;
        }
        paint();
      }}
      onPointerUp={() => {
        const st = state.current;
        if (st.grab === "none") return;
        st.span = clampSpan({ start: Math.round(st.span.start), end: Math.round(st.span.end) }, num(valuesRef.current.minimumSpan, 7));
        st.grab = "none";
        paint();
      }}
      onDoubleClick={() => {
        const st = state.current;
        if (st.all && st.previous) {
          st.span = st.previous;
          st.all = false;
        } else {
          st.previous = st.span;
          st.span = { start: 0, end: N };
          st.all = true;
        }
        paint();
      }}
    />
  );
}
