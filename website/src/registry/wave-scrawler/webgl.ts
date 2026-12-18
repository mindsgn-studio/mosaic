import { FRAG, VERT } from "./shader";

export interface ScrawlerParams {
  width: number;
  height: number;
  duration: number;
  amplitude: number;
  waves: number;
  colorSeparation: number;
  index: number;
  speed: number;
  paused: boolean;
}

export interface ScrawlerHandle {
  set(params: ScrawlerParams): void;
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

const SCENES = 3;

function scene(kind: number, w: number, h: number): HTMLCanvasElement {
  const c = document.createElement("canvas");
  c.width = Math.max(1, w);
  c.height = Math.max(1, h);
  const g = c.getContext("2d")!;
  const grad = g.createLinearGradient(0, 0, 0, h);
  if (kind === 0) {
    grad.addColorStop(0, "#2a1057");
    grad.addColorStop(0.55, "#ff7347");
    grad.addColorStop(1, "#ffd173");
  } else if (kind === 1) {
    grad.addColorStop(0, "#051a29");
    grad.addColorStop(0.55, "#0a6b5c");
    grad.addColorStop(1, "#9ee094");
  } else {
    grad.addColorStop(0, "#05071f");
    grad.addColorStop(0.55, "#142e6b");
    grad.addColorStop(1, "#5269ad");
  }
  g.fillStyle = grad;
  g.fillRect(0, 0, w, h);
  g.fillStyle = kind === 0 ? "rgba(255,238,184,0.92)" : kind === 1 ? "rgba(235,255,220,0.92)" : "rgba(238,245,255,0.95)";
  g.beginPath();
  g.arc(w * 0.5, h * 0.4, Math.min(w, h) * 0.16, 0, Math.PI * 2);
  g.fill();
  if (kind === 2) {
    g.fillStyle = "rgba(255,255,255,0.75)";
    for (let i = 0; i < 70; i++) {
      const x = ((i * 7919) % 1000) / 1000;
      const y = ((i * 104729) % 600) / 1000;
      g.fillRect(x * w, y * h, 1.5, 1.5);
    }
  }
  g.fillStyle = "rgba(8,6,20,0.86)";
  g.beginPath();
  g.moveTo(0, h * 0.8);
  const fase = [0.4, 1.3, 2.1][kind] ?? 0;
  for (let x = 0; x <= w; x += Math.max(4, w / 40)) {
    g.lineTo(x, h * (0.76 + 0.06 * Math.sin((x / w) * 6 + fase) + 0.03 * Math.sin((x / w) * 15 + fase)));
  }
  g.lineTo(w, h);
  g.lineTo(0, h);
  g.closePath();
  g.fill();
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

function bezier(t: number, p1: number, p2: number): number {
  const mt = 1 - t;
  return 3 * mt * mt * t * p1 + 3 * mt * t * t * p2 + t * t * t;
}

/** reacticx's cubic-bezier(0.4, 0, 0.2, 1), matching wavescrawlerconf.Ease. */
export function ease(x: number): number {
  const v = Math.min(Math.max(x, 0), 1);
  if (v <= 0) return 0;
  if (v >= 1) return 1;
  let lo = 0;
  let hi = 1;
  for (let i = 0; i < 24; i++) {
    const mid = (lo + hi) / 2;
    if (bezier(mid, 0.4, 0.2) < v) lo = mid;
    else hi = mid;
  }
  return bezier((lo + hi) / 2, 0, 1);
}

/** Draws Wave Scrawler on a canvas, or returns null where the browser has no WebGL 2. */
export function createScrawler(canvas: HTMLCanvasElement, initial: ScrawlerParams): ScrawlerHandle | null {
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
    res: u("u_res"), progress: u("u_progress"), amplitude: u("u_amplitude"),
    waves: u("u_waves"), separation: u("u_separation"),
    from: u("u_from"), to: u("u_to"),
  };

  let params = initial;
  let textures: WebGLTexture[] = [];
  let texW = 0;
  let texH = 0;
  let shown = 0;
  let target = 0;
  let active = false;
  let progress = 1;
  let last: number | null = null;
  let raf = 0;
  let visible = true;
  let destroyed = false;

  const clampIdx = (v: number) => Math.min(Math.max(Math.round(v), 0), SCENES - 1);
  shown = clampIdx(initial.index);
  target = shown;

  const ensureTextures = () => {
    if (texW === params.width && texH === params.height && textures.length === SCENES) return;
    for (const t of textures) gl.deleteTexture(t);
    texW = params.width;
    texH = params.height;
    textures = [];
    for (let i = 0; i < SCENES; i++) textures.push(texture(gl, scene(i, texW, texH)));
  };

  const draw = () => {
    const dpr = window.devicePixelRatio || 1;
    const w = Math.max(1, Math.round(canvas.clientWidth * dpr));
    const h = Math.max(1, Math.round(canvas.clientHeight * dpr));
    if (canvas.width !== w || canvas.height !== h) {
      canvas.width = w;
      canvas.height = h;
    }
    ensureTextures();
    gl.viewport(0, 0, w, h);
    gl.clearColor(0, 0, 0, 0);
    gl.clear(gl.COLOR_BUFFER_BIT);
    gl.useProgram(prog);
    gl.uniform2f(U.res, params.width, params.height);
    gl.uniform1f(U.progress, active ? ease(progress) : 1);
    gl.uniform1f(U.amplitude, params.amplitude);
    gl.uniform1f(U.waves, params.waves);
    gl.uniform1f(U.separation, params.colorSeparation);
    const fromIdx = active ? shown : shown;
    const toIdx = active ? target : shown;
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, textures[fromIdx] ?? textures[0] ?? null);
    gl.uniform1i(U.from, 0);
    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, textures[toIdx] ?? textures[0] ?? null);
    gl.uniform1i(U.to, 1);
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
      progress += (dt * 1000 * params.speed) / Math.max(params.duration, 1);
      if (progress >= 1) {
        progress = 1;
        shown = target;
        active = false;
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
      const idx = clampIdx(next.index);
      if (!active && idx !== shown) {
        target = idx;
        active = true;
        progress = 0;
        last = null;
      }
      draw();
      schedule();
    },
    destroy() {
      destroyed = true;
      if (raf) cancelAnimationFrame(raf);
      io?.disconnect();
      ro?.disconnect();
      for (const t of textures) gl.deleteTexture(t);
      gl.deleteProgram(prog);
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteVertexArray(vao);
    },
  };
}
