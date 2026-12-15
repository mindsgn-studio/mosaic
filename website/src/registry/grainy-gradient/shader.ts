// GLSL ES 3.00 port of grainy/shader.go (MyGo shader language). Keep the two in
// step: same maths, same constants. Written as plain strings so the page needs
// no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_time;
uniform vec3 u_color0;
uniform vec3 u_color1;
uniform vec3 u_color2;
uniform vec3 u_color3;
uniform vec3 u_color4;
uniform float u_count;
uniform float u_amplitude;
uniform float u_grain;
uniform float u_grainSize;
uniform float u_grainEnabled;
uniform float u_brightness;
out vec4 outColor;

float hash3(vec3 p){
  vec3 q=fract(p*0.1031);
  float d=dot(q,vec3(q.y+33.33,q.z+33.33,q.x+33.33));
  q=q+vec3(d);
  return fract((q.x+q.y)*q.z);
}

float vnoise(vec3 p){
  vec3 i=floor(p);
  vec3 f=fract(p);
  vec3 u=f*f*(vec3(3.0)-f*2.0);
  float a=hash3(i);
  float b=hash3(i+vec3(1,0,0));
  float c=hash3(i+vec3(0,1,0));
  float d=hash3(i+vec3(1,1,0));
  float e=hash3(i+vec3(0,0,1));
  float g=hash3(i+vec3(1,0,1));
  float h=hash3(i+vec3(0,1,1));
  float k=hash3(i+vec3(1,1,1));
  float x1=mix(mix(a,b,u.x),mix(c,d,u.x),u.y);
  float x2=mix(mix(e,g,u.x),mix(h,k,u.x),u.y);
  return mix(x1,x2,u.z);
}

float blob(vec2 uv,float t,float fi,float count){
  float ang=fi*6.2831853/count;
  float ox=sin(t+ang)*u_amplitude+vnoise(vec3(t*0.3,fi,0.0))*u_amplitude*0.5;
  float oy=cos(t*0.8+ang)*u_amplitude+vnoise(vec3(0.0,t*0.3,fi))*u_amplitude*0.5;
  float radius=0.35+vnoise(vec3(fi,t*0.2,0.0))*0.1;
  vec2 pos=vec2(0.5,0.5)+vec2(cos(ang),sin(ang))*radius+vec2(ox,oy);
  float d=length(uv-pos);
  float w=exp(-d*d*6.0);
  w=w*(1.0+vnoise(vec3(uv.x*3.0,uv.y*3.0,t*0.5+fi))*0.2);
  return max(w,0.0);
}

void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 uv=pos/u_res;
  float t=u_time;
  vec3 color=vec3(0.0);
  float total=0.0;
  if(u_count>=1.0){float w=blob(uv,t,0.0,u_count);color+=u_color0*w;total+=w;}
  if(u_count>=2.0){float w=blob(uv,t,1.0,u_count);color+=u_color1*w;total+=w;}
  if(u_count>=3.0){float w=blob(uv,t,2.0,u_count);color+=u_color2*w;total+=w;}
  if(u_count>=4.0){float w=blob(uv,t,3.0,u_count);color+=u_color3*w;total+=w;}
  if(u_count>=5.0){float w=blob(uv,t,4.0,u_count);color+=u_color4*w;total+=w;}
  color=color/max(total,0.001);
  color=color+vec3(u_brightness);
  if(u_grainEnabled>0.5){
    float scale=u_res.x/u_grainSize;
    float g=vnoise(vec3(uv.x*scale,uv.y*scale,t*0.5))*u_grain;
    color=color+vec3(g)*(vec3(1.0)-abs(color*2.0-vec3(1.0)));
  }
  color=clamp(color,vec3(0.0),vec3(1.0));
  outColor=vec4(color,1.0);
}`;
