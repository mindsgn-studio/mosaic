import { parseHex, type RGB } from "../../lib/color";
import { PhaseClock } from "../../lib/clock";
import { FRAG, VERT } from "./shader";

export interface AppleParams {
  width: number;
  height: number;
  speed: number;
  intensity: number;
  waveSpeed: number;
  waveStrength: number;
  waveOriginX: number;
  waveOriginY: number;
  noiseScale: number;
  noiseSpeed: number;
  noiseStrength: number;
  glowSpeed: number;
  glowSaturation: number;
  glowLightness: number;
  shimmerAmount: number;
  shimmerSpeed: number;
  borderMargin: number;
  borderSpread: number;
  borderRadius: number;
  colors: string[];
  paused: boolean;
}

export interface AppleHandle {
  set(params: AppleParams): void;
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
  [1, 0.176, 0.333], [0.686, 0.322, 0.871], [0.039, 0.518, 1],
];

/** Draws the Apple Intelligence overlay on a canvas, or returns null where the browser has no WebGL 2. */
export function createApple(canvas: HTMLCanvasElement, initial: AppleParams): AppleHandle | null {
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
    res: u("u_res"), time: u("u_time"), intensity: u("u_intensity"),
    margin: u("u_margin"), excess: u("u_excess"), radius: u("u_radius"),
    wspeed: u("u_wspeed"), wstrength: u("u_wstrength"), worigin: u("u_worigin"),
    nscale: u("u_nscale"), nspeed: u("u_nspeed"), nstrength: u("u_nstrength"),
    gspeed: u("u_gspeed"), gsat: u("u_gsat"), glight: u("u_glight"),
    shimmer: u("u_shimmer"), sspeed: u("u_sspeed"), usePal: u("u_usePal"),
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
    gl.uniform1f(U.intensity, params.intensity);
    gl.uniform1f(U.margin, params.borderMargin);
    gl.uniform1f(U.excess, params.borderSpread);
    gl.uniform1f(U.radius, params.borderRadius);
    gl.uniform1f(U.wspeed, params.waveSpeed);
    gl.uniform1f(U.wstrength, params.waveStrength);
    gl.uniform2f(U.worigin, params.waveOriginX, params.waveOriginY);
    gl.uniform1f(U.nscale, params.noiseScale);
    gl.uniform1f(U.nspeed, params.noiseSpeed);
    gl.uniform1f(U.nstrength, params.noiseStrength);
    gl.uniform1f(U.gspeed, params.glowSpeed);
    gl.uniform1f(U.gsat, params.glowSaturation);
    gl.uniform1f(U.glight, params.glowLightness);
    gl.uniform1f(U.shimmer, params.shimmerAmount);
    gl.uniform1f(U.sspeed, params.shimmerSpeed);
    const custom = params.colors.some((c) => c !== "");
    gl.uniform1f(U.usePal, custom ? 1 : 0);
    for (let i = 0; i < 3; i++) {
      const c = parseHex(params.colors[i] || "") ?? DEFAULTS[i]!;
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
