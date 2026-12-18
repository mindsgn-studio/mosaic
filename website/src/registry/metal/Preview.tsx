import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createMetal, type MetalHandle, type MetalParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): MetalParams {
  const width = Number(values.width);
  const height = Number(values.height);
  const borderWidth = Number(values.borderWidth);
  const glow = Number(values.glow);
  const bleed = glow > 0 ? Math.max(borderWidth * 4, 8) : 0;
  const radius = Math.max(Math.min(Number(values.borderRadius), Math.min(width, height) / 2), 0);
  return {
    width,
    height,
    bleed,
    radius,
    borderWidth,
    softness: Number(values.softness),
    opacity: Number(values.opacity),
    glow,
    sheen: Number(values.sheen),
    speed: Number(values.speed),
    bands: Number(values.bands),
    sharpness: Number(values.sharpness),
    distortion: Number(values.distortion),
    noiseScale: Number(values.noiseScale),
    bevel: Number(values.bevel),
    contrast: Number(values.contrast),
    direction: Number(values.direction),
    colors: [0, 1, 2, 3, 4, 5].map((i) => String(values[`color${i}`] ?? "")),
    // A visitor who asks for less motion gets a still border, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function MetalPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const ring = useRef<MetalHandle | null>(null);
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
      const handle = createMetal(el, latest.current);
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
  const w = params.width + params.bleed * 2;
  const h = params.height + params.bleed * 2;
  return (
    <div style={{ position: "relative", width: w, height: h }}>
      <div
        aria-hidden="true"
        style={{
          position: "absolute",
          left: params.bleed,
          top: params.bleed,
          width: params.width,
          height: params.height,
          borderRadius: params.radius,
          background: "radial-gradient(circle at 35% 28%, #262636, #101018 70%)",
        }}
      />
      <canvas
        ref={canvas}
        role="img"
        aria-label="Metal"
        data-testid="metal-canvas"
        style={{ position: "absolute", left: 0, top: 0, width: w, height: h }}
      />
    </div>
  );
}
