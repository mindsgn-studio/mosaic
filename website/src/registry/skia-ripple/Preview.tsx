import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createRipple, type RippleHandle, type RippleParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): RippleParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    amplitude: Number(values.amplitude),
    frequency: Number(values.frequency),
    decay: Number(values.decay),
    speed: Number(values.speed),
    duration: Number(values.duration),
    borderRadius: Number(values.borderRadius),
    // A visitor who asks for less motion gets a still card, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function SkiaRipplePreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const card = useRef<RippleHandle | null>(null);
  const [failed, setFailed] = useState<string | null>(null);
  const reduce = useReducedMotion();
  const params = toParams(values, reduce);
  const key = JSON.stringify(params);
  const latest = useRef(params);
  latest.current = params;

  useEffect(() => {
    const el = canvas.current;
    if (!el) return;
    try {
      const handle = createRipple(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      card.current = handle;
      return () => {
        handle.destroy();
        card.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    card.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Skia Ripple. Click to send a ripple."
      data-testid="skia-ripple-canvas"
      onPointerDown={(e) => {
        const rect = e.currentTarget.getBoundingClientRect();
        const x = ((e.clientX - rect.left) * params.width) / Math.max(rect.width, 1);
        const y = ((e.clientY - rect.top) * params.height) / Math.max(rect.height, 1);
        card.current?.tap(x, y);
      }}
      style={{ width: params.width, height: params.height, borderRadius: params.borderRadius, cursor: "pointer" }}
    />
  );
}
