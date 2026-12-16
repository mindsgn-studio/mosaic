import { useEffect, useRef, type PointerEvent as ReactPointerEvent } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// A browser port of the Go component's maths: the same smoothstep falloff,
// press and release springs, coast, ripple and dot scaling. Keep the constants
// in step with touchgrid/touchgridconf/touchgridconf.go and touchgrid.go.

const PRESS_K = 45 * 45;
const PRESS_C = 2 * 45;
const RELEASE_K = 18 * 18;
const RELEASE_C = 2 * 0.35 * 18;
const MAX_FIELDS = 4;
const MAX_RIPPLES = 3;
const RIPPLE_DURATION = 1.1;
const BLOOM_DURATION = 0.45;

type Point = { x: number; y: number };
type RGB = { r: number; g: number; b: number };
type Field = { at: Point; x: number; v: number; drift: Point; age: number };
type Ripple = { at: Point; age: number; bloom: boolean };
type Sample = { at: Point; t: number };

type State = {
  touch: Point | null;
  downAt: Point;
  downTime: number;
  moved: number;
  pressX: number;
  pressV: number;
  fields: Field[];
  ripples: Ripple[];
  samples: Sample[];
  probeOn: boolean;
  probeAt: Point;
  probeDown: number;
  probeX: number;
  probeV: number;
  real: number;
};

function newState(): State {
  return {
    touch: null,
    downAt: { x: 0, y: 0 },
    downTime: 0,
    moved: 0,
    pressX: 0,
    pressV: 0,
    fields: [],
    ripples: [],
    samples: [],
    probeOn: false,
    probeAt: { x: 0, y: 0 },
    probeDown: 0,
    probeX: 0,
    probeV: 0,
    real: 0,
  };
}

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};

const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

const dist = (a: Point, b: Point): number => Math.hypot(a.x - b.x, a.y - b.y);

function influence(distance: number, radius: number): number {
  if (radius <= 0) return 0;
  const f = 1 - distance / radius;
  if (f <= 0) return 0;
  if (f >= 1) return 1;
  return f * f * (3 - 2 * f);
}

const dotScale = (lift: number): number => 1 + clamp(lift, -0.15, 1) * 2.2;

function integrate(x: number, v: number, dt: number, target: number, k: number, c: number): [number, number] {
  let t = dt;
  while (t > 0) {
    const h = Math.min(t, 1 / 240);
    const a = -k * (x - target) - c * v;
    v += a * h;
    x += v * h;
    t -= h;
  }
  return [x, v];
}

