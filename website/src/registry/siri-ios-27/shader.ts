// GLSL ES 3.00 port of sirios27/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants.
export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_time, u_level, u_amp, u_thick, u_hue, u_exposure, u_strands, u_usePal;
uniform vec3 u_c0, u_c1, u_c2;
out vec4 outColor;
const float PI=3.141592653589793;

vec3 spectrum(float t){
  return vec3(
    0.5+0.5*cos(2.0*PI*(t+0.00)),
    0.5+0.5*cos(2.0*PI*(t+0.33)),
    0.5+0.5*cos(2.0*PI*(t+0.67))
  );
}
vec3 tint(float t){
  if(u_usePal>0.5){
    float f=fract(t);
    float s=f*2.0;
    if(s<1.0)return mix(u_c0,u_c1,s);
    return mix(u_c1,u_c2,s-1.0);
  }
  return spectrum(t);
}
void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 uv=(pos-u_res*0.5)/u_res.y;
  float e=0.06+u_level*0.94;
  float env=pow(max(cos(uv.x*PI*1.3),0.0),2.9);
  vec3 col=vec3(0.0);
  float count=max(1.0,u_strands);
  for(int i=0;i<8;i++){
    float fi=float(i);
    float weight=clamp(count-fi,0.0,1.0);
    float ph=fi*1.7;
    float freq=2.0+fi*0.35;
    float spd=1.4+fi*1.2;
    float w=sin(uv.x*freq+u_time*spd+ph)*0.60+sin(uv.x*freq*1.1-u_time*spd*0.7+ph*1.7)*0.40;
    float amp=(0.1+0.02*e)*env*u_amp;
    float y=w*amp;
    float d=abs(uv.y-y);
    float thick=(0.001+0.05*e)*(0.35+env)*u_thick;
    float g=thick/(d+thick*0.45);
    g=g*g;
    float h=fi/count+uv.x*0.30+u_time*0.04+u_hue;
    col+=tint(h)*g*env*weight;
  }
  col*=0.45+0.7*e;
  col=1.0-exp(-col*u_exposure);
  float a=clamp(max(col.r,max(col.g,col.b)),0.0,1.0);
  outColor=vec4(col*a,a);
}`;
