// GLSL ES 3.00 port of aurora/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants. Written as plain strings so the page
// needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;uniform float u_time;
uniform vec3 u_c1;uniform vec3 u_c2;uniform vec3 u_c3;
uniform vec3 u_skyTop;uniform vec3 u_skyBottom;
uniform float u_intensity;uniform vec2 u_dir;
out vec4 outColor;
float hash2(vec2 p){vec2 q=fract(p*vec2(0.1031,0.1030));q=q+vec2(dot(q,vec2(q.y+33.33,q.x+33.33)));return fract((q.x+q.y)*q.y);}
float noise(vec2 p){vec2 i=floor(p);vec2 f=fract(p);vec2 u=f*f*(vec2(3.0)-f*2.0);
float a=hash2(i);float b=hash2(i+vec2(1,0));float c=hash2(i+vec2(0,1));float d=hash2(i+vec2(1,1));
return mix(mix(a,b,u.x),mix(c,d,u.x),u.y);}
vec3 auroraLayer(vec2 uv,float layerSpeed,float layerIntensity,vec3 color){
float t=u_time*layerSpeed;vec2 q=uv*2.0+u_dir*t;
float w=noise(color.xy+q+vec2(t));float n=noise(q+vec2(w));
float band=n-uv.y*0.5;return color*band*layerIntensity*u_intensity*2.0;}
void main(){
vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
vec2 uv=pos/u_res;uv.x*=u_res.x/u_res.y;
vec3 col=vec3(0.0);
col+=auroraLayer(uv,0.05,0.3,u_c1);
col+=auroraLayer(uv,0.1,0.4,u_c2);
col+=auroraLayer(uv,0.15,0.2,u_c3);
col+=auroraLayer(uv,0.25,0.3,u_c1*0.5+u_c3*0.2);
col+=u_skyTop*(1.0-smoothstep(0.4,1.0,uv.y));
col+=u_skyBottom*(1.0-smoothstep(0.5,0.9,uv.y));
col=clamp(col,vec3(0.0),vec3(1.0));
outColor=vec4(col,1.0);}`;
