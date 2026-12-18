import { FRAG, VERT } from "./shader";

export interface RippleParams {
  width: number;
  height: number;
  amplitude: number;
  frequency: number;
  decay: number;
  speed: number;
  duration: number;
  borderRadius: number;
  paused: boolean;
}

export interface RippleHandle {
  set(params: RippleParams): void;
  tap(x: number, y: number): void;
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

function scene(w: number, h: number): HTMLCanvasElement {
  const c = document.createElement("canvas");
  c.width = Math.max(1, w);
  c.height = Math.max(1, h);
  const g = c.getContext("2d")!;
  const grad = g.createLinearGradient(0, 0, 0, h);
  grad.addColorStop(0, "#0d1230");
  grad.addColorStop(0.55, "#5c3390");
  grad.addColorStop(1, "#ff7a94");
  g.fillStyle = grad;
  g.fillRect(0, 0, w, h);
  const sx = w * 0.5;
  const sy = h * 0.42;
  const sr = Math.min(w, h) * 0.17;
  const sun = g.createRadialGradient(sx, sy, sr * 0.2, sx, sy, sr * 1.6);
  sun.addColorStop(0, "rgba(255,235,205,0.98)");
  sun.addColorStop(0.65, "rgba(255,200,170,0.55)");
  sun.addColorStop(1, "rgba(255,200,170,0)");
  g.fillStyle = sun;
  g.fillRect(0, 0, w, h);
  g.fillStyle = "rgba(12,10,34,0.88)";
  g.beginPath();
  g.moveTo(0, h * 0.8);
  for (let x = 0; x <= w; x += Math.max(4, w / 40)) {
    g.lineTo(x, h * (0.76 + 0.06 * Math.sin((x / w) * 6 + 0.4) + 0.03 * Math.sin((x / w) * 15)));
  }
  g.lineTo(w, h);
  g.lineTo(0, h);
  g.closePath();
  g.fill();
  g.fillStyle = "rgba(255,255,255,0.92)";
  g.font = `bold ${Math.round(Math.min(w, h) * 0.14)}px system-ui, sans-serif`;
  g.fillText("Be Free", w * 0.1, h * 0.9);
  return c;
}

function texture(gl: WebGL2RenderingContext, src: HTMLCanvasElement): WebGLTexture {
  const t = gl.createTexture();
  if (!t) throw new Error("could not create a texture");
  gl.bindTexture(gl.TEXTURE_2D, t);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MIN_FILTER, gl.LINEAR);
  gl.texParameteri(gl.TEXTURE_2D, gl.TEXTURE_MAG_FILTER, gl.LINEAR);
  gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, src);
  return t;
}

/** Draws the ripple card on a canvas, or returns null where the browser has no WebGL 2. */
export function createRipple(canvas: HTMLCanvasElement, initial: RippleParams): RippleHandle | null {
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
    res: u("u_res"), origin: u("u_origin"), time: u("u_time"),
    amplitude: u("u_amplitude"), frequency: u("u_frequency"),
    decay: u("u_decay"), speed: u("u_speed"), tex: u("u_tex"),
  };

  let params = initial;
  let tex: WebGLTexture | null = null;
  let texW = 0;
  let texH = 0;
  let originX = initial.width / 2;
  let originY = initial.height / 2;
  let active = false;
  let elapsed = 0;
  let last: number | null = null;
  let raf = 0;
  let visible = true;
  let destroyed = false;

  const ensureTexture = () => {
    if (texW === params.width && texH === params.height && tex) return;
    if (tex) gl.deleteTexture(tex);
    texW = params.width;
    texH = params.height;
    tex = texture(gl, scene(texW, texH));
  };

  const draw = () => {
    const dpr = window.devicePixelRatio || 1;
    const w = Math.max(1, Math.round(canvas.clientWidth * dpr));
    const h = Math.max(1, Math.round(canvas.clientHeight * dpr));
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
    }
    ensureTexture();
    gl.viewport(0, 0, w, h);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.useProgram(prog);
    gl.uniform2f(U.res, params.width, params.height);
    gl.uniform2f(U.origin, originX, originY);
    gl.uniform1f(U.time, active ? elapsed : 0);
    gl.uniform1f(U.amplitude, params.amplitude);
    gl.uniform1f(U.frequency, params.frequency);
    gl.uniform1f(U.decay, params.decay);
    gl.uniform1f(U.speed, params.speed);
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, tex);
    gl.uniform1i(U.tex, 0);
    gl.drawArrays(gl.TRIANGLES, 0, 3);
  };
  const schedule = () => {
    if (!raf && visible && active && !params.paused && !destroyed) raf = requestAnimationFrame(frame);
  };
  function frame(now: number) {
    raf = 0;
    if (destroyed) return;
    if (last === null) last = now;
    const dt = Math.min(Math.max((now - last) / 1000, 0), 0.1);
    last = now;
    if (active && !params.paused) {
      elapsed += dt;
      if (elapsed >= params.duration) {
        active = false;
        elapsed = 0;
      }
    }
    draw();
    schedule();
  }

  const io = "IntersectionObserver" in window
    ? new IntersectionObserver((entries) => {
        visible = entries[0]?.isIntersecting ?? true;
        if (visible) {
          last = null;
          schedule();
        }
      })
    : null;
  io?.observe(canvas);
  const ro = "ResizeObserver" in window ? new ResizeObserver(() => draw()) : null;
  ro?.observe(canvas);

  draw();
  return {
    set(next) {
      const wasPaused = params.paused;
      params = next;
      if (wasPaused && !next.paused) last = null;
      draw();
      schedule();
    },
    tap(x, y) {
      originX = Math.max(0, Math.min(params.width, x));
      originY = Math.max(0, Math.min(params.height, y));
      active = true;
      elapsed = 0;
      last = null;
      draw();
      schedule();
    },
    destroy() {
      destroyed = true;
      if (raf) cancelAnimationFrame(raf);
      io?.disconnect();
      ro?.disconnect();
      if (tex) gl.deleteTexture(tex);
      gl.deleteProgram(prog);
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteVertexArray(vao);
    },
  };
}
