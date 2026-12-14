// GLSL ES 3.00 port of spectral/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants. Written as plain strings so the page
// needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_dpr;
uniform float u_time;
uniform float u_iterations;
uniform float u_scale;
uniform float u_offset;
uniform float u_range;
uniform float u_radius;
uniform float u_borderWidth;
uniform vec3 u_borderColor;
uniform float u_borderGlow;
uniform float u_glowRadius;
uniform float u_brightness;
uniform float u_useCustom;
uniform vec3 u_color0;
uniform vec3 u_color1;
uniform vec3 u_color2;
out vec4 outColor;

vec3 spectral(float l) {
  float r = 0.0;
  float g = 0.0;
  float b = 0.0;
  if (l >= 400.0 && l < 410.0) {
    float t = (l - 400.0) / 10.0;
    r = 0.33*t - 0.20*t*t;
  } else if (l >= 410.0 && l < 475.0) {
    float t = (l - 410.0) / 65.0;
    r = 0.14 - 0.13*t*t;
  } else if (l >= 545.0 && l < 595.0) {
    float t = (l - 545.0) / 50.0;
    r = 1.98*t - t*t;
  } else if (l >= 595.0 && l < 650.0) {
    float t = (l - 595.0) / 55.0;
    r = 0.98 + 0.06*t - 0.40*t*t;
  } else if (l >= 650.0 && l < 700.0) {
    float t = (l - 650.0) / 50.0;
    r = 0.65 - 0.84*t + 0.20*t*t;
  }
  if (l >= 415.0 && l < 475.0) {
    float t = (l - 415.0) / 60.0;
    g = 0.80*t*t;
  } else if (l >= 475.0 && l < 590.0) {
    float t = (l - 475.0) / 115.0;
    g = 0.8 + 0.76*t - 0.80*t*t;
  } else if (l >= 585.0 && l < 639.0) {
    float t = (l - 585.0) / 54.0;
    g = 0.82 - 0.80*t;
  }
  if (l >= 400.0 && l < 475.0) {
    float t = (l - 400.0) / 75.0;
    b = 2.20*t - 1.50*t*t;
  } else if (l >= 475.0 && l < 560.0) {
    float t = (l - 475.0) / 85.0;
    b = 0.7 - t + 0.30*t*t;
  }
  return vec3(r, g, b);
}

vec3 custom(float v) {
  float s = clamp(v*0.5+0.5, 0.0, 1.0);
  vec3 c = mix(u_color0, u_color1, clamp(s*2.0, 0.0, 1.0));
  if (s >= 0.5) c = mix(u_color1, u_color2, (s-0.5)*2.0);
  return c;
}

float roundBox(vec2 p, vec2 h, float radius) {
  vec2 q = abs(p) - h + vec2(radius, radius);
  return length(max(q, vec2(0.0))) + min(max(q.x, q.y), 0.0) - radius;
}

void main() {
  vec2 rs = u_res;
  // gl_FragCoord is in device pixels from the bottom left; the Go shader's pos
  // is in DIPs from the top left.
  vec2 pos = vec2(gl_FragCoord.x, u_res.y*u_dpr - gl_FragCoord.y) / u_dpr;
  float m = min(rs.x, rs.y);
  vec2 p = (2.0*pos - rs) / m * u_scale;

  float t = u_time;
  for (int i = 0; i < 16; i++) {
    float w = clamp(u_iterations - float(i), 0.0, 1.0);
    vec2 np = vec2(
      p.y + cos(p.x+t) - sin(p.y*cos(t*0.2)),
      p.x - sin(p.y-t) - cos(p.x*sin(t*0.3))
    );
    p = mix(p, np, w);
  }

  vec3 col = spectral(p.y*u_range + u_offset + sin(t*0.8));
  if (u_useCustom > 0.5) col = custom(p.y + sin(t*0.8)*0.3);
  col = col * u_brightness;

  vec2 h = rs / 2.0;
  float radius = min(u_radius, min(h.x, h.y));
  float d = roundBox(pos-h, h, radius);
  float cover = 1.0 - smoothstep(-0.5, 0.5, d);
  if (cover <= 0.0) { outColor = vec4(0.0); return; }

  float edge = -d;
  float border = 0.0;
  if (u_borderWidth > 0.0) border = 1.0 - smoothstep(0.0, u_borderWidth, edge);
  float glow = (1.0 - smoothstep(u_borderWidth, u_borderWidth+u_glowRadius, edge)) * (1.0 - border);
  vec3 finalColor = mix(col, u_borderColor, border);
  finalColor += u_borderColor*glow*u_borderGlow;
  finalColor = clamp(finalColor, vec3(0.0), vec3(1.0));
  outColor = vec4(finalColor*cover, cover);
}`;
