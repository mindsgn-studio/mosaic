import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createEnergyOrb, type EnergyOrbHandle, type EnergyOrbParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): EnergyOrbParams {
  // As in the Go: a colour that is unset falls back, the second and third to
  // the first.
  const color0 = String(values.color0);
  return {
    width: Number(values.width),
    height: Number(values.height),
    intensity: Number(values.intensity),
    glowRadius: Number(values.glowRadius),
    color0,
    color1: String(values.color1) || color0,
    color2: String(values.color2) || color0,
    speed: Number(values.speed),
    // A visitor who asks for less motion gets a still orb, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function EnergyOrbPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const orb = useRef<EnergyOrbHandle | null>(null);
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
      const handle = createEnergyOrb(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      orb.current = handle;
      return () => {
        handle.destroy();
        orb.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    orb.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Energy Orb"
      data-testid="energy-orb-canvas"
      style={{ width: Number(values.width), height: Number(values.height) }}
    />
  );
}
