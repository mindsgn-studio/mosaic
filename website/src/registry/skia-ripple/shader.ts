// GLSL ES 3.00 port of skiaripple/shader.go (MyGo shader language). Keep the
// two in step: same maths, same constants.
export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform vec2 u_origin;
uniform float u_time;
uniform float u_amplitude;
uniform float u_frequency;
uniform float u_decay;
uniform float u_speed;
uniform sampler2D u_tex;
out vec4 outColor;

vec4 sampleAt(vec2 pos){
  vec2 isz=vec2(textureSize(u_tex,0));
  float fit=max(u_res.x/isz.x,u_res.y/isz.y);
  vec2 src=isz*fit;
  vec2 off=(src-u_res)*0.5;
  vec2 uv=(pos+off)/(fit*isz);
  return texture(u_tex,clamp(uv,0.0,1.0));
}
void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  float dist=length(pos-u_origin);
  float delay=dist/max(u_speed,0.001);
  float t=max(0.0,u_time-delay);
  float ripple=u_amplitude*sin(u_frequency*t)*exp(-u_decay*t);
  vec2 n=vec2(0.0);
  if(dist>0.001)n=(pos-u_origin)/dist;
  vec2 newPos=pos+ripple*n;
  vec4 c=sampleAt(newPos);
  float brightness=0.3*(ripple/max(u_amplitude,0.001))*c.a;
  float a=c.a;
  outColor=vec4(clamp(c.rgb+brightness,0.0,a),a);
}`;
