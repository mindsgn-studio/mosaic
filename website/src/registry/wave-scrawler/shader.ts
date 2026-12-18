// GLSL ES 3.00 port of wavescrawler/shader.go (MyGo shader language). Keep
// the two in step: same maths, same constants.
export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_progress;
uniform float u_amplitude;
uniform float u_waves;
uniform float u_separation;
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
float compute(vec2 p,float prog,vec2 center){
  vec2 o=p*sin(prog*u_amplitude)-center;
  float l=length(o);
  if(l<0.0001)return 0.0;
  float dp=clamp(dot(o/l,vec2(1.0,0.0)),-1.0,1.0);
  float theta=acos(dp)*u_waves;
  return (exp(cos(theta))-2.0*cos(4.0*theta)+pow(sin((2.0*theta-3.14159265358979323846)/24.0),5.0))/10.0;
}
void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 rs=u_res;
  vec2 uv=pos/rs;
  float inv=1.0-u_progress;
  float disp=compute(uv,u_progress,vec2(0.5));
  vec4 to=sampleTo((uv+inv*disp)*rs);
  vec4 fr=sampleFrom((uv+u_progress*disp*(1.0-u_separation))*rs);
  vec4 fg=sampleFrom((uv+u_progress*disp)*rs);
  vec4 fb=sampleFrom((uv+u_progress*disp*(1.0+u_separation))*rs);
  float r=to.r*u_progress+fr.r*inv;
  float g=to.g*u_progress+fg.g*inv;
  float b=to.b*u_progress+fb.b*inv;
  outColor=vec4(r,g,b,1.0);
}`;
