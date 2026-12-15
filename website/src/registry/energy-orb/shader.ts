// GLSL ES 3.00 port of energy/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants. Written as plain strings so the page
// needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;uniform float u_time;
uniform float u_intensity;uniform float u_glowRadius;
uniform vec3 u_color0;uniform vec3 u_color1;uniform vec3 u_color2;
out vec4 outColor;
void main(){
vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
vec2 uv=(pos-0.5*u_res)/u_res.y;
float r=length(uv);
float wave=sin(r*2.0-u_time)*0.5+0.5;
float glow=smoothstep(u_glowRadius,0.2,r)*wave*u_intensity;
float t1=sin(u_time*0.8+r*6.0)*0.5+0.5;
float t2=sin(u_time*0.5+r*3.0)*0.5+0.5;
vec3 col=mix(mix(u_color0,u_color1,t1),u_color2,t2)*glow;
col+=mix(u_color0,u_color2,0.5)*smoothstep(0.55,0.3,r)*0.26;
float alpha=smoothstep(0.6,0.2,r)*glow;
outColor=vec4(col*alpha,alpha);}`;
