import { useEffect, useRef } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// A browser port of the Go component's maths: the same sweep gradient, easing,
// word cycle and swap. Keep the constants in step with
// diatext/diatextconf/diatextconf.go and diatext.go.

const W = 620;
const H = 160;
const EXIT_DURATION = 260;
const ENTER_DURATION = 380;
const SWAP_SHIFT = 12;

type RGB = [number, number, number];
type Phase = "run" | "hold" | "exit" | "done";
type State = {
  started: boolean;
  textKey: string;
  index: number;
  clock: number;
  phase: Phase;
  hold: number;
  exit: number;
};

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

function easeInOutCubic(t: number): number {
  const u = clamp(t, 0, 1);
  if (u < 0.5) return 4 * u * u * u;
  const v = -2 * u + 2;
  return 1 - (v * v * v) / 2;
}

function bezier(t: number, p1: number, p2: number): number {
  const mt = 1 - t;
  return 3 * mt * mt * t * p1 + 3 * mt * t * t * p2 + t * t * t;
}

function swapEase(x: number): number {
  const v = clamp(x, 0, 1);
  if (v <= 0) return 0;
  if (v >= 1) return 1;
  let lo = 0;
  let hi = 1;
  for (let i = 0; i < 24; i++) {
    const mid = (lo + hi) / 2;
    if (bezier(mid, 0.22, 0.36) < v) lo = mid;
    else hi = mid;
  }
  return bezier((lo + hi) / 2, 1, 1);
}

function textsOf(values: PreviewProps["values"]): string[] {
  const out = [String(values.text ?? ""), String(values.text2 ?? ""), String(values.text3 ?? "")].filter((s) => s !== "");
  return out.length > 0 ? out : [""];
}

function sampleGradient(colors: RGB[], base: RGB, width: number, band: number, pos: number): [RGB, number] {
  if (width <= 0 || pos < 0 || pos > width * 2 + band) return [[0, 0, 0], 0];
  if (pos < width) return [base, 1];
  if (pos > width + band) return [[0, 0, 0], 0];
  if (colors.length === 0) return [base, 1];
  if (colors.length === 1 || band <= 0) return [colors[0]!, 1];
  const t = clamp((pos - width) / band, 0, 1);
  const idx = t * (colors.length - 1);
  const i = Math.floor(idx);
  if (i >= colors.length - 1) return [colors[colors.length - 1]!, 1];
  const f = idx - i;
  const a = colors[i]!;
  const b = colors[i + 1]!;
  return [[a[0] + (b[0] - a[0]) * f, a[1] + (b[1] - a[1]) * f, a[2] + (b[2] - a[2]) * f], 1];
}

function rgba(c: RGB, a: number): string {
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

  const texts = textsOf(values);
  const label = texts[st.index] ?? "";
  if (label === "") return;
  const fontSize = num(values.fontSize, 48);
  const autoPlay = Boolean(values.autoPlay);
  const multi = texts.length > 1;

  let progress = 1;
  let opacity = 1;
  let shift = 0;
  if (autoPlay && !reduce) {
    switch (st.phase) {
      case "run": {
        if (multi) {
          const enter = swapEase(st.clock / ENTER_DURATION);
          opacity = enter;
          shift = SWAP_SHIFT * (1 - enter);
        }
        progress = easeInOutCubic((st.clock - num(values.delay, 0)) / Math.max(num(values.duration, 1500), 1));
        break;
      }
      case "hold":
      case "done":
        progress = 1;
        break;
      case "exit": {
        const exit = swapEase(st.exit / EXIT_DURATION);
        opacity = 1 - exit;
        shift = -SWAP_SHIFT * exit;
        progress = 1;
        break;
      }
    }
  }
  if (opacity <= 0.001) return;

  const font = `600 ${fontSize}px system-ui, sans-serif`;
  ctx.font = font;
  ctx.textAlign = "left";
  ctx.textBaseline = "alphabetic";
  const chars = Array.from(label);
  const widths = chars.map((ch) => ctx.measureText(ch).width);
  const width = widths.reduce((a, b) => a + b, 0);
  if (width <= 0) return;
  const band = width * num(values.bandRatio, 0.34);
  const textX = (W - width) / 2;
  const baseline = H / 2 + fontSize * 0.35;

  const colors: RGB[] = [0, 1, 2, 3, 4].map((i) => parseHex(String(values[`color${i}`] ?? "")) ?? [0, 0, 0]);
  const base = parseHex(String(values.baseColor ?? "")) ?? [0.067, 0.067, 0.067];

  let x = 0;
  for (let i = 0; i < chars.length; i++) {
    const advance = widths[i]!;
    const centerX = x + advance / 2;
    const pos = centerX + (width + band) * (1 - progress);
    const [c, alpha] = sampleGradient(colors, base, width, band, pos);
    if (alpha > 0) {
      ctx.fillStyle = rgba(c, alpha * opacity);
      ctx.fillText(chars[i]!, textX + x, baseline + shift);
    }
    x += advance;
  }
}

export function DiaTextPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const state = useRef<State>({ started: false, textKey: "", index: 0, clock: 0, phase: "run", hold: 0, exit: 0 });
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
      const autoPlay = Boolean(v.autoPlay);
      const texts = textsOf(v);
      const key = texts.join("\x00");

      if (!st.started) {
        st.started = true;
        st.textKey = key;
        st.index = 0;
        st.clock = 0;
        st.phase = "run";
      }
      if (key !== st.textKey) {
        st.textKey = key;
        st.index = 0;
        st.clock = 0;
        st.phase = "run";
        st.hold = 0;
        st.exit = 0;
      }
      if (st.index >= texts.length) st.index = 0;

      if (!paused && !reduceNow && autoPlay) {
        const ms = dt * 1000 * num(v.speed, 1);
        if (st.phase === "run") st.clock += ms;
        else if (st.phase === "hold") st.hold += ms;
        else if (st.phase === "exit") st.exit += ms;
      }

      if (autoPlay) {
        const duration = num(v.duration, 1500);
        const delay = num(v.delay, 0);
        const loopDelay = num(v.loopDelay, 500);
        if (st.phase === "run" && st.clock >= delay + duration) {
          if (!v.loop) st.phase = "done";
          else {
            st.phase = "hold";
            st.hold = 0;
          }
        } else if (st.phase === "hold" && st.hold >= loopDelay) {
          if (texts.length > 1) {
            st.phase = "exit";
            st.exit = 0;
          } else {
            st.clock = 0;
            st.phase = "run";
            st.hold = 0;
          }
        } else if (st.phase === "exit" && st.exit >= EXIT_DURATION) {
          st.index = (st.index + 1) % texts.length;
          st.clock = 0;
          st.phase = "run";
          st.hold = 0;
          st.exit = 0;
        }
      }

      draw(ctx, el, v, st, reduceNow);
      if (!paused && !reduceNow && autoPlay && st.phase !== "done") raf = requestAnimationFrame(frame);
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
      aria-label="Dia Text"
      data-testid="dia-text-canvas"
      style={{ width: W, maxWidth: "100%", height: H, display: "block" }}
    />
  );
}
