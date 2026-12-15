import { parseHex } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface ChromaRingParams {
  width: number;
  height: number;
  /** Already resolved: the effective radius in DIPs, never -1. */
  borderRadius: number;
  borderWidth: number;
  speed: number;
  base: string;
  glow: string;
  background: string;
  paused: boolean;
}

export interface ChromaRingHandle {
  set(params: ChromaRingParams): void;
  destroy(): void;
}

function compile(gl: WebGL2RenderingContext, type: number, src: string): WebGLShader {
  const s = gl.createShader(type);
  if (!s) throw new Error("could not create a shader");
  gl.shaderSource(s, src);
  gl.compileShader(s);
  if (!gl.getShaderParameter(s, gl.COMPILE_STATUS)) throw new Error(gl.getShaderInfoLog(s) ?? "shader failed to compile");
  return s;
}

/** Draws the chroma ring on a canvas, or returns null where the browser has no WebGL 2. Throws if the shader does not compile. */
export function createChromaRing(canvas: HTMLCanvasElement, initial: ChromaRingParams): ChromaRingHandle | null {
  const gl = canvas.getContext("webgl2", { premultipliedAlpha: true, alpha: true, antialias: false });
  if (!gl) return null;

  const prog = gl.createProgram();
  const vs = compile(gl, gl.VERTEX_SHADER, VERT);
  const fs = compile(gl, gl.FRAGMENT_SHADER, FRAG);
  gl.attachShader(prog, vs);
  gl.attachShader(prog, fs);
  gl.linkProgram(prog);
  if (!gl.getProgramParameter(prog, gl.LINK_STATUS)) throw new Error(gl.getProgramInfoLog(prog) ?? "program failed to link");
  gl.useProgram(prog);
  const vao = gl.createVertexArray();
  gl.bindVertexArray(vao);
  const u = (name: string) => gl.getUniformLocation(prog, name);
  const U = {
    res: u("u_res"), time: u("u_time"),
    borderWidth: u("u_borderWidth"), borderRadius: u("u_borderRadius"),
    base: u("u_baseColor"), glow: u("u_glowColor"), background: u("u_background"),
  };

  let params = initial;
  const clock = new PhaseClock();
  let phase = 0;
  let raf = 0;
  let visible = true;
  let destroyed = false;

  const draw = () => {
    const dpr = window.devicePixelRatio || 1;
    const w = Math.max(1, Math.round(canvas.clientWidth * dpr));
    const h = Math.max(1, Math.round(canvas.clientHeight * dpr));
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
    }
    gl.viewport(0, 0, w, h);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.uniform2f(U.res, w, h);
    gl.uniform1f(U.time, phase);
    // The ring's sizes are in DIPs; the shader works in pixels.
    gl.uniform1f(U.borderWidth, params.borderWidth * dpr);
    gl.uniform1f(U.borderRadius, params.borderRadius * dpr);
    gl.uniform3fv(U.base, parseHex(params.base) ?? [0.2, 0.2, 0.25]);
    gl.uniform3fv(U.glow, parseHex(params.glow) ?? [0.75, 0.78, 0.88]);
    gl.uniform3fv(U.background, parseHex(params.background) ?? [0.04, 0.04, 0.04]);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  };
  const schedule = () => {
    if (!raf && visible && !params.paused && !destroyed) raf = requestAnimationFrame(frame);
  };
  function frame(now: number) {
    raf = 0;
    if (destroyed) return;
    phase = clock.advance(now, params.speed, params.paused);
    draw();
    schedule();
  }

  const io = "IntersectionObserver" in window
    ? new IntersectionObserver((entries) => {
        visible = entries[0]?.isIntersecting ?? true;
        if (visible) {
          clock.reset();
          schedule();
        }
      })
    : null;
  io?.observe(canvas);
  const ro = "ResizeObserver" in window ? new ResizeObserver(() => draw()) : null;
  ro?.observe(canvas);

  draw();
  schedule();
  return {
    set(next) {
      if (params.paused && !next.paused) clock.reset();
      params = next;
      draw();
      schedule();
    },
    destroy() {
      destroyed = true;
      if (raf) cancelAnimationFrame(raf);
      io?.disconnect();
      ro?.disconnect();
      gl.deleteProgram(prog);
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteVertexArray(vao);
    },
  };
}
