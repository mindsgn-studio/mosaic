import { useEffect, useRef } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// A browser port of the Go component's maths: the same stagger, spring,
// easing and ghost-blur approximation. Keep the constants in step with
// animatedtext/animatedtextconf/animatedtextconf.go and animatedtext.go.

const W = 620;

type RGB = [number, number, number];
type Phase = "enter" | "exit";

type State = {
  started: boolean;
  phase: Phase;
  elapsed: number;
  text: string;
  pending: string;
  hasPending: boolean;
};

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

function easeOutCubic(t: number): number {
  const u = 1 - clamp(t, 0, 1);
  return 1 - u * u * u;
}
function easeInCubic(t: number): number {
  const u = clamp(t, 0, 1);
  return u * u * u;
}

function springValue(start: number, target: number, seconds: number, stiffness: number, damping: number, mass: number): number {
  if (seconds <= 0) return start;
  let x = start;
  let v = 0;
  let dt = seconds;
  const m = mass > 0 ? mass : 1;
  while (dt > 0) {
    const h = Math.min(dt, 1 / 240);
    const a = (-stiffness * (x - target) - damping * v) / m;
    v += a * h;
    x += v * h;
    dt -= h;
  }
  return x;
}

const enterDelay = (i: number, delay: number): number => (i * delay) / 1000;
const exitDelay = (i: number, delay: number): number => (i * delay * 0.5) / 1000;
const enterSeconds = (chars: number, enter: number, delay: number): number =>
  enterDelay(Math.max(chars - 1, 0), delay) + Math.max(enter, 1200) / 1000;
const exitSeconds = (chars: number, exit: number, delay: number): number =>
  exitDelay(Math.max(chars - 1, 0), delay) + exit / 1000;

function rgba(c: RGB, a: number): string {
  return `rgba(${Math.round(c[0] * 255)},${Math.round(c[1] * 255)},${Math.round(c[2] * 255)},${clamp(a, 0, 1)})`;
}

