import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createAurora, type AuroraHandle, type AuroraParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): AuroraParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    color0: String(values.auroraColor0),
    color1: String(values.auroraColor1),
    color2: String(values.auroraColor2),
    skyTop: String(values.skyTop),
    skyBottom: String(values.skyBottom),
    speed: Number(values.speed),
    intensity: Number(values.intensity),
    dirX: Number(values.waveDirectionX),
    dirY: Number(values.waveDirectionY),
    // A visitor who asks for less motion gets a still aurora, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function AuroraPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const aurora = useRef<AuroraHandle | null>(null);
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
      const handle = createAurora(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      aurora.current = handle;
      return () => {
        handle.destroy();
        aurora.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    aurora.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Aurora"
      data-testid="aurora-canvas"
      style={{ width: Number(values.width), height: Number(values.height) }}
    />
  );
}
