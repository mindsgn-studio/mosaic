import { parseHex } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface ChromeBackdropParams {
  width: number;
  height: number;
  variant: number;
  accent: string;
  base: string;
  baseOpacity: number;
  intensity: number;
  grain: number;
  speed: number;
  paused: boolean;
}

export interface ChromeBackdropHandle {
  set(params: ChromeBackdropParams): void;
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

/** Draws the chrome backdrop on a canvas, or returns null where the browser has no WebGL 2. Throws if the shader does not compile. */
export function createChromeBackdrop(canvas: HTMLCanvasElement, initial: ChromeBackdropParams): ChromeBackdropHandle | null {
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
    res: u("u_res"), aspect: u("u_aspect"), time: u("u_time"),
    variant: u("u_variant"), intensity: u("u_intensity"), grain: u("u_grain"),
    baseOpacity: u("u_baseOpacity"), accent: u("u_accent"), base: u("u_base"),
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
    gl.uniform1f(U.aspect, Math.max(1, w) / Math.max(1, h));
    gl.uniform1f(U.time, phase);
    gl.uniform1f(U.variant, params.variant);
    gl.uniform1f(U.intensity, params.intensity);
    gl.uniform1f(U.grain, params.grain);
    gl.uniform1f(U.baseOpacity, params.baseOpacity);
    gl.uniform3fv(U.accent, parseHex(params.accent) ?? [0.1, 0.34, 0.4]);
    gl.uniform3fv(U.base, parseHex(params.base) ?? [0.03, 0.06, 0.08]);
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
