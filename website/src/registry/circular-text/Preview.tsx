import { useEffect, useRef, type PointerEvent as ReactPointerEvent } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// A browser port of the Go component's maths: the same letter placement,
// rotation, press multipliers and scale spring. Keep the constants in step
// with circulartext/circulartextconf/circulartextconf.go and circulartext.go.

type RGB = [number, number, number];
type State = { angle: number; scale: number; scaleV: number; pressed: boolean };

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

function pressMultiplier(effect: string): number {
  switch (effect) {
    case "speedUp":
    case "accelerate":
      return 4;
    case "slowDown":
      return 0.5;
    case "pause":
      return 0;
    case "goBonkers":
      return 20;
    default:
      return 1;
  }
}

function pressScale(effect: string): number {
  return effect === "goBonkers" ? 0.8 : 1;
}

function spring(x: number, v: number, dt: number, target: number, stiffness: number, damping: number, mass: number): [number, number] {
  let t = dt;
  while (t > 0) {
    const h = Math.min(t, 1 / 240);
    const a = (-stiffness * (x - target) - damping * v) / mass;
    v += a * h;
    x += v * h;
    t -= h;
  }
  return [x, v];
}

function rgba(c: RGB, a = 1): string {
  return `rgba(${Math.round(c[0] * 255)},${Math.round(c[1] * 255)},${Math.round(c[2] * 255)},${clamp(a, 0, 1)})`;
}

function draw(ctx: CanvasRenderingContext2D, canvas: HTMLCanvasElement, values: PreviewProps["values"], st: State, reduce: boolean): void {
  const dpr = window.devicePixelRatio || 1;
  const radius = num(values.radius, 85);
  const fontSize = num(values.fontSize, 24);
  const size = radius * 2 + fontSize * 2;
  if (canvas.width !== Math.round(size * dpr) || canvas.height !== Math.round(size * dpr)) {
    canvas.width = Math.round(size * dpr);
    canvas.height = Math.round(size * dpr);
  }
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, size, size);

  const text = String(values.text ?? "");
  const chars = Array.from(text);
  if (chars.length === 0) return;
  const color = parseHex(String(values.color ?? "")) ?? [1, 1, 1];
  const angle = reduce ? 0 : st.angle;
  const scale = reduce ? 1 : st.scale;
  const cx = size / 2;
  const cy = size / 2;

  ctx.save();
  ctx.translate(cx, cy);
  ctx.rotate((angle * Math.PI) / 180);
  ctx.scale(scale, scale);
  ctx.translate(-cx, -cy);
  ctx.font = `900 ${fontSize}px system-ui, sans-serif`;
  ctx.textAlign = "center";
  ctx.textBaseline = "middle";
  ctx.fillStyle = rgba(color);

  for (let i = 0; i < chars.length; i++) {
    const letterAngle = (360 / chars.length) * i - 90;
    const rad = (letterAngle * Math.PI) / 180;
    const lx = cx + radius * Math.cos(rad);
    const ly = cy + radius * Math.sin(rad);
    ctx.save();
    ctx.translate(lx, ly);
    ctx.rotate(((letterAngle + 90) * Math.PI) / 180);
    ctx.fillText(chars[i]!, 0, 0);
    ctx.restore();
  }
  ctx.restore();
}

export function CircularTextPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const state = useRef<State>({ angle: 0, scale: 1, scaleV: 0, pressed: false });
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

      if (!paused && !reduceNow) {
        const effect = st.pressed ? String(v.pressEffect ?? "speedUp") : "";
        const mult = st.pressed ? pressMultiplier(effect) : 1;
        const spin = Math.max(num(v.spinDuration, 20), 0.01);
        st.angle = (((st.angle + dt * speed * (360 / spin) * mult) % 360) + 360) % 360;
        const target = st.pressed ? pressScale(effect) : 1;
        [st.scale, st.scaleV] = spring(st.scale, st.scaleV, dt * speed, target, 300, 20, 1);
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

  const press = (down: boolean) => {
    state.current.pressed = down;
    wakeRef.current();
  };

  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Circular Text"
      data-testid="circular-text-canvas"
      style={{
        width: num(values.radius, 85) * 2 + num(values.fontSize, 24) * 2,
        height: num(values.radius, 85) * 2 + num(values.fontSize, 24) * 2,
        maxWidth: "100%",
        display: "block",
        touchAction: "none",
        cursor: "pointer",
      }}
      onPointerDown={(e: ReactPointerEvent<HTMLCanvasElement>) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        press(true);
      }}
      onPointerUp={() => press(false)}
      onPointerCancel={() => press(false)}
    />
  );
}
