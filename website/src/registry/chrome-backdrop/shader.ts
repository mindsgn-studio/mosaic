// GLSL ES 3.00 port of chrome/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants. Written as plain strings so the page
// needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;uniform float u_aspect;uniform float u_time;
uniform float u_variant;uniform float u_intensity;uniform float u_grain;
uniform float u_baseOpacity;uniform vec3 u_accent;uniform vec3 u_base;
out vec4 outColor;
const float GRID_HORIZON=0.60;
const float GRID_DEPTH=0.40;
float hash2(vec2 p){vec2 q=fract(p*vec2(0.1031,0.1030));q=q+vec2(dot(q,vec2(q.y+33.33,q.x+33.33)));return fract((q.x+q.y)*q.y);}
float noise(vec2 p){vec2 i=floor(p);vec2 f=fract(p);vec2 u=f*f*(vec2(3.0)-f*2.0);
float a=hash2(i);float b=hash2(i+vec2(1,0));float c=hash2(i+vec2(0,1));float d=hash2(i+vec2(1,1));
return mix(mix(a,b,u.x),mix(c,d,u.x),u.y);}
float fbm(vec2 p){return noise(p)*0.6+noise(p*2.1+vec2(4.0))*0.3+noise(p*4.3+vec2(9.0))*0.1;}
vec3 baseCol(){return u_base*u_baseOpacity;}
vec3 studio(vec2 uv){
vec2 c=(uv-vec2(0.5,0.44))*vec2(u_aspect,1.0);
float radial=1.0-smoothstep(0.0,0.95,length(c));
vec3 col=baseCol()*0.30;
col+=u_accent*0.42*radial*radial;
float horizon=1.0-smoothstep(0.0,0.18,abs(uv.y-0.32));
col+=u_accent*0.14*horizon;
float ray=uv.x*u_aspect*0.5+uv.y-fract(u_time*0.03)*2.0;
col+=u_accent*0.10*(1.0-smoothstep(0.0,0.24,abs(ray-0.4)))*radial;
return col*mix(0.35,1.0,radial);}
vec3 pool(vec2 uv){
vec3 col=studio(uv);
vec2 p=uv*vec2(u_aspect,1.0);
float t=u_time*0.08;
float f1=fbm(p*1.4+vec2(t,-t*0.7));
float f2=fbm(p*1.9+vec2(-t*0.8,t)+vec2(f1));
col=mix(col,baseCol()*1.6,smoothstep(0.35,0.75,f1));
col=mix(col,u_accent*0.55,smoothstep(0.40,0.85,f2));
col=mix(col,mix(u_accent,vec3(1.0),0.6)*0.16,smoothstep(0.60,0.95,f1*f2*1.6));
return col;}
vec3 grid(vec2 uv){
float sky=smoothstep(GRID_HORIZON,0.0,uv.y);
vec3 col=mix(u_accent*0.16,baseCol()*0.22,sky);
float centre=1.0-smoothstep(0.0,0.8,abs(uv.x-0.5)*u_aspect);
float glow=1.0-smoothstep(0.0,0.26,abs(uv.y-GRID_HORIZON));
col+=u_accent*pow(glow,2.0)*(0.30+centre*0.70)*1.3;
float line=1.0-smoothstep(0.0,0.006,abs(uv.y-GRID_HORIZON));
col+=mix(u_accent,vec3(1.0),0.5)*line*centre*0.7;
float d=uv.y-GRID_HORIZON;
if(d>0.0){
float z=GRID_DEPTH/d;
float gx=(uv.x-0.5)*u_aspect*z*3.5;
float gz=z-u_time*0.55;
float wz=min(0.006*z*z/GRID_DEPTH,0.5);
float wx=min(0.006*u_aspect*z*3.5,0.5);
float lz=1.0-smoothstep(0.0,wz,abs(fract(gz+0.5)-0.5));
float lx=1.0-smoothstep(0.0,wx,abs(fract(gx+0.5)-0.5));
col+=u_accent*max(lx,lz)*smoothstep(0.0,0.05,d)*1.25;}
return col;}
void main(){
vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
vec2 uv=pos/u_res;
vec3 col=baseCol();
if(u_variant>2.5)col=grid(uv);
else if(u_variant>1.5)col=pool(uv);
else if(u_variant>0.5)col=studio(uv);
col*=u_intensity;
float lum=max(col.r,max(col.g,col.b));
float alpha=clamp(u_baseOpacity+lum*8.0,0.0,1.0);
col+=(noise(uv*vec2(u_aspect,1.0)*520.0)-0.5)*u_grain;
col+=(hash2(uv*1024.0+vec2(fract(u_time)))-0.5)*(1.5/255.0);
col=clamp(col,vec3(0.0),vec3(1.0));
outColor=vec4(col*alpha,alpha);}`;
