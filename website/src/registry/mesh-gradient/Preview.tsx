import { useEffect, useRef, useState } from "react";
import { useReducedMotion } from "../../lib/useReducedMotion";
import type { PreviewProps } from "../types";
import { createMesh, type MeshHandle, type MeshParams } from "./webgl";

export function toParams(values: PreviewProps["values"], reduceMotion: boolean): MeshParams {
  return {
    width: Number(values.width),
    height: Number(values.height),
    colors: ["color0", "color1", "color2", "color3"].map((key) => String(values[key] ?? "")),
    speed: Number(values.speed),
    noise: Number(values.noise),
    blur: Number(values.blur),
    contrast: Number(values.contrast),
    // A visitor who asks for less motion gets a still gradient, whatever the switch says.
    paused: Boolean(values.paused) || reduceMotion,
  };
}

export function MeshGradientPreview({ values }: PreviewProps) {
  const canvas = useRef<HTMLCanvasElement>(null);
  const mesh = useRef<MeshHandle | null>(null);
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
      const handle = createMesh(el, latest.current);
      if (!handle) {
        setFailed("This browser has no WebGL 2, so the preview can't draw.");
        return;
      }
      mesh.current = handle;
      return () => {
        handle.destroy();
        mesh.current = null;
      };
    } catch (e) {
      console.error(e);
      setFailed("The preview shader failed to compile.");
    }
  }, []);

  useEffect(() => {
    mesh.current?.set(latest.current);
  }, [key]);

  if (failed) return <p role="status" className="note">{failed}</p>;
  return (
    <canvas
      ref={canvas}
      role="img"
      aria-label="Mesh Gradient"
      data-testid="mesh-canvas"
      style={{ width: Number(values.width), height: Number(values.height) }}
    />
  );
}
