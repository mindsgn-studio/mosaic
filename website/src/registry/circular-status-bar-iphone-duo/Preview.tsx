import { useEffect, useRef } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

// Browser port of statusduo/statusduoconf: same constants, same springs.
const TIMELINE = 3.2;
const RING_X = 640;
const RING_Y = 359.5;
const RING_R = 109;
const SWAP_AT = 1.38;
const HEIGHTS = [44, 59, 76, 93];

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);
const phase = (t: number, a: number, b: number): number => clamp((t - a) / (b - a), 0, 1);
const smoother = (t: number): number => t * t * t * (t * (t * 6 - 15) + 10);
const bump = (t: number): number => {
  const r = t * (1 - t);
  return 64 * r * r * r;
};
const warp = (t: number): number => {
  const onset = 0.16;
  const eased = t < onset ? (t * t) / (2 * onset) : t - onset / 2;
  return eased / (1 - onset / 2);
};
const springResponse = (t: number, damping: number): number => {
  const decay = 6.5;
  const natural = decay / damping;
  const damped = natural * Math.sqrt(1 - damping * damping);
  return 1 - Math.exp(-decay * t) * (Math.cos(damped * t) + (decay / damped) * Math.sin(damped * t));
};
const spring = (t: number, a: number, b: number, damping: number): number => {
  const linear = phase(t, a, b);
  if (linear <= 0) return 0;
  if (linear >= 1) return 1;
  const amount = warp(linear);
  return springResponse(amount, damping) + (1 - springResponse(1, damping)) * smoother(amount);
};
const cubic = (a: number, b: number, c: number, d: number, t: number): number => {
  const u = 1 - t;
  return u * u * u * a + 3 * u * u * t * b + 3 * u * t * t * c + t * t * t * d;
};
const lerp = (a: number, b: number, t: number): number => a + (b - a) * t;

function progressAt(clock: number, values: PreviewProps["values"]): number {
  if (!values.autoPlay) return 0;
  const hold = num(values.loopDelay, 533) / 1000;
  if (!values.loop) return clamp(clock / TIMELINE, 0, 1);
  if (!values.reverse) {
    const cycle = TIMELINE + hold;
    return clamp((clock % cycle) / TIMELINE, 0, 1);
  }
  const cycle = 2 * (TIMELINE + hold);
  const t = clock % cycle;
  if (t < TIMELINE) return t / TIMELINE;
  if (t < TIMELINE + hold) return 1;
  if (t < 2 * TIMELINE + hold) return 1 - (t - TIMELINE - hold) / TIMELINE;
  return 0;
}

function signalPose(index: number, time: number) {
  const rank = 3 - index;
  const collapse = spring(time, 0.9 + rank * 0.065, 1.42 + rank * 0.035, 0.66);
  const height = lerp(HEIGHTS[index]!, 23.5, collapse);
  const fromX = 376 + index * 38.5;
  const fromY = 410 - height / 2;
  const slot = ((120 - index * 20) * Math.PI) / 180;
  const toX = RING_X + RING_R * Math.cos(slot);
  const toY = RING_Y + RING_R * Math.sin(slot);
  const takeoff = 1.84 + rank * 0.055;
  const travel = spring(time, takeoff, takeoff + 1.1, 0.78);
  return {
    cx: cubic(fromX, fromX, toX + 12, toX, travel),
    cy: cubic(fromY, 556, 566, toY, travel),
    height,
  };
}
function wifiPose(time: number) {
  const settle = spring(time, 1.4, 2.3, 0.74);
  return { cx: lerp(623, RING_X, settle), cy: 360, scale: lerp(1, 0.81, settle) };
}
function batteryPose(time: number) {
  const squeeze = spring(time, 0.8, 1.38, 0.72);
  const cx = lerp(832.5, RING_X + RING_R, squeeze);
  const width = lerp(178, 16, squeeze);
  const height = 92 + Math.max(0, 16 - width) * 0.6;
  return {
    cx,
    cy: RING_Y,
    width,
    height,
    capX: cx + width / 2 + 3.5,
    capScale: 1 - smoother(phase(time, 0.62, 0.95)),
  };
}
function orbitAngle(time: number): number {
  return 35 * bump(phase(time, 1.38, 1.7)) + -450 * spring(time, 1.4, 3.15, 0.78);
}
function arcPose(time: number) {
  const angle = orbitAngle(time);
  const step = 1 / 500;
  const velocity = (orbitAngle(time + step) - orbitAngle(time - step)) / (2 * step);
  const fling = 48 * Math.tanh((2e-5 * velocity * velocity) / 48);
  const radius = RING_R + fling;
  const radians = (angle * Math.PI) / 180;
  return {
    cx: RING_X + radius * Math.cos(radians),
    cy: RING_Y + radius * Math.sin(radians),
    angle: angle + 0.012 * velocity,
    curvature: spring(time, 1.38, 1.8, 0.85) / radius,
    length: lerp(76, 464, spring(time, 1.8, 3.1, 0.72)) + 0.02 * (Math.sqrt(velocity * velocity + 3600) - 60),
  };
}

