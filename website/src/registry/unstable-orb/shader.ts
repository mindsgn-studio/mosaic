// GLSL ES 3.00 port of unstable/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants. Written as plain strings so the page
// needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_dpr;
uniform float u_time;
uniform float u_colorShift;
uniform float u_distortion;
uniform vec3 u_bgColor;
uniform vec3 u_orbColor1;
uniform vec3 u_orbColor2;
uniform vec3 u_orbColor3;
out vec4 outColor;

vec3 rgb2yiq(vec3 c) {
  float y = dot(c, vec3(0.299, 0.587, 0.114));
  float i = dot(c, vec3(0.596, -0.274, -0.322));
  float q = dot(c, vec3(0.211, -0.523, 0.312));
  return vec3(y, i, q);
}

vec3 yiq2rgb(vec3 c) {
  float r = c.x + 0.956*c.y + 0.621*c.z;
  float g = c.x - 0.272*c.y - 0.647*c.z;
  float b = c.x - 1.106*c.y + 1.703*c.z;
  return vec3(r, g, b);
}

vec3 adjustHue(vec3 color, float hueDeg) {
  float hueRad = hueDeg * 3.14159265 / 180.0;
  vec3 yiq = rgb2yiq(color);
  float cosA = cos(hueRad);
  float sinA = sin(hueRad);
  float i = yiq.y*cosA - yiq.z*sinA;
  float q = yiq.y*sinA + yiq.z*cosA;
  yiq.y = i;
  yiq.z = q;
  return yiq2rgb(yiq);
}

vec3 hash33(vec3 p3) {
  p3 = fract(p3 * vec3(0.1031, 0.11369, 0.13787));
  float d = dot(p3, p3.yxz + vec3(19.19, 19.19, 19.19));
  p3 += vec3(d, d, d);
  return 2.0*fract(vec3(p3.x+p3.y, p3.x+p3.z, p3.y+p3.z) * p3.zyx) - vec3(1.0, 1.0, 1.0);
}

float snoise3(vec3 p) {
  float k1 = 0.333333333;
  float k2 = 0.166666667;
  vec3 i = floor(p + vec3(p.x+p.y+p.z, p.x+p.y+p.z, p.x+p.y+p.z)*k1);
  vec3 d = p - (i - vec3(i.x+i.y+i.z, i.x+i.y+i.z, i.x+i.y+i.z)*k2);
  vec3 e = step(vec3(0.0, 0.0, 0.0), d-d.yzx);
  vec3 i1 = e * (vec3(1.0, 1.0, 1.0) - e.zxy);
  vec3 i2 = vec3(1.0, 1.0, 1.0) - e.zxy*(vec3(1.0, 1.0, 1.0)-e);
  vec3 d1 = d - (i1 - vec3(k2, k2, k2));
  vec3 d2 = d - (i2 - vec3(k1, k1, k1));
  vec3 d3 = d - vec3(0.5, 0.5, 0.5);
  vec4 h = max(
    vec4(0.6, 0.6, 0.6, 0.6) - vec4(dot(d, d), dot(d1, d1), dot(d2, d2), dot(d3, d3)),
    vec4(0.0, 0.0, 0.0, 0.0)
  );
  vec4 n = h*h*h*h * vec4(
    dot(d, hash33(i)),
    dot(d1, hash33(i+i1)),
    dot(d2, hash33(i+i2)),
    dot(d3, hash33(i+vec3(1.0, 1.0, 1.0)))
  );
  return dot(vec4(31.316, 31.316, 31.316, 31.316), n);
}

vec4 extractAlpha(vec3 c) {
  float a = max(max(c.r, c.g), c.b);
  return vec4(c*(1.0/(a+0.00001)), a);
}

float light1(float intensity, float attenuation, float dist) {
  return intensity / (1.0 + dist*attenuation);
}

float light2(float intensity, float attenuation, float dist) {
  return intensity / (1.0 + dist*dist*attenuation);
}

vec4 draw(vec2 uv) {
  float innerRadius = 0.6;
  float noiseScale = 0.65;

  vec3 color1 = adjustHue(u_orbColor1, u_colorShift);
  vec3 color2 = adjustHue(u_orbColor2, u_colorShift);
  vec3 color3 = adjustHue(u_orbColor3, u_colorShift);

  float l = length(uv);
  float invLen = 0.0;
  if (l > 0.0) invLen = 1.0 / l;

  float bgLum = dot(u_bgColor, vec3(0.299, 0.587, 0.114));

  float n0 = snoise3(vec3(uv.x*noiseScale, uv.y*noiseScale, u_time*0.5))*0.5 + 0.5;
  float r0 = mix(mix(innerRadius, 1.0, 0.4), mix(innerRadius, 1.0, 0.6), n0);
  float d0 = distance(uv, uv*r0*invLen);
  float v0 = light1(1.0, 10.0, d0);

  v0 *= 1.0 - smoothstep(r0, r0*1.05, l);
  float innerFade = smoothstep(r0*0.8, r0*0.95, l);
  v0 *= mix(innerFade, 1.0, bgLum*0.7);

  // cos(ang + t) without atan: cos(ang) and sin(ang) are uv over its length.
  float cl = ((uv.x*invLen)*cos(u_time*2.0) - (uv.y*invLen)*sin(u_time*2.0))*0.5 + 0.5;

  float a = u_time * -1.0;
  vec2 pos = vec2(cos(a), sin(a)) * r0;
  float d = distance(uv, pos);
  float v1 = light2(1.5, 5.0, d);
  v1 *= light1(1.0, 50.0, d0);

  // The original wrote these smoothsteps with the edges reversed, which is
  // undefined; these are the same curves with a lower edge first.
  float v2 = 1.0 - smoothstep(mix(innerRadius, 1.0, n0*0.5), 1.0, l);
  float v3 = smoothstep(innerRadius, mix(innerRadius, 1.0, 0.5), l);

  vec3 colBase = mix(color1, color2, cl);
  float fadeAmount = mix(1.0, 0.1, bgLum);

  vec3 darkCol = mix(color3, colBase, v0);
  darkCol = (darkCol + vec3(v1, v1, v1)) * v2 * v3;
  darkCol = clamp(darkCol, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0));

  vec3 lightCol = (colBase + vec3(v1, v1, v1)) * mix(1.0, v2*v3, fadeAmount);
  lightCol = mix(u_bgColor, lightCol, v0);
  lightCol = clamp(lightCol, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0));

  vec3 finalCol = mix(darkCol, lightCol, bgLum);
  return extractAlpha(finalCol);
}

void main() {
  // gl_FragCoord is in device pixels from the bottom left; the Go shader's pos
  // is in DIPs from the top left.
  vec2 pos = vec2(gl_FragCoord.x, u_res.y*u_dpr - gl_FragCoord.y) / u_dpr;
  vec2 rs = u_res;
  vec2 center = rs * 0.5;
  float m = min(rs.x, rs.y);
  vec2 uv = (pos - center) / m * 2.0;

  uv = vec2(uv.x + u_distortion*0.1*sin(uv.y*10.0 + u_time), uv.y);
  uv = vec2(uv.x, uv.y + u_distortion*0.1*sin(uv.x*10.0 + u_time));

  vec4 col = draw(uv);
  outColor = vec4(col.rgb*col.a, col.a);
}`;
