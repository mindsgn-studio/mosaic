import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createScrawler, type ScrawlerHandle, type ScrawlerParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): ScrawlerParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    duration: Number(values.duration),
    amplitude: Number(values.amplitude),
    waves: Number(values.waves),
    colorSeparation: Number(values.colorSeparation),
    index: Number(values.index),
    speed: Number(values.speed),
    // A visitor who asks for less motion gets the final image, with the sweep frozen.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function WaveScrawlerPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const scrawler = useRef<ScrawlerHandle | null>(null);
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
      const handle = createScrawler(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      scrawler.current = handle;
      return () => {
        handle.destroy();
        scrawler.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    scrawler.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Wave Scrawler"
      data-testid="wave-scrawler-canvas"
      style={{ width: params.width, height: params.height, borderRadius: 16 }}
    />
  );
}
