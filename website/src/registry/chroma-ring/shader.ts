// GLSL ES 3.00 port of chromaring/shader.go (MyGo shader language). Keep the
// two in step: same maths, same constants. Written as plain strings so the
// page needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;uniform float u_time;
uniform float u_borderWidth;uniform float u_borderRadius;
uniform vec3 u_baseColor;uniform vec3 u_glowColor;uniform vec3 u_background;
out vec4 outColor;
const float PI=3.14159265359;
float sdRoundedBox(vec2 p,vec2 b,float r){vec2 q=abs(p)-b+vec2(r);return min(max(q.x,q.y),0.0)+length(max(q,vec2(0.0)))-r;}
float hash2(vec2 p){vec2 q=fract(p*vec2(0.1031,0.1030));q=q+vec2(dot(q,vec2(q.y+33.33,q.x+33.33)));return fract((q.x+q.y)*q.y);}
float noise(vec2 p){vec2 i=floor(p);vec2 f=fract(p);vec2 u=f*f*(vec2(3.0)-f*2.0);
float a=hash2(i);float b=hash2(i+vec2(1,0));float c=hash2(i+vec2(0,1));float d=hash2(i+vec2(1,1));
return mix(mix(a,b,u.x),mix(c,d,u.x),u.y);}
void main(){
vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
vec2 pixelPos=pos-u_res*0.5;
vec2 halfSize=u_res*0.5-vec2(1.0);
float r=min(u_borderRadius,min(halfSize.x,halfSize.y));
float dist=sdRoundedBox(pixelPos,halfSize,r);
float borderMask=1.0-smoothstep(0.0,1.0,dist)-(1.0-smoothstep(-u_borderWidth-1.0,-u_borderWidth,dist));
borderMask=clamp(borderMask,0.0,1.0);
float angle=atan(pixelPos.y,pixelPos.x);
float na=(angle+PI)/(2.0*PI);
float t=u_time*PI;
float lights=0.0;
float p1=fract(na-t*0.15);lights+=pow(max(0.0,1.0-abs(p1-0.5)*8.0),2.0);
float p2=fract(na-t*0.12+0.33);lights+=pow(max(0.0,1.0-abs(p2-0.5)*8.0),2.0);
float p3=fract(na-t*0.1+0.66);lights+=pow(max(0.0,1.0-abs(p3-0.5)*8.0),2.0);
float sparkle=noise(vec2(na*20.0,t*2.0))*0.5;
sparkle+=noise(vec2(na*40.0+100.0,t*3.0))*0.3;
float hue=(na*2.0+t*0.5)*PI*2.0;
vec3 rainbow=vec3(0.5+0.5*sin(hue),0.5+0.5*sin(hue+PI*0.66),0.5+0.5*sin(hue+PI*1.33));
vec3 borderColor=u_baseColor;
vec3 lightColor=mix(u_glowColor,rainbow,0.6);
borderColor+=lightColor*lights*1.5;
borderColor+=u_glowColor*sparkle*0.3;
borderColor+=u_baseColor*0.3;
vec3 finalColor=borderColor*borderMask;
float alpha=borderMask*(0.4+lights*0.6+sparkle*0.2);
alpha=clamp(alpha,0.0,1.0);
// The background inside the ring, drawn over it as the Go paints it after
// the shader.
float innerR=max(0.0,r-u_borderWidth);
float innerDist=sdRoundedBox(pixelPos,halfSize-vec2(u_borderWidth),innerR);
float bgMask=1.0-smoothstep(-1.0,0.0,innerDist);
vec3 rgb=finalColor*(1.0-bgMask)+u_background*bgMask;
float a=alpha*(1.0-bgMask)+bgMask;
outColor=vec4(rgb,a);}`;
