import { parseHex, type RGB } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface OrbParams {
  width: number;
  height: number;
  /** Hue rotation of the three colours, in degrees. */
  colorShift: number;
  /** Distortion of the orb's surface. */
  intensity: number;
  background: string;
  color1: string;
  color2: string;
  color3: string;
  speed: number;
  paused: boolean;
}

export interface OrbHandle {
  set(params: OrbParams): void;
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

const BLACK: RGB = [0, 0, 0];

/** Draws the orb on a canvas, or returns null where the browser has no WebGL 2. Throws if the shader does not compile. */
export function createOrb(canvas: HTMLCanvasElement, initial: OrbParams): OrbHandle | null {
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
    res: u("u_res"), dpr: u("u_dpr"), time: u("u_time"), colorShift: u("u_colorShift"),
    distortion: u("u_distortion"), bg: u("u_bgColor"), c1: u("u_orbColor1"),
    c2: u("u_orbColor2"), c3: u("u_orbColor3"),
  };

  let params = initial;
  const clock = new PhaseClock();
  let phase = 0;
  let raf = 0;
  let visible = true;
  let destroyed = false;

  const draw = () => {
    const dpr = window.devicePixelRatio || 1;
    const cssW = Math.max(1, canvas.clientWidth || params.width);
    const cssH = Math.max(1, canvas.clientHeight || params.height);
    const w = Math.max(1, Math.round(cssW * dpr));
    const h = Math.max(1, Math.round(cssH * dpr));
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
    }
    gl.viewport(0, 0, w, h);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.uniform2f(U.res, cssW, cssH);
    gl.uniform1f(U.dpr, dpr);
    gl.uniform1f(U.time, phase);
    gl.uniform1f(U.colorShift, params.colorShift);
    gl.uniform1f(U.distortion, params.intensity);
    gl.uniform3fv(U.bg, parseHex(params.background) ?? BLACK);
    gl.uniform3fv(U.c1, parseHex(params.color1) ?? [0.61, 0.26, 1]);
    gl.uniform3fv(U.c2, parseHex(params.color2) ?? [0.3, 0.76, 0.91]);
    gl.uniform3fv(U.c3, parseHex(params.color3) ?? [0.06, 0.08, 0.6]);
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
