import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createGrainy, type GrainyHandle, type GrainyParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): GrainyParams {
  const colors = ["color0", "color1", "color2", "color3", "color4"]
    .map((key) => String(values[key] ?? ""))
    .filter((color) => color !== "");
  return {
    width: Number(values.width),
    height: Number(values.height),
    colors: colors.length ? colors : ["#5b0bb5"],
    speed: Number(values.speed),
    amplitude: Number(values.amplitude),
    grain: Number(values.grainIntensity),
    grainSize: Number(values.grainSize),
    grainEnabled: Boolean(values.grainEnabled),
    brightness: Number(values.brightness),
    // A visitor who asks for less motion gets a still gradient, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function GrainyGradientPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const grainy = useRef<GrainyHandle | null>(null);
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
      const handle = createGrainy(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      grainy.current = handle;
      return () => {
        handle.destroy();
        grainy.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    grainy.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Grainy Gradient"
      data-testid="grainy-canvas"
      style={{ width: Number(values.width), height: Number(values.height) }}
    />
  );
}
