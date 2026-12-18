import { useEffect, useRef } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);
const fract = (x: number): number => x - Math.floor(x);
const smoothstep = (e0: number, e1: number, x: number): number => {
  if (e0 === e1) return 0;
  const t = clamp((x - e0) / (e1 - e0), 0, 1);
  return t * t * (3 - 2 * t);
};
const mix = (a: number[], b: number[], t: number): number[] => a.map((v, i) => v + (b[i]! - v) * t);

function perimeter(w: number, h: number, r: number, segments: number): [number, number][] {
  segments = Math.max(8, Math.floor(segments / 4) * 4);
  r = clamp(r, 0, Math.min(w, h) / 2);
  const perArc = segments / 4;
  const step = Math.PI / 2 / perArc;
  const arcs: [number, number, number][] = [
    [r, r, Math.PI],
    [w - r, r, 1.5 * Math.PI],
    [w - r, h - r, 0],
    [r, h - r, 0.5 * Math.PI],
  ];
  const pts: [number, number][] = [];
  for (const [cx, cy, start] of arcs) {
    for (let i = 0; i < perArc; i++) {
      const a = start + i * step;
      pts.push([cx + r * Math.cos(a), cy + r * Math.sin(a)]);
    }
  }
  pts.push(pts[0]!);
  return pts;
}

function palette(colors: number[][], t: number): number[] {
  if (colors.length === 0) return [1, 1, 1];
  t = clamp(t, 0, 1);
  let c = colors[0]!;
  for (let i = 1; i < colors.length; i++) {
    const prev = (i - 1) / (colors.length - 1);
    const pos = i / (colors.length - 1);
    c = mix(c, colors[i]!, smoothstep(prev, pos, t));
  }
  return c;
}

export function BorderBeamPreview({ values }: PreviewProps) {
  const width = num(values.width, 320);
  const height = num(values.height, 180);
  const reduce = useReducedMotion();
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const valuesRef = useRef(values);
  valuesRef.current = values;
  const reduceRef = useRef(reduce);
  reduceRef.current = reduce;
  const phaseRef = useRef(0);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    let raf = 0;
    let last = performance.now();

    const draw = () => {
      const v = valuesRef.current;
      const dpr = window.devicePixelRatio || 1;
      const W = num(v.width, 320);
      const H = num(v.height, 180);
      if (canvas.width !== Math.round(W * dpr) || canvas.height !== Math.round(H * dpr)) {
        canvas.width = Math.round(W * dpr);
        canvas.height = Math.round(H * dpr);
      }
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, W, H);
      const radius = num(v.radius, 16);
      ctx.fillStyle = "rgba(15,17,24,0.42)";
      ctx.beginPath();
      ctx.roundRect(0, 0, W, H, radius);
      ctx.fill();

      const colors: number[][] = [0, 1, 2, 3, 4, 5].map((i) => parseHex(String(v[`color${i}`] ?? "")) ?? [1, 1, 1]);
      const pts = perimeter(W, H, radius, 96);
      const duration = Math.max(0.1, num(v.duration, 5));
      const sweep = fract(phaseRef.current / duration);
      const arc = Math.max(num(v.beamLength, 0.36), 0.02) * 0.5;
      const glow = num(v.glow, 18);
      const border = num(v.borderWidth, 1.5);
      const intensity = num(v.intensity, 1);
      const ambient = clamp(num(v.ambient, 0.12) * intensity, 0, 1);
      const cx = W / 2;
      const cy = H / 2;

      const stroke = (a: [number, number], b: [number, number], color: number[], alpha: number, lw: number) => {
        ctx.strokeStyle = `rgba(${Math.round(color[0]! * 255)},${Math.round(color[1]! * 255)},${Math.round(color[2]! * 255)},${clamp(alpha, 0, 1)})`;
        ctx.lineWidth = lw;
        ctx.beginPath();
        ctx.moveTo(a[0], a[1]);
        ctx.lineTo(b[0], b[1]);
        ctx.stroke();
      };
      ctx.lineCap = "round";
      for (let i = 0; i < pts.length - 1; i++) {
        const a = pts[i]!;
        const b = pts[i + 1]!;
        const t = clamp((a[0] / W + a[1] / H) / 2, 0, 1);
        const c = palette(colors, t);
        if (ambient > 0.002) stroke(a, b, c, ambient, border);
        const mx = (a[0] + b[0]) / 2;
        const my = (a[1] + b[1]) / 2;
        const ang = Math.atan2(my - cy, mx - cx) / (2 * Math.PI) + 0.5;
        const da = Math.abs(fract(ang - sweep + 0.5) - 0.5);
        const w = 1 - smoothstep(0, Math.max(arc, 0.001), da);
        const win = w * w;
        if (win <= 0.004) continue;
        const alpha = clamp(win * intensity, 0, 1);
        if (glow > 0.1) stroke(a, b, c, alpha * 0.18, border + Math.max(glow, 0) * 0.35);
        stroke(a, b, c, alpha, border);
      }

      const label = String(v.label ?? "");
      if (label) {
        ctx.fillStyle = "rgba(240,244,255,0.92)";
        ctx.font = "600 18px system-ui, sans-serif";
        ctx.textAlign = "center";
        ctx.textBaseline = "middle";
        ctx.fillText(label, W / 2, H / 2);
      }
    };

    const frame = (now: number) => {
      raf = 0;
      const v = valuesRef.current;
      const dt = clamp((now - last) / 1000, 0, 0.1);
      last = now;
      if (!v.paused && !reduceRef.current) {
        phaseRef.current += dt * num(v.speed, 1);
      }
      draw();
      if (!reduceRef.current) raf = requestAnimationFrame(frame);
    };
    raf = requestAnimationFrame(frame);
    return () => {
      if (raf) cancelAnimationFrame(raf);
    };
  }, []);

  return (
    <canvas
      ref={canvasRef}
      role="img"
      aria-label={String(values.label ?? "Border Beam")}
      data-testid="border-beam-canvas"
      style={{ width, height, display: "block" }}
    />
  );
}
