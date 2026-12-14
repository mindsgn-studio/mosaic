// GLSL ES 3.00 port of nebula/shader.go (MyGo shader language). Keep the two
// in step: same maths, same constants. Written as plain strings so the page
// needs no build plugin.

export const VERT = `#version 300 es
void main(){vec2 p=vec2(float((gl_VertexID<<1)&2),float(gl_VertexID&2));gl_Position=vec4(p*2.0-1.0,0.0,1.0);}`;

export const FRAG = `#version 300 es
precision highp float;
uniform vec2 u_res;uniform float u_time;uniform vec3 u_color;uniform vec3 u_hl;
uniform float u_turb;uniform float u_detail;uniform float u_contrast;uniform float u_edge;
out vec4 outColor;
float hash3(vec3 p){vec3 q=fract(p*0.1031);float d=dot(q,vec3(q.y+33.33,q.z+33.33,q.x+33.33));q=q+vec3(d,d,d);return fract((q.x+q.y)*q.z);}
float vnoise(vec3 p){vec3 i=floor(p);vec3 f=fract(p);vec3 u=f*f*(vec3(3.0)-f*2.0);
float a=hash3(i);float b=hash3(i+vec3(1,0,0));float c=hash3(i+vec3(0,1,0));float d=hash3(i+vec3(1,1,0));
float e=hash3(i+vec3(0,0,1));float g=hash3(i+vec3(1,0,1));float h=hash3(i+vec3(0,1,1));float k=hash3(i+vec3(1,1,1));
float x1=mix(mix(a,b,u.x),mix(c,d,u.x),u.y);float x2=mix(mix(e,g,u.x),mix(h,k,u.x),u.y);
return mix(x1,x2,u.z);}
float fbm(vec3 p,float detail){float sum=0.0;float norm=0.0;float amp=0.5;vec3 q=p;
for(int i=0;i<6;i++){float w=clamp(detail-float(i),0.0,1.0);sum+=vnoise(q)*amp*w;norm+=amp*w;
q=q*2.03+vec3(17.1,9.2,5.7);amp*=0.5;}return sum/max(norm,0.0001);}
void main(){
vec2 pos=vec2(gl_FragCoord.x,u_res.y-gl_FragCoord.y);
vec2 rs=u_res;float m=min(rs.x,rs.y);vec2 uv=(pos-rs*0.5)/(m*0.5);float r=length(uv);
float px=2.0/m;float soft=max(u_edge*0.5,px*1.5);
float cover=1.0-smoothstep(1.0-soft,1.0,r);
if(cover<=0.0){outColor=vec4(0.0);return;}
float z=sqrt(max(1.0-r*r,0.0));vec3 n=normalize(vec3(uv.x,uv.y,z));
float a=u_time*0.12;float ca=cos(a);float sa=sin(a);
vec3 q=vec3(n.x*ca+n.z*sa,n.y,n.z*ca-n.x*sa)*1.7;
float tw=(1.0-r)*u_turb*1.4+u_time*0.05;float ct=cos(tw);float st=sin(tw);
q=vec3(q.x*ct-q.y*st,q.x*st+q.y*ct,q.z);
float t=u_time*0.35;
float w1=fbm(q+vec3(0.0,t,0.0),u_detail);
float w2=fbm(q*1.3+vec3(5.2,1.3-t*0.8,2.8),u_detail);
vec3 warp=vec3(w1,w2,w1*w2)-vec3(0.5,0.5,0.25);
float f=fbm(q+warp*(u_turb*2.2)+vec3(t*0.6,0.0,t*0.3),u_detail);
float tt=clamp((f-0.5)*u_contrast+0.5,0.0,1.0);
vec3 col=mix(u_color*0.12,u_color,tt);
float hl=smoothstep(0.6,1.0,tt)*(0.4+0.6*w1);col=mix(col,u_hl,hl);
vec3 ldir=normalize(vec3(-0.5,-0.6,0.65));float diff=max(dot(n,ldir),0.0);
col=col*(0.3+0.85*diff);
float rim=pow(1.0-z,3.0);col=col+mix(u_color,u_hl,0.5)*rim*0.6;
vec3 hv=normalize(ldir+vec3(0.0,0.0,1.0));float spec=pow(max(dot(n,hv),0.0),40.0);
col=col+u_hl*spec*0.22;col=min(max(col,vec3(0.0)),vec3(1.0));
outColor=vec4(col*cover,cover);}`;