function draw(
  ctx: CanvasRenderingContext2D,
  canvas: HTMLCanvasElement,
  values: PreviewProps["values"],
  st: State,
  reduce: boolean,
): void {
  const dpr = window.devicePixelRatio || 1;
  const fontSize = num(values.fontSize, 48);
  const enterY = num(values.enterTranslateY, 25);
  const exitY = num(values.exitTranslateY, -20);
  const height = Math.max(fontSize * 1.5 + Math.max(Math.abs(enterY), Math.abs(exitY)) + 12, 80);
  const w = W;
  if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(height * dpr)) {
    canvas.width = Math.round(w * dpr);
    canvas.height = Math.round(height * dpr);
    canvas.style.height = `${height}px`;
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, w, height);

  const color = parseHex(String(values.color ?? "")) ?? [0.91, 0.92, 0.95];
  const text = reduce ? String(values.text ?? "") : st.text;
  const chars = Array.from(text);
  if (chars.length === 0) return;

  const delay = num(values.characterDelay, 40);
  const enter = num(values.enterDuration, 350);
  const exit = num(values.exitDuration, 250);
  const maxBlur = Math.max(num(values.maxBlur, 12), 1);
  const stiffness = num(values.springStiffness, 120);
  const damping = num(values.springDamping, 14);
  const mass = num(values.springMass, 0.6);
  const enterScale = num(values.enterScale, 0.5);
  const enterRotate = num(values.enterRotate, 0);
  const exitScale = num(values.exitScale, 0.8);
  const exitRotate = num(values.exitRotate, -15);

  const font = `700 ${fontSize}px system-ui, sans-serif`;
  ctx.font = font;
  ctx.textBaseline = "alphabetic";
  const widths = chars.map((ch) => ctx.measureText(ch).width);
  const total = widths.reduce((a, b) => a + b, 0);
  let x = (w - total) / 2;
  const baseline = height / 2 + fontSize * 0.35;
  const centerY = height / 2;

  for (let i = 0; i < chars.length; i++) {
    const ch = chars[i]!;
    const advance = widths[i]!;
    const cx = x + advance / 2;
    let opacity = 1;
    let ty = 0;
    let scale = 1;
    let rotate = 0;
    let blur = 0;

    if (!reduce) {
      if (st.phase === "enter") {
        const t = st.elapsed - enterDelay(i, delay);
        if (t <= 0) {
          opacity = 0;
          ty = enterY;
          scale = enterScale;
          rotate = enterRotate;
          blur = num(values.maxBlur, 12);
        } else {
          opacity = enter > 0 ? easeOutCubic(t / (enter / 1000)) : 1;
          ty = springValue(enterY, 0, t, stiffness, damping, mass);
          scale = springValue(enterScale, 1, t, stiffness, damping, mass);
          rotate = springValue(enterRotate, 0, t, stiffness, damping, mass);
          blur = num(values.maxBlur, 12) * (1 - easeOutCubic(t / ((enter * 0.8) / 1000)));
        }
      } else {
        const t = st.elapsed - exitDelay(i, delay);
        if (t > 0) {
          const progress = exit > 0 ? easeInCubic(t / (exit / 1000)) : 1;
          opacity = 1 - progress;
          ty = exitY * progress;
          scale = 1 + (exitScale - 1) * progress;
          rotate = exitRotate * progress;
          blur = num(values.maxBlur, 12) * easeInCubic(t / ((exit * 0.6) / 1000));
        }
      }
    }
    if (opacity <= 0.001) {
      x += advance;
      continue;
    }

    ctx.save();
    ctx.translate(cx, centerY + ty);
    ctx.scale(scale, scale);
    ctx.rotate((rotate * Math.PI) / 180);
    ctx.translate(-cx, -centerY);
    ctx.fillStyle = rgba(color, 1);

    if (blur > 0.5) {
      const radius = Math.min(blur * 0.35, 8);
      const ghost = opacity * 0.12 * Math.min(blur / maxBlur, 1);
      for (let k = 0; k < 8; k++) {
        const a = (k * Math.PI) / 4;
        ctx.globalAlpha = ghost;
        ctx.fillText(ch, x + Math.cos(a) * radius, baseline + Math.sin(a) * radius);
      }
      opacity *= 1 - 0.35 * Math.min(blur / maxBlur, 1);
    }
    ctx.globalAlpha = opacity;
    ctx.fillText(ch, x, baseline);
    ctx.restore();
    x += advance;
  }
}

export function AnimatedTextPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const state = useRef<State>({ started: false, phase: "enter", elapsed: 0, text: "", pending: "", hasPending: false });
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
      const speed = num(v.speed, 1);
      const text = String(v.text ?? "");

      if (!st.started) {
        st.started = true;
        st.text = text;
        st.phase = "enter";
        st.elapsed = 0;
      }
      if (!paused && !reduceNow) st.elapsed += dt * speed;

      if (text !== st.text) {
        if (st.phase === "exit") {
          st.pending = text;
          st.hasPending = true;
        } else {
          st.phase = "exit";
          st.elapsed = 0;
          st.pending = text;
          st.hasPending = true;
        }
      }
      if (st.phase === "exit" && st.hasPending) {
        const chars = Array.from(st.text).length;
        if (st.elapsed >= exitSeconds(chars, num(v.exitDuration, 250), num(v.characterDelay, 40))) {
          st.text = st.pending;
          st.pending = "";
          st.hasPending = false;
          st.phase = "enter";
          st.elapsed = 0;
        }
      }

      draw(ctx, el, v, st, reduceNow);

      const chars = Array.from(st.text).length;
      const entering = st.phase === "enter" && st.elapsed < enterSeconds(chars, num(v.enterDuration, 350), num(v.characterDelay, 40));
      const exiting = st.phase === "exit";
      if (!paused && !reduceNow && (entering || exiting)) raf = requestAnimationFrame(frame);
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
      aria-label="Animated Text"
      data-testid="animated-text-canvas"
      style={{ width: W, maxWidth: "100%", height: 140, display: "block" }}
    />
  );
}
