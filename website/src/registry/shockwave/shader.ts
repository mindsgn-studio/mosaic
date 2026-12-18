// GLSL ES 3.00 port of shockwave/shader.go (MyGo shader language). Keep the
// two in step: same maths, same constants.
export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform vec2 u_origin;
uniform float u_time;
uniform float u_strength;
uniform float u_spread;
uniform sampler2D u_from;
uniform sampler2D u_to;
out vec4 outColor;

vec4 sampleFrom(vec2 pos){
  vec2 isz=vec2(textureSize(u_from,0));
  float fit=max(u_res.x/isz.x,u_res.y/isz.y);
  vec2 src=isz*fit;
  vec2 off=(src-u_res)*0.5;
  vec2 uv=(pos+off)/(fit*isz);
  return texture(u_from,clamp(uv,0.0,1.0));
}
vec4 sampleTo(vec2 pos){
  vec2 isz=vec2(textureSize(u_to,0));
  float fit=max(u_res.x/isz.x,u_res.y/isz.y);
  vec2 src=isz*fit;
  vec2 off=(src-u_res)*0.5;
  vec2 uv=(pos+off)/(fit*isz);
  return texture(u_to,clamp(uv,0.0,1.0));
}
void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 rs=u_res;
  vec2 uv=pos/rs;
  vec2 origin=u_origin/rs;
  float t=clamp(u_time,0.0,1.0);
  float radius=1.41421356237*t;
  float circle=radius-distance(origin,uv);
  float factor=u_strength*sin(t*3.14159265)*pow(clamp(1.0-abs(circle),0.0,1.0),20.0);
  vec2 delta=origin-uv;
  vec2 dir=delta/(length(delta)+0.000001);
  vec2 d0=u_spread*factor*dir*rs;
  vec2 d1=(u_spread*1.2)*factor*dir*rs;
  vec2 d2=(u_spread*1.5)*factor*dir*rs;
  vec4 a=vec4(sampleFrom(pos+d0).r,sampleFrom(pos+d1).g,sampleFrom(pos+d2).b,1.0);
  vec4 b=vec4(sampleTo(pos+d0).r,sampleTo(pos+d1).g,sampleTo(pos+d2).b,1.0);
  float mixT=clamp(t+circle*5.0,0.0,1.0);
  vec4 col=mix(a,b,mixT);
  outColor=vec4(col.rgb,1.0);
}`;
