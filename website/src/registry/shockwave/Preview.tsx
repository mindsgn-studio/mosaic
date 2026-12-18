import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createShockwave, type ShockwaveHandle, type ShockwaveParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): ShockwaveParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    duration: Number(values.duration),
    originX: Number(values.originX),
    originY: Number(values.originY),
    shockStrength: Number(values.shockStrength),
    lensingSpread: Number(values.lensingSpread),
    to: Boolean(values.to),
    speed: Number(values.speed),
    // A visitor who asks for less motion still gets the final image, with the transition frozen.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function ShockwavePreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const wave = useRef<ShockwaveHandle | null>(null);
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
      const handle = createShockwave(el, latest.current);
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
      aria-label="Shockwave"
      data-testid="shockwave-canvas"
      style={{ width: params.width, height: params.height, borderRadius: 16 }}
    />
  );
}