function drawArc(ctx: CanvasRenderingContext2D, pose: ReturnType<typeof arcPose>) {
  const theta = (pose.angle * Math.PI) / 180;
  const cos = Math.cos(theta);
  const sin = Math.sin(theta);
  const flat = Math.abs(pose.curvature) < 1e-9;
  const segments = Math.max(1, Math.ceil(Math.abs(pose.curvature * pose.length) / (Math.PI / 2)));
  const step = pose.length / segments;
  const handle = flat ? step / 3 : ((4 / 3) * Math.tan((pose.curvature * step) / 4)) / pose.curvature;
  const point = (s: number) => {
    const half = Math.sin((pose.curvature * s) / 2);
    const x = flat ? 0 : (-2 * half * half) / pose.curvature;
    const y = flat ? s : Math.sin(pose.curvature * s) / pose.curvature;
    return [pose.cx + x * cos - y * sin, pose.cy + x * sin + y * cos] as const;
  };
  const tangent = (s: number) => {
    const phi = pose.curvature * s;
    return [-Math.sin(phi) * cos - Math.cos(phi) * sin, -Math.sin(phi) * sin + Math.cos(phi) * cos] as const;
  };
  let from = -pose.length / 2;
  const [x0, y0] = point(from);
  ctx.beginPath();
  ctx.moveTo(x0, y0);
  for (let i = 0; i < segments; i++) {
    const to = from + step;
    const [xa, ya] = point(from);
    const [xb, yb] = point(to);
    const [txa, tya] = tangent(from);
    const [txb, tyb] = tangent(to);
    ctx.bezierCurveTo(xa + txa * handle, ya + tya * handle, xb - txb * handle, yb - tyb * handle, xb, yb);
    from = to;
  }
  ctx.stroke();
}

function drawGlyphs(ctx: CanvasRenderingContext2D, time: number, color: string) {
  ctx.fillStyle = color;
  ctx.strokeStyle = color;
  ctx.lineCap = "round";
  ctx.lineJoin = "round";
  for (let i = 0; i < 4; i++) {
    const s = signalPose(i, time);
    const r = Math.min(23.5, s.height) / 2;
    ctx.beginPath();
    ctx.roundRect(s.cx - 11.75, s.cy - s.height / 2, 23.5, s.height, r);
    ctx.fill();
  }
  const wifi = wifiPose(time);
  ctx.save();
  ctx.translate(wifi.cx, wifi.cy);
  ctx.scale(wifi.scale, wifi.scale);
  ctx.translate(-70, -55);
  ctx.lineWidth = 18;
  ctx.beginPath();
  ctx.moveTo(15, 38);
  ctx.quadraticCurveTo(70, -6, 125, 38);
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(38, 62);
  ctx.quadraticCurveTo(70, 37, 102, 62);
  ctx.stroke();
  ctx.beginPath();
  ctx.moveTo(55, 80);
  ctx.quadraticCurveTo(70, 70, 85, 80);
  ctx.quadraticCurveTo(90, 83, 86, 88);
  ctx.lineTo(76, 99);
  ctx.quadraticCurveTo(70, 106, 64, 99);
  ctx.lineTo(54, 88);
  ctx.quadraticCurveTo(50, 83, 55, 80);
  ctx.closePath();
  ctx.fill();
  ctx.restore();

  if (time < SWAP_AT) {
    const b = batteryPose(time);
    ctx.beginPath();
    ctx.roundRect(b.cx - b.width / 2, b.cy - b.height / 2, b.width, b.height, Math.min(34, b.width / 2));
    ctx.fill();
    if (b.capScale > 0.001) {
      const cw = 12 * b.capScale;
      const ch = 28 * b.capScale;
      ctx.beginPath();
      ctx.roundRect(b.capX, b.cy - ch / 2, cw, ch, cw / 2);
      ctx.fill();
    }
  } else {
    ctx.lineWidth = 16;
    drawArc(ctx, arcPose(time));
  }
}

export function StatusDuoPreview({ values }: PreviewProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduce = useReducedMotion();
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const clockRef = useRef(0);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    let raf = 0;
    let last = performance.now();
    const frame = (now: number) => {
      raf = 0;
      const v = valuesRef.current;
      const dt = clamp((now - last) / 1000, 0, 0.1);
      last = now;
      if (!v.paused && !reduceRef.current) clockRef.current += dt * num(v.speed, 1);
      const size = num(v.size, 320);
      const W = size;
      const H = (size * 380) / 600;
      const dpr = window.devicePixelRatio || 1;
      if (canvas.width !== Math.round(W * dpr) || canvas.height !== Math.round(H * dpr)) {
        canvas.width = Math.round(W * dpr);
        canvas.height = Math.round(H * dpr);
      }
      const rgb = parseHex(String(v.color ?? "")) ?? [1, 1, 1];
      const color = `rgb(${Math.round(rgb[0]! * 255)},${Math.round(rgb[1]! * 255)},${Math.round(rgb[2]! * 255)})`;
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, W, H);
      const scale = size / 600;
      const progress = progressAt(clockRef.current, v);
      ctx.save();
      ctx.translate(-340 * scale, -169.5 * scale);
      ctx.scale(scale, scale);
      drawGlyphs(ctx, progress * TIMELINE, color);
      ctx.restore();
      if (!reduceRef.current) raf = requestAnimationFrame(frame);
    };
    raf = requestAnimationFrame(frame);
    return () => {
      if (raf) cancelAnimationFrame(raf);
    };
  }, []);

  const size = num(values.size, 320);
  const height = (size * 380) / 600;
  return (
    <canvas
      ref={canvasRef}
      role="img"
      aria-label={String(values.accessibilityLabel ?? "Circular status bar")}
      data-testid="status-duo-canvas"
      style={{ width: size, height, display: "block" }}
    />
  );
}
