import { parseHex } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface GrainyParams {
  width: number;
  height: number;
  /** At least one colour, in order. */
  colors: string[];
  speed: number;
  amplitude: number;
  grain: number;
  grainSize: number;
  grainEnabled: boolean;
  brightness: number;
  paused: boolean;
}

export interface GrainyHandle {
  set(params: GrainyParams): void;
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

/** Draws the gradient on a canvas, or returns null where the browser has no WebGL 2. Throws if the shader does not compile. */
export function createGrainy(canvas: HTMLCanvasElement, initial: GrainyParams): GrainyHandle | null {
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
    color0: u("u_color0"), color1: u("u_color1"), color2: u("u_color2"), color3: u("u_color3"), color4: u("u_color4"),
    count: u("u_count"), amplitude: u("u_amplitude"), grain: u("u_grain"), grainSize: u("u_grainSize"),
    grainEnabled: u("u_grainEnabled"), brightness: u("u_brightness"),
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
    const slots = [U.color0, U.color1, U.color2, U.color3, U.color4];
    slots.forEach((slot, i) => gl.uniform3fv(slot, parseHex(params.colors[i] ?? "") ?? [0, 0, 0]));
    gl.uniform1f(U.count, params.colors.length);
    gl.uniform1f(U.amplitude, params.amplitude);
    gl.uniform1f(U.grain, params.grain);
    gl.uniform1f(U.grainSize, params.grainSize);
    gl.uniform1f(U.grainEnabled, params.grainEnabled ? 1 : 0);
    gl.uniform1f(U.brightness, params.brightness);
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
