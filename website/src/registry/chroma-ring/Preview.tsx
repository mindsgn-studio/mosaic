import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createChromaRing, type ChromaRingHandle, type ChromaRingParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): ChromaRingParams {
  const height = Number(values.height);
  const radius = Number(values.borderRadius);
  return {
    width: Number(values.width),
    height,
    // -1 is reacticx's "unset": half the height.
    borderRadius: radius < 0 ? height / 2 : radius,
    borderWidth: Number(values.borderWidth),
    speed: Number(values.speed),
    base: String(values.base),
    glow: String(values.glow),
    background: String(values.background),
    // A visitor who asks for less motion gets a still ring, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function ChromaRingPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const ring = useRef<ChromaRingHandle | null>(null);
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
      const handle = createChromaRing(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      ring.current = handle;
      return () => {
        handle.destroy();
        ring.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    ring.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Chroma Ring"
      data-testid="chroma-ring-canvas"
      style={{ width: Number(values.width), height: Number(values.height) }}
    />
  );
}
