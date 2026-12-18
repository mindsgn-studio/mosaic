import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createApple, type AppleHandle, type AppleParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): AppleParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    speed: Number(values.speed),
    intensity: Number(values.intensity),
    waveSpeed: Number(values.waveSpeed),
    waveStrength: Number(values.waveStrength),
    waveOriginX: Number(values.waveOriginX),
    waveOriginY: Number(values.waveOriginY),
    noiseScale: Number(values.noiseScale),
    noiseSpeed: Number(values.noiseSpeed),
    noiseStrength: Number(values.noiseStrength),
    glowSpeed: Number(values.glowSpeed),
    glowSaturation: Number(values.glowSaturation),
    glowLightness: Number(values.glowLightness),
    shimmerAmount: Number(values.shimmerAmount),
    shimmerSpeed: Number(values.shimmerSpeed),
    borderMargin: Number(values.borderMargin),
    borderSpread: Number(values.borderSpread),
    borderRadius: Number(values.borderRadius),
    colors: [0, 1, 2].map((i) => String(values[`color${i}`] ?? "")),
    // A visitor who asks for less motion gets a still overlay, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function AppleIntelligencePreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const overlay = useRef<AppleHandle | null>(null);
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
      const handle = createApple(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      overlay.current = handle;
      return () => {
        handle.destroy();
        overlay.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    overlay.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Apple Intelligence"
      data-testid="apple-intelligence-canvas"
      style={{ width: params.width, height: params.height }}
    />
  );
}
