import { useEffect, useState } from "react";
import type { PreviewProps } from "../types";
import { useReducedMotion } from "../../lib/useReducedMotion";

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);
const interp = (t: number, pts: number[], vals: number[]): number => {
  if (t <= pts[0]) return vals[0];
  for (let i = 1; i < pts.length; i++) {
    if (t <= pts[i]) {
      const f = (t - pts[i - 1]) / (pts[i] - pts[i - 1]);
      return vals[i - 1] + (vals[i] - vals[i - 1]) * f;
    }
  }
  return vals[vals.length - 1];
};

export function HamburgerPreview({ values }: PreviewProps) {
  const size = num(values.size, 54);
  const color = String(values.color);
  const rawStroke = num(values.strokeWidth, 0);
  const rawLine = num(values.lineWidth, 0);
  const rawGap = num(values.lineGap, 0);
  const speed = num(values.speed, 1);
  const paused = Boolean(values.paused);
  const reduce = useReducedMotion();
  const stroke = rawStroke > 0 ? rawStroke : size * 0.04;
  const lineWidth = rawLine > 0 ? rawLine : size * 0.75;
  const gap = rawGap > 0 ? rawGap : size * 0.25;

  const progressProp = clamp(num(values.progress, 0), 0, 1);
  const [progress, setProgress] = useState(progressProp);
  const [open, setOpen] = useState(progressProp > 0.5);
  const [prevProp, setPrevProp] = useState(progressProp);
  useEffect(() => {
    if (progressProp !== prevProp) {
      setPrevProp(progressProp);
      setProgress(progressProp);
      setOpen(progressProp > 0.5);
    }
  }, [progressProp, prevProp]);

  const p = clamp(progress, 0, 1);
  const blur = interp(p, [0, 0.3, 0.6, 1], [0, 2.5, 9.5, 0]);
  const duration = paused || reduce ? 0 : Math.round(420 / Math.max(speed, 0.01));
  const transition = duration === 0 ? "none" : `transform ${duration}ms cubic-bezier(0.34, 1.56, 0.64, 1), opacity ${duration}ms ease, filter ${duration}ms ease`;
  const filter = blur > 0.01 ? `blur(${blur}px)` : "none";
  const lineStyle = {
    position: "absolute" as const,
    left: "50%" as const,
    top: "50%" as const,
    width: lineWidth,
    height: stroke,
    marginLeft: -lineWidth / 2,
    marginTop: -stroke / 2,
    borderRadius: stroke,
    background: color,
    boxShadow: `0 0 8px ${color}`,
    transition,
    filter,
  };

  return (
    <div
      data-testid="hamburger-preview"
      data-open={open}
      data-progress={p}
      role="button"
      aria-label="Menu"
      aria-pressed={open}
      style={{ width: size, height: size, position: "relative", cursor: "pointer" }}
      onClick={() => {
        const next = !open;
        setOpen(next);
        setProgress(next ? 1 : 0);
      }}
    >
      <span
        data-testid="hamburger-top"
        style={{
          ...lineStyle,
          transform: `translateY(${-gap * (1 - p)}px) rotate(${45 * p}deg)`,
        }}
      />
      <span
        data-testid="hamburger-middle"
        style={{
          ...lineStyle,
          opacity: p >= 0.9 ? 0 : 1 - p / 0.9,
        }}
      />
      <span
        data-testid="hamburger-bottom"
        style={{
          ...lineStyle,
          transform: `translateY(${gap * (1 - p)}px) rotate(${-45 * p}deg)`,
        }}
      />
    </div>
  );
}
