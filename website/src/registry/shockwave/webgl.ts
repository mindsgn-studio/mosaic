import { FRAG, VERT } from "./shader";

export interface ShockwaveParams {
  width: number;
  height: number;
  duration: number;
  originX: number;
  originY: number;
  shockStrength: number;
  lensingSpread: number;
  to: boolean;
  speed: number;
  paused: boolean;
}

export interface ShockwaveHandle {
  set(params: ShockwaveParams): void;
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

function scene(kind: "from" | "to", w: number, h: number): HTMLCanvasElement {
  const c = document.createElement("canvas");
  c.width = Math.max(1, w);
  c.height = Math.max(1, h);
  const g = c.getContext("2d")!;
  const grad = g.createLinearGradient(0, 0, 0, h);
  if (kind === "from") {
    grad.addColorStop(0, "#381466");
    grad.addColorStop(0.6, "#ff733f");
    grad.addColorStop(1, "#ffd873");
  } else {
    grad.addColorStop(0, "#050a29");
    grad.addColorStop(1, "#123d6b");
  }
  g.fillStyle = grad;
  g.fillRect(0, 0, w, h);
  if (kind === "from") {
    g.fillStyle = "rgba(255,245,200,0.92)";
    g.beginPath();
    g.arc(w * 0.5, h * 0.48, Math.min(w, h) * 0.15, 0, Math.PI * 2);
    g.fill();
    g.fillStyle = "rgba(14,6,24,0.85)";
    g.beginPath();
    g.moveTo(0, h * 0.78);
    for (let x = 0; x <= w; x += Math.max(4, w / 40)) {
      g.lineTo(x, h * (0.74 + 0.05 * Math.sin((x / w) * 7) + 0.03 * Math.sin((x / w) * 17 + 1)));
    }
    g.lineTo(w, h);
    g.lineTo(0, h);
    g.closePath();
    g.fill();
  } else {
    g.fillStyle = "rgba(242,247,255,0.95)";
    g.beginPath();
    g.arc(w * 0.34, h * 0.36, Math.min(w, h) * 0.12, 0, Math.PI * 2);
    g.fill();
    g.fillStyle = "rgba(255,255,255,0.75)";
    for (let i = 0; i < 70; i++) {
      const x = ((i * 7919) % 1000) / 1000;
      const y = ((i * 104729) % 600) / 1000;
      g.fillRect(x * w, y * h, 1.5, 1.5);
    }
    g.fillStyle = "rgba(3,8,18,0.9)";
    g.beginPath();
    g.moveTo(0, h * 0.8);
    for (let x = 0; x <= w; x += Math.max(4, w / 40)) {
      g.lineTo(x, h * (0.78 + 0.05 * Math.sin((x / w) * 5 + 0.5) + 0.025 * Math.sin((x / w) * 13)));
    }
    g.lineTo(w, h);
    g.lineTo(0, h);
    g.closePath();
    g.fill();
  }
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

/** Draws the shockwave transition on a canvas, or returns null where the browser has no WebGL 2. */
export function createShockwave(canvas: HTMLCanvasElement, initial: ShockwaveParams): ShockwaveHandle | null {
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
    strength: u("u_strength"), spread: u("u_spread"),
    from: u("u_from"), to: u("u_to"),
  };

  let params = initial;
  let texFrom: WebGLTexture | null = null;
  let texTo: WebGLTexture | null = null;
  let texW = 0;
  let texH = 0;
  let shown = initial.to;
  let target = initial.to;
  let active = false;
  let progress = 1;
  let last: number | null = null;
  let raf = 0;
  let visible = true;
  let destroyed = false;

  const ensureTextures = () => {
    if (texW === params.width && texH === params.height && texFrom && texTo) return;
    if (texFrom) gl.deleteTexture(texFrom);
    if (texTo) gl.deleteTexture(texTo);
    texW = params.width;
    texH = params.height;
    texFrom = texture(gl, scene("from", texW, texH));
    texTo = texture(gl, scene("to", texW, texH));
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
    const ox = params.originX < 0 ? params.width / 2 : params.originX;
    const oy = params.originY < 0 ? params.height / 2 : params.originY;
    gl.uniform2f(U.origin, ox, oy);
    gl.uniform1f(U.time, active ? progress : shown ? 1 : 0);
    gl.uniform1f(U.strength, params.shockStrength);
    gl.uniform1f(U.spread, params.lensingSpread);
    gl.activeTexture(gl.TEXTURE0);
    gl.bindTexture(gl.TEXTURE_2D, active && shown ? texTo : texFrom);
    gl.uniform1i(U.from, 0);
    gl.activeTexture(gl.TEXTURE1);
    gl.bindTexture(gl.TEXTURE_2D, active && shown ? texFrom : texTo);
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
      if (!active && next.to !== shown) {
        target = next.to;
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
      if (texFrom) gl.deleteTexture(texFrom);
      if (texTo) gl.deleteTexture(texTo);
      gl.deleteProgram(prog);
      gl.deleteShader(vs);
      gl.deleteShader(fs);
      gl.deleteVertexArray(vao);
    },
  };
}
