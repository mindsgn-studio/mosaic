import { parseHex, type RGB } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface MetalParams {
  width: number;
  height: number;
  bleed: number;
  radius: number;
  borderWidth: number;
  softness: number;
  opacity: number;
  glow: number;
  sheen: number;
  speed: number;
  bands: number;
  sharpness: number;
  distortion: number;
  noiseScale: number;
  bevel: number;
  contrast: number;
  direction: number;
  colors: string[];
  paused: boolean;
}

export interface MetalHandle {
  set(params: MetalParams): void;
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

const FALLBACK: RGB[] = [
  [0.16, 0.19, 0.29], [0.62, 0.91, 1], [1, 1, 1],
  [1, 0.76, 0.85], [0.56, 0.48, 0.84], [0.17, 0.15, 0.25],
];

/** Draws the metal border on a canvas, or returns null where the browser has no WebGL 2. */
export function createMetal(canvas: HTMLCanvasElement, initial: MetalParams): MetalHandle | null {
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
    bw: u("u_bw"), rad: u("u_rad"), soft: u("u_soft"), opacity: u("u_opacity"),
    glow: u("u_glow"), sheen: u("u_sheen"), bands: u("u_bands"), sharp: u("u_sharp"),
    dist: u("u_dist"), noise: u("u_noise"), bevel: u("u_bevel"), contrast: u("u_contrast"),
    dir: u("u_dir"),
    c: [u("u_c0"), u("u_c1"), u("u_c2"), u("u_c3"), u("u_c4"), u("u_c5")],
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
    gl.uniform1f(U.bw, params.borderWidth);
    gl.uniform1f(U.rad, params.radius);
    gl.uniform1f(U.soft, params.softness);
    gl.uniform1f(U.opacity, params.opacity);
    gl.uniform1f(U.glow, params.glow);
    gl.uniform1f(U.sheen, params.sheen);
    gl.uniform1f(U.bands, params.bands);
    gl.uniform1f(U.sharp, params.sharpness);
    gl.uniform1f(U.dist, params.distortion);
    gl.uniform1f(U.noise, params.noiseScale);
    gl.uniform1f(U.bevel, params.bevel);
    gl.uniform1f(U.contrast, params.contrast);
    gl.uniform1f(U.dir, (params.direction * Math.PI) / 180);
    for (let i = 0; i < 6; i++) {
      const c = parseHex(params.colors[i] ?? "") ?? FALLBACK[i]!;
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
