import { parseHex, type RGB } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface SiriParams {
  width: number;
  height: number;
  speed: number;
  level: number;
  amplitude: number;
  thickness: number;
  strandCount: number;
  hueShift: number;
  exposure: number;
  colors: string[];
  paused: boolean;
}

export interface SiriHandle {
  set(params: SiriParams): void;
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

const DEFAULTS: RGB[] = [
  [0, 0.776, 1], [0, 0.447, 1], [0, 1, 0.639],
];

/** Draws the Siri iOS 27 wave on a canvas, or returns null where the browser has no WebGL 2. */
export function createSiri(canvas: HTMLCanvasElement, initial: SiriParams): SiriHandle | null {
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
    res: u("u_res"), time: u("u_time"), level: u("u_level"), amp: u("u_amp"),
    thick: u("u_thick"), hue: u("u_hue"), exposure: u("u_exposure"),
    strands: u("u_strands"), usePal: u("u_usePal"),
    c: [u("u_c0"), u("u_c1"), u("u_c2")],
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
    gl.uniform2f(U.res, w / dpr, h / dpr);
    gl.uniform1f(U.time, phase);
    gl.uniform1f(U.level, params.level);
    gl.uniform1f(U.amp, params.amplitude);
    gl.uniform1f(U.thick, params.thickness);
    gl.uniform1f(U.hue, params.hueShift);
    gl.uniform1f(U.exposure, params.exposure);
    gl.uniform1f(U.strands, params.strandCount);
    const custom = params.colors.some((c) => c !== "");
    gl.uniform1f(U.usePal, custom ? 1 : 0);
    for (let i = 0; i < 3; i++) {
      const raw = params.colors[i] || "";
      const c = parseHex(raw) ?? DEFAULTS[i]!;
      gl.uniform3fv(U.c[i]!, c);
    }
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
