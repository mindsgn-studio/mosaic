import { useEffect, useRef, useState } from "react";
import { parseHex } from "../../lib/color";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);
const FADE = 400;

export function AuraLiftPreview({ values }: PreviewProps) {
  const width = num(values.width, 300);
  const height = num(values.height, 168);
  const radius = num(values.radius, 24);
  const duration = Math.max(200, num(values.duration, 2000));
  const speed = num(values.speed, 1);
  const paused = Boolean(values.paused);
  const reduce = useReducedMotion();
  const tint = parseHex(String(values.tintColor ?? "")) ?? [0.56, 0.84, 1];
  const label = String(values.label ?? "Aura Lift");

  const canvasRef = useRef<HTMLCanvasElement>(null);
  const [active, setActive] = useState(false);
  const state = useRef({ active: false, progress: 0, fade: 0, started: false, last: 0 });
  const wakeRef = useRef<() => void>(() => {});
  const valuesRef = useRef({ duration, speed, paused, tint, label, width, height, radius });
  valuesRef.current = { duration, speed, paused, tint, label, width, height, radius };

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext("2d");
    if (!ctx) return;
    let raf = 0;
    const st = state.current;
    const draw = () => {
      const v = valuesRef.current;
      const dpr = window.devicePixelRatio || 1;
      const W = v.width;
      const H = v.height;
      if (canvas.width !== Math.round(W * dpr) || canvas.height !== Math.round(H * dpr)) {
        canvas.width = Math.round(W * dpr);
        canvas.height = Math.round(H * dpr);
      }
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      ctx.clearRect(0, 0, W, H);
      const range = st.active ? Math.sin(clamp(st.progress, 0, 1) * Math.PI) : 0;
      const opacity = st.active ? (st.progress < 1 ? 1 : 1 - clamp(st.fade / FADE, 0, 1)) : 1;
      const [r, g, b] = v.tint;
      const rgba = (a: number) => `rgba(${Math.round(r * 255)},${Math.round(g * 255)},${Math.round(b * 255)},${clamp(a, 0, 1)})`;

      // Aura glow behind the card.
      if (range > 0.001) {
        ctx.save();
        ctx.shadowColor = rgba(0.6 * range * opacity);
        ctx.shadowBlur = 36 * range;
        ctx.shadowOffsetY = 6 * range;
        ctx.fillStyle = "#181c28";
        ctx.beginPath();
        ctx.roundRect(0, 0, W, H, v.radius);
        ctx.fill();
        ctx.restore();
      }

      const card = () => {
        ctx.beginPath();
        ctx.roundRect(0.5, 0.5, W - 1, H - 1, v.radius);
      };
      card();
      ctx.fillStyle = "rgba(24,28,40,0.9)";
      ctx.fill();

      const sheen = ctx.createLinearGradient(0, 0, 0, H);
      sheen.addColorStop(0, `rgba(255,255,255,${0.08 + 0.08 * range * opacity})`);
      sheen.addColorStop(1, "rgba(255,255,255,0)");
      card();
      ctx.fillStyle = sheen;
      ctx.fill();

      const tintFill = ctx.createLinearGradient(0, 0, W, H);
      tintFill.addColorStop(0, rgba(0.06 + 0.14 * range * opacity));
      tintFill.addColorStop(1, "rgba(0,0,0,0)");
      card();
      ctx.fillStyle = tintFill;
      ctx.fill();

      card();
      ctx.strokeStyle = `rgba(255,255,255,${0.15 + 0.47 * range * opacity})`;
      ctx.lineWidth = 1.2 + 1.6 * range;
      ctx.stroke();

      if (range > 0.001) {
        const ringY = H * (1 - 0.62 * range);
        ctx.strokeStyle = rgba(0.45 * range * opacity);
        ctx.lineWidth = 2;
        ctx.beginPath();
        ctx.roundRect(W * 0.12, ringY, W * 0.76, H * 0.36, (W * 0.76) / 2);
        ctx.stroke();
        ctx.fillStyle = `rgba(255,255,255,${0.08 * range * opacity})`;
        ctx.beginPath();
        ctx.roundRect(W * 0.06, ringY + H * 0.12, W * 0.88, H * 0.16, (H * 0.16) / 2);
        ctx.fill();
        ctx.fillStyle = `rgba(255,255,255,${0.35 * range * opacity})`;
        ctx.beginPath();
        ctx.roundRect(W * 0.2, 4, W * 0.6, 3, 2);
        ctx.fill();
      }

      ctx.fillStyle = `rgba(240,244,255,${0.95 - 0.18 * range})`;
      ctx.font = "600 20px system-ui, sans-serif";
      ctx.textAlign = "center";
      ctx.textBaseline = "middle";
      ctx.fillText(v.label, W / 2, H / 2 - 4 * range);
    };

    const frame = (now: number) => {
      raf = 0;
      const st2 = state.current;
      const v = valuesRef.current;
      if (!st2.started) {
        st2.started = true;
        st2.last = now;
      }
      const dt = clamp((now - st2.last) / 1000, 0, 0.1);
      st2.last = now;
      if (st2.active) {
        if (st2.progress < 1) {
          if (!v.paused && !reduce) st2.progress += (dt * 1000 * v.speed) / v.duration;
          if (st2.progress >= 1) st2.progress = 1;
        } else if (!v.paused && !reduce) {
          st2.fade += dt * 1000;
          if (st2.fade >= FADE) {
            st2.active = false;
            st2.progress = 0;
            st2.fade = 0;
            setActive(false);
          }
        }
      }
      draw();
      if (st2.active) raf = requestAnimationFrame(frame);
    };

    const wake = () => {
      if (!raf) raf = requestAnimationFrame(frame);
    };
    if (st.active) wake();
    const start = () => {
      if (reduce) return;
      if (state.current.active) return;
      state.current.active = true;
      state.current.progress = 0;
      state.current.fade = 0;
      state.current.last = performance.now();
      state.current.started = true;
      setActive(true);
      wake();
    };
    const target = canvas.parentElement;
    target?.addEventListener("pointerdown", start);
    draw();
    wakeRef.current = wake;
    return () => {
      target?.removeEventListener("pointerdown", start);
      if (raf) cancelAnimationFrame(raf);
      wakeRef.current = () => {};
    };
  }, [reduce]);

  useEffect(() => {
    wakeRef.current();
  }, [values]);

  const trigger = () => {
    if (reduce) return;
    const st = state.current;
    if (st.active) return;
    st.active = true;
    st.progress = 0;
    st.fade = 0;
    st.last = performance.now();
    st.started = true;
    setActive(true);
    wakeRef.current();
  };

  return (
    <div
      role="button"
      aria-label={label}
      data-testid="aura-lift-preview"
      data-active={active}
      onClick={trigger}
      style={{ width, height, cursor: "pointer", display: "inline-block" }}
    >
      <canvas ref={canvasRef} data-testid="aura-lift-canvas" style={{ width, height, display: "block" }} />
    </div>
  );
}
