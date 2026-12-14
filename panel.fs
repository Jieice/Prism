#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform vec4 detail;
float sq(float x){return x*x;}
float glint(float x,float w){return exp(-sq(x/w));}
float hash(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
void main(){
 vec2 p=(fragTexCoord-.5)*2.;float r=length(p);float a=atan(p.y,p.x);
 vec3 gold=vec3(.99,.787,.54),silver=vec3(.928,.927,.972);
 float shine=.43+.22*cos(3.*a+.9)+.16*sin(6.*a)+.13*glint(sin(2.*a+.3),.21);
 float grain=hash(gl_FragCoord.xy);
 vec3 c=mix(gold,silver,.77)*shine;
 if(detail.x<.5){
  c=vec3(.094,.093,.103)+.017*grain+gold*.044*glint(p.x+.52*p.y+.42,.71)-.026*p.y;
  c+=.021*hash(floor(gl_FragCoord.xy*vec2(.007,1.)));
  vec2 d=abs(p*detail.yz*.5)-detail.yz*.5+20.;
  float edge=20.-length(max(d,vec2(0)));
  c+=gold*(.18-.11*p.y)*glint(edge-1.,.88);
  c*=1.-.28*glint(edge-4.,1.4);
  finalColor=vec4(c,smoothstep(.0,1.4,edge)*detail.w);return;
 }
 if(r>1.)discard;
 if(r>.79){
  c*=.71+.28*cos(115.*a)+.10*cos(r*208.);
  c+=.29*glint(r-.803,.013)+.18*glint(r-.958,.009);
 }else{
  c=(.29+shine*.32)*vec3(.52,.514,.525)+.032*grain-.068*p.y;
  c+=.019*cos(73.*r)+.018*cos(87.*r);
  c+=.14*glint(r-.759,.015);
  vec2 v=vec2(cos(detail.y),sin(detail.y));
  float tick=length(p-v*clamp(dot(p,v),.432,.68));
  c=mix(c,gold,1.-smoothstep(.022,.052,tick));
 }
 finalColor=vec4(c,(1.-smoothstep(.97,1.,r))*detail.w);
}
