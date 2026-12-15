import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createChromeBackdrop, type ChromeBackdropHandle, type ChromeBackdropParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): ChromeBackdropParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    variant: Number(values.variant),
    accent: String(values.accentColor),
    base: String(values.baseColor),
    baseOpacity: Number(values.baseOpacity),
    intensity: Number(values.intensity),
    grain: Number(values.grain),
    speed: Number(values.speed),
    // A visitor who asks for less motion gets a still backdrop, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function ChromeBackdropPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const backdrop = useRef<ChromeBackdropHandle | null>(null);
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
      const handle = createChromeBackdrop(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      backdrop.current = handle;
      return () => {
        handle.destroy();
        backdrop.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    backdrop.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Chrome Backdrop"
      data-testid="chrome-backdrop-canvas"
      style={{
        width: Number(values.width),
        height: Number(values.height),
        borderRadius: Number(values.borderRadius),
      }}
    />
  );
}