function parseHex(s: string): RGB | null {
  let h = s.trim().replace(/^#/, "");
  if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
  if (h.length === 8) h = h.slice(0, 6);
  if (h.length !== 6 || !/^[0-9a-f]{6}$/i.test(h)) return null;
  return {
    r: parseInt(h.slice(0, 2), 16),
    g: parseInt(h.slice(2, 4), 16),
    b: parseInt(h.slice(4, 6), 16),
  };
}

const rgba = (c: RGB, a: number): string => `rgba(${c.r},${c.g},${c.b},${clamp(a, 0, 1)})`;

function addSample(st: State, at: Point): void {
  const last = st.samples[st.samples.length - 1];
  if (last && last.t === st.real) {
    last.at = at;
    return;
  }
  st.samples.push({ at, t: st.real });
  while (st.samples.length > 1 && st.real - st.samples[0].t > 0.15) st.samples.shift();
}

function velocity(st: State): Point {
  if (st.samples.length < 2) return { x: 0, y: 0 };
  const a = st.samples[0];
  const b = st.samples[st.samples.length - 1];
  const dt = b.t - a.t;
  if (dt < 0.001) return { x: 0, y: 0 };
  return { x: (b.at.x - a.at.x) / dt, y: (b.at.y - a.at.y) / dt };
}

function coast(v: Point, radius: number): Point {
  const travel = { x: v.x * 0.25, y: v.y * 0.25 };
  const length = Math.hypot(travel.x, travel.y);
  if (length < 0.5) return { x: 0, y: 0 };
  const reach = radius * 0.5;
  const scale = (reach * Math.tanh(length / reach)) / length;
  return { x: travel.x * scale, y: travel.y * scale };
}

function spawn(
  st: State,
  at: Point,
  x: number,
  v: number,
  drift: Point,
  tapped: boolean,
  ripples: boolean,
  reduce: boolean,
): void {
  if (x > 0.002 || Math.abs(v) > 0.002) {
    const cap = ((2 * Math.PI) / 0.48) * 1.5 * Math.max(x, 0.05);
    st.fields.push({ at, x, v: clamp(v, -cap, cap), drift, age: 0 });
    if (st.fields.length > MAX_FIELDS) st.fields.shift();
  }
  if (tapped && ripples) {
    st.ripples.push({ at, age: 0, bloom: reduce });
    if (st.ripples.length > MAX_RIPPLES) st.ripples.shift();
  }
}

function step(
  ctx: CanvasRenderingContext2D,
  canvas: HTMLCanvasElement,
  values: PreviewProps["values"],
  reduce: boolean,
  st: State,
  dt: number,
): boolean {
  const spacing = num(values.spacing, 24);
  const dotSize = num(values.dotSize, 3);
  const radius = num(values.radius, 120);
  const baseOpacity = num(values.baseOpacity, 0.18);
  const speed = num(values.speed, 1);
  const paused = Boolean(values.paused);
  const ripples = Boolean(values.ripples);

  st.real += dt;
  const da = paused ? 0 : dt * speed;

  // A probe is a finger without a pointer.
  if (Boolean(values.probe)) {
    if (!st.probeOn) {
      st.probeOn = true;
      st.probeDown = st.real;
      st.probeX = 0;
      st.probeV = 0;
    }
    st.probeAt = { x: num(values.probeX, 0), y: num(values.probeY, 0) };
    const [px, pv] = integrate(st.probeX, st.probeV, da, 1, PRESS_K, PRESS_C);
    st.probeX = px;
    st.probeV = pv;
  } else if (st.probeOn) {
    spawn(st, st.probeAt, st.probeX, st.probeV, { x: 0, y: 0 }, st.real - st.probeDown < 0.3, ripples, reduce);
    st.probeOn = false;
    st.probeX = 0;
    st.probeV = 0;
  }

  if (st.touch) {
    const [px, pv] = integrate(st.pressX, st.pressV, da, 1, PRESS_K, PRESS_C);
    st.pressX = px;
    st.pressV = pv;
  }

  st.fields = st.fields.filter((f) => {
    if (reduce) [f.x, f.v] = integrate(f.x, f.v, da, 0, PRESS_K, PRESS_C);
    else [f.x, f.v] = integrate(f.x, f.v, da, 0, RELEASE_K, RELEASE_C);
    f.age += da;
    return Math.abs(f.x) >= 0.002 || Math.abs(f.v) >= 0.02;
  });
  st.ripples = st.ripples.filter((r) => {
    r.age += da;
    return r.age < (r.bloom ? BLOOM_DURATION : RIPPLE_DURATION);
  });

  // Draw.
  const w = canvas.clientWidth;
  const h = canvas.clientHeight;
  ctx.clearRect(0, 0, w, h);
  const dark = typeof window !== "undefined" && !!window.matchMedia?.("(prefers-color-scheme: dark)").matches;
  const dot = parseHex(String(values.dotColor ?? "")) ?? (dark ? { r: 237, g: 237, b: 237 } : { r: 26, g: 26, b: 26 });
  const highlight = parseHex(String(values.highlightColor ?? "")) ?? { r: 255, g: 0, b: 0 };

  for (let y = spacing / 2; y < h; y += spacing) {
    for (let x = spacing / 2; x < w; x += spacing) {
      const at = { x, y };
      let lift = 0;
      let glow = 0;
      for (const f of st.fields) {
        const off = 1 - Math.exp(-f.age / 0.22);
        const center = { x: f.at.x + f.drift.x * off, y: f.at.y + f.drift.y * off };
        lift += influence(dist(at, center), radius) * f.x;
      }
      if (st.touch) lift += influence(dist(at, st.touch), radius) * st.pressX;
      if (st.probeOn) lift += influence(dist(at, st.probeAt), radius) * st.probeX;
      for (const r of st.ripples) {
        const d = dist(at, r.at);
        if (r.bloom) {
          const t = r.age / BLOOM_DURATION;
          glow += influence(d, radius * 1.6) * Math.min(t * 6, 1) * (1 - t) * (1 - t) * 0.8;
          continue;
        }
        const t = r.age / RIPPLE_DURATION;
        const eased = 1 - Math.pow(1 - t, 3);
        const front = eased * radius * 2.4;
        const band = spacing * (1.2 + eased * 2);
        lift += Math.exp(-Math.pow((d - front) / band, 2)) * (1 - t) * 0.7;
      }

      lift = clamp(lift, -0.15, 1);
      const size = dotSize * dotScale(lift);
      if (size < 0.1) continue;
      const rise = clamp(Math.max(lift, 0) + glow, 0, 1);
      const base = baseOpacity * (1 - rise);
      if (base > 0.002) {
        ctx.fillStyle = rgba(dot, base);
        ctx.beginPath();
        ctx.arc(x, y, size / 2, 0, Math.PI * 2);
        ctx.fill();
      }
      if (rise > 0.01) {
        ctx.fillStyle = rgba(highlight, Math.min(1, 0.25 + rise * 0.9));
        ctx.beginPath();
        ctx.arc(x, y, size / 2, 0, Math.PI * 2);
        ctx.fill();
      }
    }
  }

  const playing = st.touch !== null || st.probeOn || st.fields.length > 0 || st.ripples.length > 0;
  // Paused stops the loop: a prop change wakes it again.
  return playing && !paused;
}

export function TouchGridPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const state = useRef<State>(newState());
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
      if (step(ctx, el, valuesRef.current, reduceRef.current, state.current, dt)) {
        raf = requestAnimationFrame(frame);
      }
    };
    const wake = () => {
      if (raf) return;
      last = performance.now();
      raf = requestAnimationFrame(frame);
    };

    const resize = () => {
      const dpr = window.devicePixelRatio || 1;
      const w = el.clientWidth || 600;
      const h = el.clientHeight || 360;
      el.width = Math.max(1, Math.round(w * dpr));
      el.height = Math.max(1, Math.round(h * dpr));
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };
    resize();
    // Resizing the bitmap clears it, so draw again after every resize.
    const observer = new ResizeObserver(() => {
      resize();
      wake();
    });
    observer.observe(el);

    wakeRef.current = wake;
    wake();

    return () => {
      observer.disconnect();
      if (raf) cancelAnimationFrame(raf);
      wakeRef.current = () => {};
    };
  }, []);

  // Any prop change wakes the preview once, so a probe or an unpause shows.
  useEffect(() => {
    wakeRef.current();
  }, [values]);

  const local = (e: ReactPointerEvent<HTMLCanvasElement>): Point => {
    const r = e.currentTarget.getBoundingClientRect();
    return { x: e.clientX - r.left, y: e.clientY - r.top };
  };

  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Touch Grid"
      data-testid="touch-grid-canvas"
      style={{ width: 620, maxWidth: "100%", height: 360, display: "block", touchAction: "none", cursor: "crosshair" }}
      onPointerDown={(e) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        const at = local(e);
        const st = state.current;
        st.touch = at;
        st.downAt = at;
        st.downTime = st.real;
        st.moved = 0;
        st.pressX = 0;
        st.pressV = 0;
        st.samples = [{ at, t: st.real }];
        wakeRef.current();
      }}
      onPointerMove={(e) => {
        const st = state.current;
        if (!st.touch) return;
        const at = local(e);
        st.touch = at;
        st.moved = Math.max(st.moved, Math.hypot(at.x - st.downAt.x, at.y - st.downAt.y));
        addSample(st, at);
        wakeRef.current();
      }}
      onPointerUp={() => {
        const st = state.current;
        if (!st.touch) return;
        const tapped = st.moved < 8 && st.real - st.downTime < 0.3;
        const radius = num(valuesRef.current.radius, 120);
        const drift = reduceRef.current ? { x: 0, y: 0 } : coast(velocity(st), radius);
        spawn(st, st.touch, st.pressX, st.pressV, drift, tapped, Boolean(valuesRef.current.ripples), reduceRef.current);
        st.touch = null;
        st.pressX = 0;
        st.pressV = 0;
        st.samples = [];
        wakeRef.current();
      }}
      onPointerCancel={() => {
        const st = state.current;
        if (!st.touch) return;
        spawn(st, st.touch, st.pressX, st.pressV, { x: 0, y: 0 }, false, false, reduceRef.current);
        st.touch = null;
        st.pressX = 0;
        st.pressV = 0;
        st.samples = [];
        wakeRef.current();
      }}
    />
  );
}
