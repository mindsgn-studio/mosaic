import { parseHex, type RGB } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface WaveParams {
  width: number;
  height: number;
  borderRadius: number;
  iterations: number;
  scale: number;
  wavelengthOffset: number;
  wavelengthRange: number;
  speed: number;
  timeScale: number;
  borderWidth: number;
  borderColor: string;
  borderGlow: number;
  glowRadius: number;
  brightness: number;
  /** All three set replaces the spectrum. */
  color0: string;
  color1: string;
  color2: string;
  paused: boolean;
}

export interface WaveHandle {
  set(params: WaveParams): void;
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

/** Draws the wave on a canvas, or returns null where the browser has no WebGL 2. Throws if the shader does not compile. */
export function createWave(canvas: HTMLCanvasElement, initial: WaveParams): WaveHandle | null {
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
    res: u("u_res"), dpr: u("u_dpr"), time: u("u_time"), iterations: u("u_iterations"),
    scale: u("u_scale"), offset: u("u_offset"), range: u("u_range"), radius: u("u_radius"),
    borderWidth: u("u_borderWidth"), borderColor: u("u_borderColor"), borderGlow: u("u_borderGlow"),
    glowRadius: u("u_glowRadius"), brightness: u("u_brightness"), useCustom: u("u_useCustom"),
    color0: u("u_color0"), color1: u("u_color1"), color2: u("u_color2"),
  };

  let params = initial;
  const clock = new PhaseClock();
  let phase = 0;
  let raf = 0;
  let visible = true;
  let destroyed = false;

  /** The three custom colours, if all are set and valid; else null. */
  const palette = (): [RGB, RGB, RGB] | null => {
    const a = parseHex(params.color0);
    const b = parseHex(params.color1);
    const c = parseHex(params.color2);
    return a && b && c ? [a, b, c] : null;
  };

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
    const border = parseHex(params.borderColor) ?? [0.75, 0.75, 0.75];
    const custom = palette();
    gl.viewport(0, 0, w, h);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.uniform2f(U.res, cssW, cssH);
    gl.uniform1f(U.dpr, dpr);
    gl.uniform1f(U.time, phase * params.timeScale);
    gl.uniform1f(U.iterations, params.iterations);
    gl.uniform1f(U.scale, params.scale);
    gl.uniform1f(U.offset, params.wavelengthOffset);
    gl.uniform1f(U.range, params.wavelengthRange);
    gl.uniform1f(U.radius, params.borderRadius);
    gl.uniform1f(U.borderWidth, params.borderWidth);
    gl.uniform3fv(U.borderColor, border);
    gl.uniform1f(U.borderGlow, params.borderGlow);
    gl.uniform1f(U.glowRadius, params.glowRadius);
    gl.uniform1f(U.brightness, params.brightness);
    gl.uniform1f(U.useCustom, custom ? 1 : 0);
    gl.uniform3fv(U.color0, custom?.[0] ?? [0, 0, 0]);
    gl.uniform3fv(U.color1, custom?.[1] ?? [0, 0, 0]);
    gl.uniform3fv(U.color2, custom?.[2] ?? [0, 0, 0]);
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
