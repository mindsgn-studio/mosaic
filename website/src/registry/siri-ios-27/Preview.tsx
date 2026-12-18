import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createSiri, type SiriHandle, type SiriParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): SiriParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    speed: Number(values.speed),
    level: Number(values.level),
    amplitude: Number(values.amplitude),
    thickness: Number(values.thickness),
    strandCount: Number(values.strandCount),
    hueShift: Number(values.hueShift),
    exposure: Number(values.exposure),
    colors: [0, 1, 2].map((i) => String(values[`color${i}`] ?? "")),
    // A visitor who asks for less motion gets a still wave, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function SiriIOS27Preview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const wave = useRef<SiriHandle | null>(null);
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
      const handle = createSiri(el, latest.current);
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
    <div
      style={{
        width: params.width,
        height: params.height,
        borderRadius: 20,
        overflow: "hidden",
        background: "#050509",
      }}
    >
      <canvas
        ref={canvas}
        role="img"
        aria-label="Siri iOS 27"
        data-testid="siri-canvas"
        style={{ width: params.width, height: params.height, display: "block" }}
      />
    </div>
  );
}
