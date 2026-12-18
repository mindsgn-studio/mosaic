import { useEffect, useRef, useState } from "react";
import type { PreviewProps } from "../types";
import { useReducedMotion } from "../../lib/useReducedMotion";

const num = (v: unknown, fallback: number): number => {
  const n = Number(v);
  return Number.isFinite(n) ? n : fallback;
};
const clamp = (v: number, lo: number, hi: number): number => Math.min(Math.max(v, lo), hi);
const decay = (x: number): number => (x <= 0 ? 0 : 80 * Math.log(1 + x / 80));

export function ElasticSliderPreview({ values }: PreviewProps) {
  const width = num(values.width, 240);
  const min = num(values.min, 0);
  const max = Math.max(num(values.max, 100), min + 1);
  const step = Math.max(0.01, num(values.step, 1));
  const stepped = Boolean(values.isStepped);
  const paused = Boolean(values.paused);
  const reduce = useReducedMotion();
  const trackColor = String(values.trackColor);
  const fillColor = String(values.fillColor);
  const iconColor = String(values.iconColor);

  const [value, setValue] = useState(num(values.value, 50));
  const [dragging, setDragging] = useState(false);
  const [region, setRegion] = useState<-1 | 0 | 1>(0);
  const [overflow, setOverflow] = useState(0);
  const [side, setSide] = useState(0);
  const trackRef = useRef<HTMLDivElement>(null);

  const propValue = num(values.value, 50);
  const prevProp = useRef(propValue);
  useEffect(() => {
    if (propValue !== prevProp.current) {
      prevProp.current = propValue;
      if (!dragging) setValue(propValue);
    }
  }, [propValue, dragging]);

  useEffect(() => {
    if (!dragging) {
      setOverflow(0);
      setRegion(0);
      setSide(0);
    }
  }, [dragging]);

  const snap = (v: number): number => {
    if (stepped) v = min + Math.round((v - min) / step) * step;
    return clamp(v, min, max);
  };

  const updateFromX = (clientX: number) => {
    const el = trackRef.current;
    if (!el) return;
    const rect = el.getBoundingClientRect();
    const rel = clientX - rect.left;
    const next = snap(min + (rel / Math.max(rect.width, 1)) * (max - min));
    setValue(next);
    if (rel < 0) {
      setRegion(-1);
      setSide(1);
      setOverflow(decay(-rel));
    } else if (rel > rect.width) {
      setRegion(1);
      setSide(-1);
      setOverflow(decay(rel - rect.width));
    } else {
      setRegion(0);
      setSide(0);
      setOverflow(0);
    }
  };

  const trackW = Math.max(width - 88, 20);
  const scale = dragging ? 1.2 : 1;
  const height = 6 + 6 * clamp((scale - 1) / 0.2, 0, 1);
  const scaleX = 1 + overflow / trackW;
  const expansion = trackW * (scaleX - 1);
  const tx = region < 0 ? -expansion / 4 : region > 0 ? expansion / 4 : 0;
  const frac = clamp((value - min) / (max - min), 0, 1);
  const transition = reduce || dragging ? "none" : `transform 320ms cubic-bezier(0.34, 1.56, 0.64, 1), height 180ms`;
  const leadingScale = 1 + 0.4 * Math.max(0, side);
  const trailingScale = 1 + 0.4 * Math.max(0, -side);

  return (
    <div
      data-testid="elastic-slider-preview"
      data-value={Math.round(value)}
      style={{
        width,
        height: 84,
        position: "relative",
        userSelect: "none",
        touchAction: "none",
        opacity: paused ? 0.85 : 1,
      }}
    >
      <span
        aria-hidden
        data-testid="elastic-leading"
        style={{
          position: "absolute",
          left: 4,
          top: 30 - 12,
          width: 24,
          height: 24,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          color: iconColor,
          fontSize: 18,
          fontWeight: 500,
          transform: `translateX(${region < 0 ? -overflow / scale : 0}px) scale(${leadingScale})`,
          transition,
        }}
      >
        −
      </span>
      <span
        aria-hidden
        data-testid="elastic-trailing"
        style={{
          position: "absolute",
          right: 4,
          top: 30 - 12,
          width: 24,
          height: 24,
          display: "flex",
          alignItems: "center",
          justifyContent: "center",
          color: iconColor,
          fontSize: 18,
          fontWeight: 500,
          transform: `translateX(${region > 0 ? overflow / scale : 0}px) scale(${trailingScale})`,
          transition,
        }}
      >
        +
      </span>
      <div
        ref={trackRef}
        data-testid="elastic-slider-track"
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId);
          setDragging(true);
          updateFromX(e.clientX);
        }}
        onPointerMove={(e) => {
          if (dragging) updateFromX(e.clientX);
        }}
        onPointerUp={(e) => {
          e.currentTarget.releasePointerCapture(e.pointerId);
          setDragging(false);
        }}
        onPointerCancel={() => setDragging(false)}
        style={{
          position: "absolute",
          left: 44,
          width: trackW,
          top: 30 - height / 2,
          height,
          cursor: "pointer",
          transform: `translateX(${tx}px) scaleX(${scaleX})`,
          transition,
        }}
      >
        <div style={{ position: "absolute", inset: 0, borderRadius: 999, background: trackColor, zIndex: 0 }} />
        <div
          data-testid="elastic-slider-fill"
          style={{
            position: "absolute",
            inset: 0,
            width: `${frac * 100}%`,
            borderRadius: 999,
            background: fillColor,
            zIndex: 1,
          }}
        />
      </div>
      <div
        data-testid="elastic-slider-value"
        style={{
          position: "absolute",
          left: 0,
          right: 0,
          top: 70 - 9,
          textAlign: "center",
          color: "#9CA3AF",
          fontSize: 12,
          fontWeight: 500,
          letterSpacing: 0.5,
        }}
      >
        {Math.round(value)}
      </div>
    </div>
  );
}
