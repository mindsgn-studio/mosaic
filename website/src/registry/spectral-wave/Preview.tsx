import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createWave, type WaveHandle, type WaveParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): WaveParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    borderRadius: Number(values.borderRadius),
    iterations: Number(values.iterations),
    scale: Number(values.scale),
    wavelengthOffset: Number(values.wavelengthOffset),
    wavelengthRange: Number(values.wavelengthRange),
    speed: Number(values.speed),
    timeScale: Number(values.timeScale),
    borderWidth: Number(values.borderWidth),
    borderColor: String(values.borderColor),
    borderGlow: Number(values.borderGlow),
    glowRadius: Number(values.glowRadius),
    brightness: Number(values.brightness),
    color0: String(values.color0),
    color1: String(values.color1),
    color2: String(values.color2),
    // A visitor who asks for less motion gets a still wave, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function SpectralWavePreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const wave = useRef<WaveHandle | null>(null);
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
      const handle = createWave(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      wave.current = handle;
      return () => {
        handle.destroy();
        wave.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    wave.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Spectral Wave"
      data-testid="wave-canvas"
      style={{ width: Number(values.width), height: Number(values.height) }}
    />
  );
}
