// GLSL ES 3.00 port of metal/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants.
export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;
uniform float u_time;
uniform float u_bw, u_rad, u_soft, u_opacity, u_glow, u_sheen, u_bands, u_sharp, u_dist, u_noise, u_bevel, u_contrast, u_dir;
uniform vec3 u_c0, u_c1, u_c2, u_c3, u_c4, u_c5;
out vec4 outColor;

vec3 wrap289v3(vec3 v){return v-floor(v*(1.0/289.0))*vec3(289.0);}
vec2 wrap289v2(vec2 v){return v-floor(v*(1.0/289.0))*vec2(289.0);}
vec3 hashPermute(vec3 v){return wrap289v3(((v*34.0)+vec3(1.0))*v);}

float simplexNoise(vec2 point){
  const float c1=0.366025403784439;
  const float c2=0.211324865405187;
  vec2 cell=floor(point+dot(point,vec2(c1)));
  vec2 local=point-cell+dot(cell,vec2(c2));
  vec2 offset=local.x>local.y?vec2(1.0,0.0):vec2(0.0,1.0);
  vec2 cx=local+vec2(c2); cx-=offset;
  vec2 cz=local-vec2(0.577350269189626);
  cell=wrap289v2(cell);
  vec3 perm=hashPermute(hashPermute(vec3(cell.y)+vec3(0.0,offset.y,1.0))+vec3(cell.x)+vec3(0.0,offset.x,1.0));
  vec3 att=max(vec3(0.5-dot(local,local),0.5-dot(cx,cx),0.5-dot(cz,cz)),vec3(0.0));
  att*=att; att*=att;
  vec3 gv=2.0*fract(perm*0.024390243902439)-vec3(1.0);
  vec3 gh=abs(gv)-vec3(0.5);
  vec3 go=floor(gv+vec3(0.5));
  vec3 gb=gv-go;
  att*=(vec3(1.79284291400159)-0.85373472095314*(gb*gb+gh*gh));
  vec3 grad=vec3(gb.x*local.x+gh.x*local.y, gb.y*cx.x+gh.y*cx.y, gb.z*cz.x+gh.z*cz.y);
  return 130.0*dot(att,grad);
}

vec3 paletteStop(float i){
  vec3 c=u_c0;
  if(i==1.0)c=u_c1;
  if(i==2.0)c=u_c2;
  if(i==3.0)c=u_c3;
  if(i==4.0)c=u_c4;
  if(i==5.0)c=u_c5;
  return c;
}
vec3 palette(float t){
  float position=clamp(t,0.0,1.0)*5.0;
  float index=floor(position);
  float m=position-index;
  float sh=max(u_sharp,0.001);
  m=clamp((m-0.5)*sh+0.5,0.0,1.0);
  m=m*m*(3.0-2.0*m);
  return mix(paletteStop(index),paletteStop(index+1.0),m);
}
float roundedBox(vec2 point,vec2 halfSize,float radius){
  radius=clamp(radius,0.0,min(halfSize.x,halfSize.y));
  vec2 q=abs(point)-halfSize+vec2(radius);
  return min(max(q.x,q.y),0.0)+length(max(q,vec2(0.0)))-radius;
}

void main(){
  vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
  vec2 rs=u_res;
  float thickness=max(u_bw,0.5);
  float softness=max(u_soft,0.001);
  float bleed=u_glow>0.0?max(u_bw*4.0,8.0):0.0;
  vec2 center=rs*0.5;
  vec2 point=pos-center;
  vec2 halfSize=max(center-vec2(bleed+thickness*0.5),vec2(0.5));
  float distance=roundedBox(point,halfSize,u_rad-thickness*0.5);
  float across=clamp(distance/thickness+0.5,0.0,1.0);
  vec2 normalized=point/halfSize;
  float along=atan(normalized.y,normalized.x)/6.283185307179586+0.5;
  float rimNoise=simplexNoise(vec2(along*3.0*u_noise,u_time*0.35));
  float bodyNoise=simplexNoise(normalized*(2.0*u_noise)+vec2(u_time*0.2));
  float sweep=(along+u_dir/6.283185307179586)*u_bands;
  sweep+=u_time*0.5;
  sweep+=(rimNoise*0.35+bodyNoise*0.65)*u_dist;
  sweep+=(across-0.5)*0.6;
  float ramp=abs(fract(sweep)*2.0-1.0);
  vec3 color=palette(ramp);
  float micro=abs(fract(sweep*3.0+bodyNoise*0.4)*2.0-1.0);
  color*=0.88+0.24*micro;
  float curve=1.0-abs(across*2.0-1.0);
  color*=mix(1.0,0.3+0.7*pow(curve,0.45),u_bevel);
  float sheenPhase=fract(along-u_time*0.12);
  float sheenDistance=min(sheenPhase,1.0-sheenPhase);
  color+=vec3(exp(-sheenDistance*sheenDistance*400.0)*u_sheen*(0.55+0.45*curve));
  float gamma=max(u_contrast,0.001);
  color=pow(max(color,vec3(0.0)),vec3(gamma));
  color=clamp(color,vec3(0.0),vec3(1.0));
  float band=1.0-smoothstep(thickness*0.5-softness,thickness*0.5+softness,abs(distance));
  float glowRadius=max(thickness*3.0,6.0);
  float glowFalloff=clamp(1.0-max(distance-thickness*0.5,0.0)/glowRadius,0.0,1.0);
  float glow=u_glow*glowFalloff*glowFalloff*step(0.0,distance);
  float alpha=clamp(band+glow,0.0,1.0)*u_opacity;
  outColor=vec4(color*alpha,alpha);
}`;
