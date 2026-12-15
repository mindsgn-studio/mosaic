// GLSL ES 3.00 port of mesh/shader.go (MyGo shader language). Keep the two in
// step: same maths, same constants. Written as plain strings so the page needs
// no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_time;
uniform float u_noise;
uniform float u_blur;
uniform float u_contrast;
uniform vec3 u_c0;
uniform vec3 u_c1;
uniform vec3 u_c2;
uniform vec3 u_c3;
out vec4 outColor;

float hash2(vec2 p){
  vec3 q=fract(vec3(p.x,p.y,p.x)*0.1031);
  float d=dot(q,vec3(q.y+33.33,q.z+33.33,q.x+33.33));
  q=q+vec3(d);
  return fract((q.x+q.y)*q.z);
}

float vnoise(vec2 p){
  vec2 i=floor(p);
  vec2 f=fract(p);
  vec2 u=f*f*(vec2(3.0)-f*2.0);
  float a=hash2(i);
  float b=hash2(i+vec2(1.0,0.0));
  float c=hash2(i+vec2(0.0,1.0));
  float d=hash2(i+vec2(1.0,1.0));
  return mix(mix(a,b,u.x),mix(c,d,u.x),u.y);
}

float fbm(vec2 p,float octaves){
  float value=0.0;
  float amp=0.5;
  float freq=1.0;
  float maxValue=0.0;
  for(int i=0;i<6;i++){
    float w=clamp(octaves-float(i),0.0,1.0);
    value+=amp*vnoise(p*freq)*w;
    maxValue+=amp*w;
    amp*=0.5;
    freq*=2.0;
  }
  return value/max(maxValue,0.0001);
}

vec2 warp(vec2 p,float t){
  vec2 q=vec2(
    fbm(p+vec2(0.1*t,0.1*t),4.0),
    fbm(p+vec2(5.2,1.3)+vec2(0.12*t,0.12*t),4.0)
  );
  vec2 r=vec2(
    fbm(p+vec2(4.0,4.0)*q+vec2(1.7,9.2)+vec2(0.15*t,0.15*t),4.0),
    fbm(p+vec2(4.0,4.0)*q+vec2(8.3,2.8)+vec2(0.13*t,0.13*t),4.0)
  );
  return p+vec2(2.0,2.0)*r*u_blur;
}

float metaball(vec2 uv,vec2 center,float radius){
  float d=length(uv-center);
  return radius/(d*d+0.001);
}

void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 uv=pos/u_res;
  float aspect=u_res.x/u_res.y;
  vec2 st=uv;
  st.x=st.x*aspect;
  float t=u_time*0.15;
  vec2 warped=warp(st*1.5,t);

  vec2 p1=vec2(0.15*aspect+0.2*sin(t*0.7+1.0)*aspect,0.3+0.25*cos(t*0.5+0.5));
  vec2 p2=vec2(0.5*aspect+0.25*cos(t*0.4+2.0)*aspect,0.2+0.2*sin(t*0.6+1.5));
  vec2 p3=vec2(0.5*aspect+0.3*sin(t*0.3+3.0)*aspect,0.55+0.25*cos(t*0.5+2.5));
  vec2 p4=vec2(0.85*aspect+0.2*cos(t*0.5+4.0)*aspect,0.75+0.2*sin(t*0.4+3.5));

  float ns=0.3*u_noise;
  p1=p1+ns*vec2(vnoise(p1+vec2(t)),vnoise(vec2(p1.y,p1.x)+vec2(t)));
  p2=p2+ns*vec2(vnoise(p2+vec2(t*1.1)),vnoise(vec2(p2.y,p2.x)+vec2(t*1.1)));
  p3=p3+ns*vec2(vnoise(p3+vec2(t*0.9)),vnoise(vec2(p3.y,p3.x)+vec2(t*0.9)));
  p4=p4+ns*vec2(vnoise(p4+vec2(t*1.2)),vnoise(vec2(p4.y,p4.x)+vec2(t*1.2)));

  float baseRadius=0.4+u_blur*0.3;
  float w1=metaball(st,p1,baseRadius*0.9);
  float w2=metaball(st,p2,baseRadius*1.1);
  float w3=metaball(st,p3,baseRadius*1.2);
  float w4=metaball(st,p4,baseRadius*0.85);

  float wn=fbm(warped*2.0,5.0)*u_noise*1.5;
  w1*=1.0+wn*0.5;
  w2*=1.0-wn*0.3;
  w3*=1.0+wn*0.4;
  w4*=1.0-wn*0.2;

  float falloff=2.0-u_blur;
  w1=pow(w1,falloff);w2=pow(w2,falloff);w3=pow(w3,falloff);w4=pow(w4,falloff);
  float total=w1+w2+w3+w4+0.0001;
  w1/=total;w2/=total;w3/=total;w4/=total;

  vec3 col=u_c0*w1+u_c1*w2+u_c2*w3+u_c3*w4;
  float colorVar=fbm(warped*3.0+vec2(t*0.5),3.0)*0.08*u_noise;
  col+=colorVar*(u_c1-u_c3);

  float gamma=1.0/(0.8+u_contrast*0.4);
  col=pow(col,vec3(gamma));
  float gray=dot(col,vec3(0.299,0.587,0.114));
  col=mix(vec3(gray),col,1.0+u_contrast*0.15);

  float grain=hash2(pos+vec2(fract(u_time*60.0)))*2.0-1.0;
  grain*=0.025*u_noise;
  col+=vec3(grain);
  vec2 vigUV=uv*2.0-vec2(1.0);
  col*=1.0-dot(vigUV,vigUV)*0.15;
  col=clamp(col,vec3(0.0),vec3(1.0));
  outColor=vec4(col,1.0);
}`;
