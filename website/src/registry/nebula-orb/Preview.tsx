import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createOrb, type OrbHandle, type OrbParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): OrbParams {
  return {
    color: String(values.color),
    highlight: String(values.highlightColor),
    speed: Number(values.speed),
    turbulence: Number(values.turbulence),
    detail: Number(values.detail),
    contrast: Number(values.contrast),
    edge: Number(values.edgeSoftness),
    // A visitor who asks for less motion gets a still orb, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function NebulaOrbPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const orb = useRef<OrbHandle | null>(null);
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
      const handle = createOrb(el, latest.current);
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
  const size = Number(values.size);
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Nebula Orb"
      data-testid="orb-canvas"
      style={{ width: size, height: size }}
    />
  );
}
