import { useEffect, useRef, type PointerEvent as ReactPointerEvent } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// A browser port of the Go component: the same press and release springs,
// hold delay, lock and discard thresholds, bar maths and dot falloff. It draws
// with a canvas, and records no audio: the WebAssembly tab runs the real one.

const PRESS_K = 45 * 45;
const PRESS_C = 2 * 45;
const RELEASE_K = 18 * 18;
const RELEASE_C = 2 * 0.35 * 18;
const HOLD_DELAY = 0.18;
const LOCK_REACH = 56;
const TAP_SLOP = 8;
const TAP_HOLD = 0.3;
const RIPPLE_DURATION = 1.1;
const BLOOM_DURATION = 0.45;
const MAX_FIELDS = 4;
const MAX_RIPPLES = 3;

type Point = { x: number; y: number };
type Spring = { x: number; v: number };
type Field = { at: Point; x: number; v: number; drift: Point; age: number };
type Ripple = { at: Point; age: number; bloom: boolean };
type Phase = "idle" | "holding" | "locked";
type Axis = "none" | "cancel" | "lock";

type State = {
  phase: Phase;
  touch: Point;
  pending: boolean;
  downAt: Point;
  downTime: number;
  moved: number;
  axis: Axis;
  slide: number;
  stretch: number;
  armed: boolean;
  press: Spring;
  fields: Field[];
  ripples: Ripple[];
  peaks: number[];
  elapsed: number;
  hint: string;
  hintLeft: number;
  melt: number;
  samples: { at: Point; t: number }[];
  t: number;
};

const newState = (): State => ({
  phase: "idle",
  touch: { x: 0, y: 0 },
  pending: false,
  downAt: { x: 0, y: 0 },
  downTime: 0,
  moved: 0,
  axis: "none",
  slide: 0,
  stretch: 0,
  armed: false,
  press: { x: 0, v: 0 },
  fields: [],
  ripples: [],
  peaks: [],
  elapsed: 0,
  hint: "",
  hintLeft: 0,
  melt: 0,
  samples: [],
  t: 0,
});

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};

const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);

const formatTime = (seconds: number): string => {
  const total = Math.max(Math.floor(seconds), 0);
  const h = Math.floor(total / 3600);
  const m = Math.floor(total / 60) % 60;
  const s = total % 60;
  return h > 0 ? `${h}:${String(m).padStart(2, "0")}:${String(s).padStart(2, "0")}` : `${m}:${String(s).padStart(2, "0")}`;
};

const dist = (a: Point, b: Point): number => Math.hypot(a.x - b.x, a.y - b.y);

const influence = (distance: number, radius: number): number => {
  if (radius <= 0) return 0;
  const f = 1 - distance / radius;
  if (f <= 0) return 0;
  if (f >= 1) return 1;
  return f * f * (3 - 2 * f);
};

function integrate(s: Spring, dt: number, target: number, k: number, c: number): void {
  let t = dt;
  while (t > 0) {
    const h = Math.min(t, 1 / 240);
    const a = -k * (s.x - target) - c * s.v;
    s.v += a * h;
    s.x += s.v * h;
    t -= h;
  }
}

