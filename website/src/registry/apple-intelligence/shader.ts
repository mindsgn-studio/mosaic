// GLSL ES 3.00 port of appleintelligence/shader.go (MyGo shader language).
// Keep the two in step: same maths, same constants.
export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_time, u_intensity;
uniform float u_margin, u_excess, u_radius, u_wspeed, u_wstrength;
uniform vec2 u_worigin;
uniform float u_nscale, u_nspeed, u_nstrength;
uniform float u_gspeed, u_gsat, u_glight;
uniform float u_shimmer, u_sspeed;
uniform float u_usePal;
uniform vec3 u_c0, u_c1, u_c2;
out vec4 outColor;

vec3 hash33(vec3 p){
  p=fract(p*vec3(0.1031,0.11369,0.13787));
  p+=vec3(dot(p,vec3(p.y+19.19,p.x+19.19,p.z+19.19)));
  return -1.0+2.0*fract(vec3(p.x+p.y,p.x+p.z,p.y+p.z)*p.zyx);
}
float snoise3(vec3 p){
  const float K1=0.333333333;
  const float K2=0.166666667;
  vec3 i=floor(p+vec3((p.x+p.y+p.z)*K1));
  vec3 d0=p-(i-vec3((i.x+i.y+i.z)*K2));
  vec3 e=step(vec3(0.0),d0-d0.yzx);
  vec3 i1=e*(1.0-e.zxy);
  vec3 i2=1.0-e.zxy*(1.0-e);
  vec3 d1=d0-(i1-K2);
  vec3 d2=d0-(i2-K1);
  vec3 d3=d0-0.5;
  vec4 h=max(0.6-vec4(dot(d0,d0),dot(d1,d1),dot(d2,d2),dot(d3,d3)),0.0);
  vec4 n=h*h*h*h*vec4(dot(d0,hash33(i)),dot(d1,hash33(i+i1)),dot(d2,hash33(i+i2)),dot(d3,hash33(i+1.0)));
  return dot(vec4(31.316),n);
}
float circle(vec2 st,vec2 center,float radius){
  vec2 dist=st-center;
  float dd=dot(dist,dist)*4.0;
  return smoothstep(radius-radius*0.5,radius,dd);
}
vec3 hsl2rgb(float h,float s,float l){
  vec3 rgb=clamp(abs(mod(h*6.0+vec3(0.0,4.0,2.0),6.0)-3.0)-1.0,0.0,1.0);
  return l+s*(rgb-0.5)*(1.0-abs(2.0*l-1.0));
}
vec3 palStop(float i){
  float j=mod(i,3.0);
  vec3 c=u_c0;
  if(j>0.5)c=u_c1;
  if(j>1.5)c=u_c2;
  return c;
}
vec3 sampleGradient(float t){
  float ft=fract(t)*3.0;
  float i0=floor(ft);
  float f=fract(ft);
  f=f*f*(3.0-2.0*f);
  return mix(palStop(i0),palStop(i0+1.0),f);
}
vec4 panel(vec2 uv){
  vec3 col=mix(vec3(0.05,0.06,0.13),vec3(0.10,0.07,0.20),uv.y);
  float d1=length(uv-vec2(0.28,0.32));
  col+=vec3(0.19,0.10,0.32)*exp(-d1*d1*7.0);
  float d2=length(uv-vec2(0.72,0.68));
  col+=vec3(0.06,0.16,0.28)*exp(-d2*d2*8.0);
  return vec4(clamp(col,vec3(0.0),vec3(1.0)),1.0);
}
void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 rs=u_res;
  vec2 uv=pos/rs;
  float rng=u_intensity;
  vec2 margin=vec2(u_margin)/rs;
  vec2 excess=vec2(u_excess)/rs;
  vec2 radius=vec2(u_radius)/rs;
  vec2 point=abs(uv-0.5);
  vec2 corner=0.5-margin-radius-excess;
  vec2 offset=max(point-corner,0.0);
  float dist=length(offset/radius)-1.0;
  vec2 st=uv;
  float r=u_wspeed*rng;
  float c1=circle(st,u_worigin,r);
  float wpct=1.0-(c1*(1.0-c1));
  vec3 cc=pow(mix(vec3(1.069,1.077,1.100),vec3(1.0),wpct),vec3(8.0));
  float wS=st.y*u_wstrength*rng*(wpct-st.y);
  st.y+=wS*(1.0-rng);
  vec4 foreground=panel(uv);
  float vol=0.35+0.15*sin(u_time*2.0);
  float noise=max(0.0,snoise3(vec3(uv*u_nscale,u_time/u_nspeed))*(vol*u_nstrength));
  float alpha=smoothstep(u_margin/u_radius,(u_margin+u_excess)/u_radius,dist+noise);
  float angle=atan(uv.y-0.5,uv.x-0.5);
  float t=fract(angle/6.2832+u_time*u_gspeed);
  vec3 glow=hsl2rgb(t,u_gsat,u_glight);
  if(u_usePal>0.5)glow=sampleGradient(t);
  float shimmer=0.5+0.5*sin(angle*3.0+u_time*u_sspeed);
  glow=mix(glow,glow*1.4,shimmer*u_shimmer);
  float edge=alpha*(1.0-c1);
  float bgMask=1.0-(1.0-edge)*(1.0-(1.0-c1)*(1.0-rng)*0.5);
  vec2 q=abs(pos-rs*0.5)-rs*0.5+vec2(u_radius);
  float boxSDF=length(max(q,0.0))+min(max(q.x,q.y),0.0)-u_radius;
  float clip=1.0-smoothstep(-1.0,0.5,boxSDF);
  float mixAmt=clamp(bgMask*u_intensity*clip,0.0,1.0);
  vec3 rgb=mix(foreground.rgb,glow,mixAmt)*cc;
  rgb=clamp(rgb,vec3(0.0),vec3(1.0));
  float a=mix(foreground.a,1.0,mixAmt);
  outColor=vec4(rgb*a,a);
}`;