function parseHex(s: string): { r: number; g: number; b: number } | null {
  let h = s.trim().replace(/^#/, "");
  if (h.length === 3) h = h[0] + h[0] + h[1] + h[1] + h[2] + h[2];
  if (h.length === 8) h = h.slice(0, 6);
  if (h.length !== 6 || !/^[0-9a-f]{6}$/i.test(h)) return null;
  return { r: parseInt(h.slice(0, 2), 16), g: parseInt(h.slice(2, 4), 16), b: parseInt(h.slice(4, 6), 16) };
}

const rgba = (c: { r: number; g: number; b: number }, a: number): string => `rgba(${c.r},${c.g},${c.b},${clamp(a, 0, 1)})`;

// speech is the simulated level at t: syllables inside phrases.
function speech(t: number): number {
  const cycle = t % 3.4;
  const gate = cycle < 2.4 ? 1 : cycle < 2.9 ? 0 : 0.55;
  const syllable = 0.5 + 0.5 * Math.sin(2 * Math.PI * 3.3 * t);
  return gate * (0.18 + 0.62 * syllable * syllable);
}

function spawn(st: State, at: Point, from: number, v: number, drift: Point, tapped: boolean, ripples: boolean, reduce: boolean): void {
  if (from > 0.002 || Math.abs(v) > 0.002) {
    const cap = ((2 * Math.PI) / 0.48) * 1.5 * Math.max(from, 0.05);
    st.fields.push({ at, x: from, v: clamp(v, -cap, cap), drift, age: 0 });
    if (st.fields.length > MAX_FIELDS) st.fields.shift();
  }
  if (tapped && ripples) {
    st.ripples.push({ at, age: 0, bloom: reduce });
    if (st.ripples.length > MAX_RIPPLES) st.ripples.shift();
  }
}

function coast(v: Point, radius: number): Point {
  const travel = { x: v.x * 0.25, y: v.y * 0.25 };
  const length = Math.hypot(travel.x, travel.y);
  if (length < 0.5) return { x: 0, y: 0 };
  const reach = radius * 0.5;
  const scale = (reach * Math.tanh(length / reach)) / length;
  return { x: travel.x * scale, y: travel.y * scale };
}

function velocity(st: State): Point {
  if (st.samples.length < 2) return { x: 0, y: 0 };
  const a = st.samples[0];
  const b = st.samples[st.samples.length - 1];
  const dt = b.t - a.t;
  if (dt < 0.001) return { x: 0, y: 0 };
  return { x: (b.at.x - a.at.x) / dt, y: (b.at.y - a.at.y) / dt };
}

function drawMic(ctx: CanvasRenderingContext2D, cx: number, cy: number, h: number, color: string): void {
  ctx.strokeStyle = color;
  ctx.fillStyle = color;
  ctx.lineWidth = Math.max(h * 0.04, 1.2);
  const w = h * 0.15;
  const bh = h * 0.3;
  ctx.beginPath();
  ctx.roundRect(cx - w / 2, cy - bh / 2 - h * 0.04, w, bh, w / 2);
  ctx.fill();
  ctx.beginPath();
  ctx.moveTo(cx, cy + bh / 2 - h * 0.04);
  ctx.lineTo(cx, cy + h / 2 + h * 0.06);
  ctx.moveTo(cx - h * 0.09, cy + h / 2 + h * 0.06);
  ctx.lineTo(cx + h * 0.09, cy + h / 2 + h * 0.06);
  ctx.stroke();
}

function drawSend(ctx: CanvasRenderingContext2D, cx: number, cy: number, h: number, color: string): void {
  ctx.strokeStyle = color;
  ctx.lineWidth = Math.max(h * 0.05, 1.6);
  ctx.beginPath();
  ctx.moveTo(cx, cy + h * 0.16);
  ctx.lineTo(cx, cy - h * 0.16);
  ctx.moveTo(cx - h * 0.12, cy - h * 0.04);
  ctx.lineTo(cx, cy - h * 0.16);
  ctx.lineTo(cx + h * 0.12, cy - h * 0.04);
  ctx.stroke();
}

function drawTrash(ctx: CanvasRenderingContext2D, cx: number, cy: number, h: number, color: string): void {
  ctx.strokeStyle = color;
  ctx.lineWidth = Math.max(h * 0.03, 1.2);
  const w = h * 0.26;
  const bh = h * 0.28;
  ctx.beginPath();
  ctx.moveTo(cx - w / 2, cy - bh / 2);
  ctx.lineTo(cx + w / 2, cy - bh / 2);
  ctx.moveTo(cx - w * 0.18, cy - bh / 2);
  ctx.lineTo(cx - w * 0.18, cy - bh / 2 - h * 0.05);
  ctx.lineTo(cx + w * 0.18, cy - bh / 2 - h * 0.05);
  ctx.lineTo(cx + w * 0.18, cy - bh / 2);
  ctx.stroke();
  ctx.beginPath();
  ctx.roundRect(cx - w / 2 + 1, cy - bh / 2 + 2, w - 2, bh, 3);
  ctx.stroke();
}

function drawLock(ctx: CanvasRenderingContext2D, cx: number, cy: number, size: number, color: string): void {
  ctx.strokeStyle = color;
  ctx.lineWidth = Math.max(size * 0.08, 1.2);
  const w = size * 0.7;
  const h = size * 0.55;
  ctx.beginPath();
  ctx.roundRect(cx - w / 2, cy, w, h, 2);
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(cx - w * 0.25, cy);
  ctx.lineTo(cx - w * 0.25, cy - size * 0.25);
  ctx.lineTo(cx + w * 0.25, cy - size * 0.25);
  ctx.lineTo(cx + w * 0.25, cy);
  ctx.stroke();
}

function step(
  ctx: CanvasRenderingContext2D,
  canvas: HTMLCanvasElement,
  values: PreviewProps["values"],
  reduce: boolean,
  st: State,
  dt: number,
): boolean {
  const h = num(values.height, 52);
  const accent = parseHex(String(values.accent ?? "")) ?? { r: 255, g: 0, b: 0 };
  const accentInk = parseHex(String(values.accentInk ?? "")) ?? { r: 20, g: 20, b: 20 };
  const label = parseHex(String(values.labelColor ?? "")) ?? { r: 26, g: 26, b: 26 };
  const secondary = parseHex(String(values.secondaryColor ?? "")) ?? { r: 92, g: 90, b: 86 };
  const bars = parseHex(String(values.barsColor ?? "")) ?? label;
  const barW = num(values.barWidth, 3);
  const barGap = num(values.barSpacing, 2);
  const maxDuration = num(values.maxDuration, 300);
  const paused = Boolean(values.paused);

  st.t += dt;

  // The hold lands after a beat.
  if (st.pending && st.t - st.downTime >= HOLD_DELAY && st.moved < 10) {
    st.pending = false;
    st.phase = "holding";
    st.elapsed = 0;
    st.peaks = [];
    st.press = { x: 0, v: 0 };
  }

  if (st.phase !== "idle" && !paused) {
    st.elapsed += dt;
    const at = Math.floor(st.elapsed * 10);
    while (st.peaks.length <= at) {
      st.peaks.push(speech(st.peaks.length * 0.1));
    }
    if (st.elapsed >= maxDuration) {
      st.phase = "idle";
      st.melt = 1;
      st.hint = "Sent at the maximum";
      st.hintLeft = 2.2;
    }
  }
  if (st.phase === "holding") integrate(st.press, paused ? 0 : dt, 1, PRESS_K, PRESS_C);

  st.fields = st.fields.filter((f) => {
    if (reduce) integrate(f, dt, 0, PRESS_K, PRESS_C);
    else integrate(f, dt, 0, RELEASE_K, RELEASE_C);
    f.age += dt;
    return Math.abs(f.x) >= 0.002 || Math.abs(f.v) >= 0.02;
  });
  st.ripples = st.ripples.filter((r) => {
    r.age += dt;
    return r.age < (r.bloom ? BLOOM_DURATION : RIPPLE_DURATION);
  });
  if (st.melt > 0) st.melt = Math.max(st.melt - dt / 0.25, 0);
  if (st.hintLeft > 0) st.hintLeft = Math.max(st.hintLeft - dt, 0);

  // Draw.
  const w = canvas.clientWidth;
  const ch = canvas.clientHeight;
  ctx.clearRect(0, 0, w, ch);
  const bottom = ch;
  const top = bottom - h;
  const cy = top + h / 2;
  const micX = w - h / 2 - st.slide;
  const recording = st.phase !== "idle";

  const out = recording ? 1 : st.melt;
  if (out > 0.01) {
    const right = (st.phase === "locked" ? w - h - 4 : micX - h / 2 - 4);
    const width = Math.max(right, 0) * out;
    const x = right - width;
    ctx.fillStyle = "rgba(240,240,240,0.92)";
    ctx.beginPath();
    ctx.roundRect(x, top, width, h, h / 2);
    ctx.fill();
    ctx.strokeStyle = "rgba(0,0,0,0.12)";
    ctx.lineWidth = 1;
    ctx.stroke();

    ctx.save();
    ctx.beginPath();
    ctx.roundRect(x, top, width, h, h / 2);
    ctx.clip();
    const pad = h * 0.22;
    let cx = x + pad;
    const dotR = h * 0.075;
    ctx.fillStyle = rgba(accent, 0.55 + 0.45 * ((Math.sin(st.t * 2 * Math.PI) + 1) / 2));
    ctx.beginPath();
    ctx.arc(cx + dotR, cy, dotR, 0, Math.PI * 2);
    ctx.fill();
    cx += dotR * 2 + h * 0.14;

    const remaining = maxDuration - st.elapsed;
    const countdown = remaining <= 10;
    const text = formatTime(countdown ? Math.max(remaining, 0) : st.elapsed);
    ctx.font = `600 ${Math.round(h * 0.27)}px system-ui, sans-serif`;
    ctx.textBaseline = "middle";
    const tw = ctx.measureText(text).width;
    if (countdown) {
      ctx.fillStyle = rgba(accent, 1);
      ctx.beginPath();
      ctx.roundRect(cx - 6, cy - h * 0.16, tw + 12, h * 0.32, 5);
      ctx.fill();
      ctx.fillStyle = rgba(accentInk, 1);
    } else {
      ctx.fillStyle = rgba(label, 1);
    }
    ctx.fillText(text, cx, cy);
    cx += tw + h * 0.16;

    let hintW = 0;
    if (st.phase === "holding") {
      const reach = Math.max(Math.min(110, (w - h) * 0.42), 40);
      const alpha = 1 - clamp(st.slide / reach, 0, 1);
      ctx.font = `500 ${Math.round(h * 0.23)}px system-ui, sans-serif`;
      const hint = "Slide to cancel";
      hintW = ctx.measureText(hint).width + h * 0.1;
      if (alpha > 0.02) {
        ctx.fillStyle = rgba(secondary, alpha);
        ctx.fillText(hint, x + width - hintW, cy);
      }
    }

    const n = Math.max(Math.floor((x + width - cx - hintW - h * 0.12 + barGap) / (barW + barGap)), 0);
    for (let i = 0; i < n; i++) {
      const idx = st.peaks.length - n + i;
      const v = idx >= 0 ? st.peaks[idx] ?? 0 : 0;
      const bh = (0.18 + 0.82 * v) * h * 0.55;
      ctx.fillStyle = v ? rgba(bars, 1) : rgba(bars, 0.3);
      ctx.beginPath();
      ctx.roundRect(cx + i * (barW + barGap), cy - bh / 2, barW, Math.max(bh, 2), barW / 2);
      ctx.fill();
    }
    ctx.restore();
  }

  if (st.phase === "holding") {
    const laneW = h * 0.7;
    const laneH = h * 1.2;
    const laneY = top - laneH - 4;
    ctx.fillStyle = "rgba(240,240,240,0.92)";
    ctx.beginPath();
    ctx.roundRect(micX - laneW / 2, laneY, laneW, laneH, laneW / 2);
    ctx.fill();
    ctx.strokeStyle = "rgba(0,0,0,0.12)";
    ctx.stroke();
    const prog = clamp(st.stretch / LOCK_REACH, 0, 1);
    if (prog > 0) {
      ctx.save();
      ctx.beginPath();
      ctx.roundRect(micX - laneW / 2, laneY, laneW, laneH, laneW / 2);
      ctx.clip();
      ctx.fillStyle = rgba(accent, 0.35);
      ctx.fillRect(micX - laneW / 2, laneY + laneH * (1 - prog), laneW, laneH * prog);
      ctx.restore();
    }
    drawLock(ctx, micX, laneY + laneH * 0.22, h * 0.36, rgba(secondary, 1));
  }

  if (st.armed || st.phase === "locked") {
    const bx = h / 2;
    ctx.fillStyle = "rgba(240,240,240,0.95)";
    ctx.beginPath();
    ctx.arc(bx, cy, h / 2, 0, Math.PI * 2);
    ctx.fill();
    ctx.strokeStyle = st.armed ? rgba(accent, 1) : "rgba(0,0,0,0.12)";
    ctx.lineWidth = st.armed ? 2 : 1;
    ctx.stroke();
    drawTrash(ctx, bx, cy, h, rgba(label, 1));
  }

  let echo = 0;
  for (const f of st.fields) {
    const off = 1 - Math.exp(-f.age / 0.22);
    const center = { x: f.at.x + f.drift.x * off, y: f.at.y + f.drift.y * off };
    echo += influence(dist({ x: micX, y: cy }, center), 160) * f.x;
  }
  for (const r of st.ripples) {
    const t = r.age / (r.bloom ? BLOOM_DURATION : RIPPLE_DURATION);
    const rad = r.bloom ? 18 + t * 60 : 18 + (1 - Math.pow(1 - t, 3)) * 160;
    ctx.strokeStyle = rgba(accent, (1 - t) * 0.6);
    ctx.lineWidth = 2;
    ctx.beginPath();
    ctx.arc(r.at.x, r.at.y, rad, 0, Math.PI * 2);
    ctx.stroke();
  }

  const micFill = recording ? rgba(accent, 1) : "rgba(240,240,240,0.92)";
  const glyph = recording ? rgba(accentInk, 1) : rgba(label, 1);
  const scale = st.pending && !reduce ? 0.94 : 1;
  const radius = (h / 2) * scale * (reduce ? 1 : 1 + 0.1 * clamp(st.press.x + echo, 0, 1));
  ctx.fillStyle = micFill;
  ctx.beginPath();
  ctx.arc(micX, cy, radius, 0, Math.PI * 2);
  ctx.fill();
  ctx.strokeStyle = "rgba(0,0,0,0.12)";
  ctx.lineWidth = 1;
  ctx.stroke();
  if (st.phase === "locked") drawSend(ctx, micX, cy, h, glyph);
  else drawMic(ctx, micX, cy, h, glyph);

  if (st.hint && st.hintLeft > 0) {
    ctx.font = `500 13px system-ui, sans-serif`;
    const tw = ctx.measureText(st.hint).width;
    const bw = tw + 24;
    const bh = 30;
    const bx = clamp(micX - bw, 0, w - bw);
    const by = top - bh - 10;
    ctx.fillStyle = "rgba(240,240,240,0.95)";
    ctx.beginPath();
    ctx.roundRect(bx, by, bw, bh, 10);
    ctx.fill();
    ctx.strokeStyle = "rgba(0,0,0,0.12)";
    ctx.stroke();
    ctx.fillStyle = rgba(label, 1);
    ctx.textBaseline = "middle";
    ctx.fillText(st.hint, bx + 12, by + bh / 2);
  }

  const playing = st.pending || st.phase !== "idle" || st.fields.length > 0 || st.ripples.length > 0 || st.melt > 0 || st.hintLeft > 0;
  return playing && !paused;
}

export function VoiceRecorderPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const state = useRef<State>(newState());
  const wakeRef = useRef<() => void>(() => {});

  const height = Math.max(num(values.height, 52) + 70, 130);

  useEffect(() => {
    const el = canvas.current;
    if (!el) return;
    const ctx = el.getContext("2d");
    if (!ctx) return;

    let raf = 0;
    let last = performance.now();
    const resize = () => {
      const dpr = window.devicePixelRatio || 1;
      const w = el.clientWidth || 600;
      const h = el.clientHeight || 130;
      el.width = Math.max(1, Math.round(w * dpr));
      el.height = Math.max(1, Math.round(h * dpr));
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    };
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
    resize();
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
      aria-label="Voice Recorder"
      data-testid="voice-recorder-canvas"
      style={{ width: 620, maxWidth: "100%", height, display: "block", touchAction: "none", cursor: "pointer" }}
      onPointerDown={(e) => {
        e.currentTarget.setPointerCapture(e.pointerId);
        const at = local(e);
        const st = state.current;
        const h = num(valuesRef.current.height, 52);
        const w = e.currentTarget.clientWidth;
        if (st.phase === "locked") {
          if (at.x >= w - h) {
            st.phase = "idle";
            st.melt = 1;
            st.hint = "Sent";
            st.hintLeft = 2.2;
          } else if (at.x <= h) {
            st.phase = "idle";
            st.melt = 1;
            st.hint = "Deleted";
            st.hintLeft = 2.2;
          }
        } else if (st.phase === "idle" && at.x >= w - h) {
          st.pending = true;
          st.downAt = at;
          st.downTime = st.t;
          st.moved = 0;
          st.axis = "none";
          st.slide = 0;
          st.stretch = 0;
          st.armed = false;
          st.samples = [{ at, t: st.t }];
        }
        wakeRef.current();
      }}
      onPointerMove={(e) => {
        const st = state.current;
        const at = local(e);
        if (st.pending) {
          if (dist(at, st.downAt) > 10) st.pending = false;
        } else if (st.phase === "holding") {
          const dx = st.downAt.x - at.x;
          const dy = st.downAt.y - at.y;
          const d = Math.hypot(dx, dy);
          if (st.axis === "none" && d > 10) st.axis = dy >= dx && dy > 0 ? "lock" : dx > 0 ? "cancel" : "none";
          else if (st.axis !== "none" && d < 6) st.axis = "none";
          if (st.axis === "cancel") {
            st.slide = Math.max(dx, 0);
            st.stretch = 0;
            const reach = Math.max(Math.min(110, (e.currentTarget.clientWidth - num(valuesRef.current.height, 52)) * 0.42), 40);
            st.armed = st.slide >= reach;
          } else if (st.axis === "lock") {
            st.stretch = clamp(dy, 0, LOCK_REACH);
            st.slide = 0;
            st.armed = false;
            if (st.stretch >= LOCK_REACH) {
              st.phase = "locked";
              st.axis = "none";
              st.stretch = 0;
            }
          } else {
            st.slide = 0;
            st.stretch = 0;
            st.armed = false;
          }
          st.moved = Math.max(st.moved, dist(at, st.downAt));
          const last = st.samples[st.samples.length - 1];
          if (!last || last.t !== st.t) st.samples.push({ at, t: st.t });
          else last.at = at;
        }
        wakeRef.current();
      }}
      onPointerCancel={() => {
        const st = state.current;
        if (st.phase === "holding") {
          spawn(st, st.touch, st.press.x, st.press.v, { x: 0, y: 0 }, false, false, reduceRef.current);
          st.phase = "idle";
          st.melt = 1;
        }
        wakeRef.current();
      }}
      onPointerUp={(e) => {
        const st = state.current;
        const at = local(e);
        if (st.pending) {
          st.pending = false;
          st.hint = "Hold to record, release to send";
          st.hintLeft = 2.2;
        } else if (st.phase === "holding") {
          const min = num(valuesRef.current.minDuration, 0.6);
          const tapped = st.moved < TAP_SLOP && st.t - st.downTime < TAP_HOLD;
          const fill = valuesRef.current;
          const radius = 140;
          if (st.armed) {
            st.hint = "Deleted";
            st.hintLeft = 2.2;
          } else if (st.elapsed < min) {
            st.hint = "Hold longer to record";
            st.hintLeft = 2.2;
          } else {
            st.hint = "Sent";
            st.hintLeft = 2.2;
          }
          spawn(st, at, st.press.x, st.press.v, reduceRef.current ? { x: 0, y: 0 } : coast(velocity(st), radius), tapped, Boolean(fill.ripples), reduceRef.current);
          st.phase = "idle";
          st.melt = 1;
          st.slide = 0;
          st.stretch = 0;
          st.armed = false;
          st.samples = [];
        }
        wakeRef.current();
      }}
    />
  );
}
