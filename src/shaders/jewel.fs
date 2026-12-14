#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 lighting;
uniform vec4 pose;   // yaw, pitch, roll, extension
uniform vec4 state;  // rotation, brightness, opacity, artwork
uniform vec4 region;
uniform vec4 tint;
uniform vec4 solo;   // turntable, progress, arm lift, ambient time
const float D=4.5;
const vec3 ivory=vec3(1.,.897,.704);
const vec3 silver=vec3(.84,.90,1.);
const vec3 halfBox=vec3(.5,.5,.018);
float sat(float x){return clamp(x,0.,1.);}
float sq(float x){return x*x;}
float band(float x,float c,float w){return exp(-sq((x-c)/w));}
float stripe(float x,float w){return 1.-smoothstep(w,w+tint.w,abs(x));}
float noise(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
mat2 rot(float a){float c=cos(a),s=sin(a);return mat2(c,-s,s,c);}
vec3 local(vec3 v){v.xy=rot(pose.z)*v.xy;v.xz=rot(-pose.x)*v.xz;v.yz=rot(pose.y)*v.yz;return v;}
vec3 art(vec2 p,float lod){
 if(state.w>.5)return textureLod(texture0,clamp(p,.001,.999),lod).rgb;
 vec2 q=p-vec2(.49,.41);float r=length(q);float a=atan(q.y,q.x);
 float arch=length((q-vec2(.02,.19))*vec2(1.,.92));
 float ink=.16+.6*smoothstep(-.25,.47,q.y)+.145*cos(7.*q.x+2.*q.y);
 vec3 c=mix(vec3(.081,.054,.068),vec3(.77,.43,.23),ink);
 if(arch<.377 && arch>.155)c+=ivory*.38*pow(.5+.5*cos(arch*316.),2.);
 if(length(q-vec2(.0,-.16))<.118)c=ivory*.86;
 return c;
}
vec3 label(vec2 p,float r,float b,float lod){
 vec2 q=rot(state.x)*p/.316;
 vec3 paper=mix(vec3(.91,.69,.47),tint.rgb,.44)+.15;
 vec3 print=art(q+.5,lod+1.4);
 vec3 c=mix(print,paper,.22)+.037*(noise(floor(q*230.))-.5);
 if(r>.271)c=paper*(.94+.06*cos(b*2.));
 if(r>.281 && r<.301){
   float type=fract(b*44.56);
   if(abs(sin(b*3.))>.32 && type<.54 && noise(vec2(floor(b*44.56),2.))>.17)c*=.42;
 }
 c+=.14*stripe(r-.255,.002)-.16*stripe(r-.26,.002);
 c*=1.-.65*stripe(r-.316,.002)-.42*stripe(r-.274,.001);
 c+=.06*(noise(floor(q*430.))-.5);
 if(r<.053)c=paper*(.92-.38*stripe(r-.048,.003));
 if(r<.026)c=solo.x>.5?vec3(.42+.38*cos(b+state.x)+.19*sin(200.*r)):vec3(.024);
 return c;
}
vec4 vinyl(vec2 p,float lod){
 float r=length(p)/.486;
 float aa=tint.w*1.5;
 if(r>1.+aa)return vec4(0.);
 float a=atan(p.y,p.x),b=a-state.x;
 float axis=a+.035*sin(lighting.y*.62)+.22*pose.x+.36*pose.y+.022*sin(3.*b+r*6.);
 float facet=sin(axis+.91);
 float broad=band(facet,0.,.36), gleam=band(facet,.048,.103);
 float crossLight=band(cos(axis+.41),0.,.135);
 float cuts=band(r,.535,.007)+band(r,.646,.006)+band(r,.78,.006)+band(r,.882,.006);
 float radius=r+.00065*sin(b)+.00025*cos(5.*b);
 float rings=.56+.28*cos(441.*radius)+.16*cos(685.*radius);
 float grain=noise(floor(vec2(radius*590.,b*12.)));
 float tracks=1.-.48*cuts+.14*sin(63.*r)+.065*cos(135.*r);
 vec3 env=mix(silver,ivory,.45+.30*sin(axis));
 float spiral=cos(543.*radius-b);rings+=.085*spiral*(1.-smoothstep(.002,.004,tint.w));
 if(lighting.x>.5)env=mix(env,lighting.x>1.5?vec3(1.,.51,.29):silver,.42);
 vec3 c=vec3(.026,.026,.034)+(.016+.028*rings+.022*grain)*tracks;
 c+=env*(.196*broad+.145*gleam+.085*crossLight)*(.5+.83*rings)*tracks;
 c+=mix(tint.rgb,ivory,.37)*.086*band(sin(axis-1.07),0.,.43);
 c+=.077*ivory*band(facet,-.28,.025)*(.4+.6*rings);
 c+=vec3(.116,.054,.019)*band(facet,.022,.12)*(.3+rings)*smoothstep(.41,.56,r);
 c*=1.-.55*cuts;
 c+=.08*stripe(r-.531,.0009)+.068*stripe(r-.641,.0007)+.08*stripe(r-.775,.0009)+.06*stripe(r-.879,.0007);
 if(r<.438){
  c=vec3(.035,.036,.044)+env*(.16*broad+.036*crossLight)+.05*stripe(r-.428,.002);
  c+=.066*stripe(sin(108.*r-b),.055)+.105*stripe(r-.345,.002);
  if(r<.326)c=label(p,r,b,lod);
 }
 if(r>.958){
   c=vec3(.032,.031,.04)+env*.17*broad;
   c+=.116*stripe(r-.963,.001)+.047*stripe(r-.974,.002)+.13*stripe(r-.987,.002);
   c+=mix(silver,ivory,.55)*(.33+.29*sin(a-.84))*stripe(r-.996,.002);
 }
 if(solo.x<.5)c*=.27+.73*smoothstep(.475,.613,p.x+pose.w);
 return vec4(c,1.-smoothstep(1.-aa,1.+aa,r));
}
vec3 front(vec2 p,float lod){
 vec2 uv=p+.5;
 float x=uv.x,y=uv.y;
 float ex=.5-abs(p.x),ey=.5-abs(p.y),edge=min(ex,ey);
 float l=x+.54*y+pose.x*.67-.83*pose.y;
 vec3 col=art(uv,lod);
 float grazing=band(l,1.44*solo.w-.58,.124)*solo.w;
 col+=ivory*(.082*grazing+.059*solo.y*band(x,.84,.19));
 col*=1.-.21*band(x,.026,.005)-.23*band(x,.998,.005);
 col+=ivory*(.045*band(l,.45,.25)+.03*band(l,1.19,.32)+.087*band(x,.015,.007));
 col+=.028*(noise(gl_FragCoord.xy)-.5);
 col+=ivory*(.26*stripe(edge-.001,.0008)+.08*stripe(x-.033,.0006))*(.6+.4*cos(l*4.));
 col+=.075*ivory*band(ey,.002,.006)*band(x,.16,.36);
 return col;
}
vec4 trace(vec3 o,vec3 d,float lod){
 vec3 inv=1./d;
 vec3 a=(-halfBox-o)*inv,b=(halfBox-o)*inv;
 vec3 n=min(a,b),f=max(a,b);
 float t=max(n.x,max(n.y,n.z));float farT=min(f.x,min(f.y,f.z));
 if(t>farT){
  if(pose.w<.012)return vec4(0.);
  return vinyl((o+((-.023-o.z)/d.z)*d).xy-vec2(pose.w,0.),lod);
 }
 vec3 p=o+d*t;
 vec3 col;
 if(t==n.z){col=front(p.xy,lod);if(o.z<0.){float edge=max(abs(p.x),abs(p.y));col=vec3(.082,.065,.059)+tint.rgb*.127+.027*noise(gl_FragCoord.xy)+.21*ivory*stripe(edge-.466,.001); }}
 else{
  float s=p.z+.018;
  float rim=min(s,.036-s);
  float along=t==n.x?p.y:p.x;
  col=.38*art(vec2(p.x+.5,p.y+.5),lod+2.)+.036;
  if(p.x>.49)col*=.18+.82*smoothstep(.009,.018,abs(p.z));
  col+=ivory*(.34*stripe(rim-.002,.001)+.09*stripe(s-.027,.001));
  col+=ivory*.13*band(along,-.31,.19);
 }
 float corners=length(max(abs(p.xy)-halfBox.xy+.006,vec2(0.)));
 return vec4(col,1.-smoothstep(.004,.008,corners));
}
vec3 steel(float a){
 float n=.41+.13*sin(a*3.)+.24*cos(a*2.+.34)+.22*band(sin(a+.6),0.,.12);
 return mix(silver,ivory,.55)*n;
}
vec4 chassis(vec3 o,vec3 d,vec2 p){
 vec3 ctr=vec3(.088,0.,-.126),hs=vec3(.705,.568,.075);
 vec3 n0=(ctr-hs-o)/d,n1=(ctr+hs-o)/d;
 vec3 lo=min(n0,n1),hi=max(n0,n1);
 float t=max(lo.x,max(lo.y,lo.z));
 vec4 result=vec4(0.);
 if(t<min(hi.x,min(hi.y,hi.z))){
  vec3 q=o+d*t-ctr;
  vec3 edge=hs-abs(q);
  float b=t==lo.z?min(edge.x,edge.y):min(edge.z,t==lo.x?edge.y:edge.x);
  float r=length(q.xy+ctr.xy);
  float u=q.x+q.y*.25;
  float grain=noise(gl_FragCoord.xy);
  float v=150.*(t==lo.z?q.y:q.z)+.77*sin(8.*u+2.*sin(5.*q.z))+.37*sin(23.*u);
  vec3 c=vec3(.456,.245,.123)*(.76+.21*cos(v)+.127*cos(4.*v+.33*sin(u*40.))+.09*sin(11.*v)+.21*grain);
  c+=ivory*.067*band(u,-.34,.38);
  if(t==lo.z){
   if(b>.016){
    c*=.91; c+=.053*ivory*band(u,.03,.57)+.021*grain;
    c+=.093*stripe(b-.021,.001);
    c*=.27+.73*smoothstep(.513,.604,r);
    c*=1.-.7*band(length(q.xy+ctr.xy-vec2(.536,-.34)),0.,.09);
    vec2 k=q.xy+ctr.xy;
    for(int i=0;i<3;i++){
     vec2 dial=k-vec2(i==0?-.514:.526+.119*float(i-1),.45);
     float R=length(dial),a=atan(dial.y,dial.x);
     c*=1.-.72*band(length(dial-vec2(.006,.014)),0.,.062);
     if(R<.046)c=steel(a)*(.9-.29*stripe(R-.034,.002))+.11;
     if(R<.028)c*=.44+.18*cos(a*2.);
     if(R<.009&&i==0)c=vec3(1.,.568,.179);
     if(R<.022 && abs(dial.x)<.002 && dial.y<0. && i>0)c=ivory;
    }
    if(k.x>.69&&k.x<.731&&abs(k.y)<.257){
      c*=.32+.53*stripe(k.x-.693,.001)+.48*stripe(k.x-.728,.001);
      if(abs(k.y-.052)<.02)c=steel(k.y*88.);
      if(k.x>.715 && abs(sin(k.y*123.))<.18)c+=.24;
    }
   }
   c+=.25*ivory*stripe(b-.002,.001)+.16*ivory*stripe(b-.013,.001);
  }else{
   c*=t==lo.x?.56:.92;
   c+=.19*ivory*stripe(q.z-.071,.001)+.11*ivory*stripe(q.z+.044,.001);
   if(q.z<-.046)c=vec3(.035)+steel(u*7.)*(.04+.17*stripe(q.z+.052,.001));
   if(q.z>.054)c=vec3(.11,.095,.088)+steel(u*4.)*(.14+.23*stripe(q.z-.068,.001));
   if(abs(q.x-.51)<.053&&abs(q.z-.008)<.013)c=vec3(.055)+.32*ivory*stripe(abs(q.x-.51)-.05,.001);
   if(length(q.xz-vec2(.513,.008))<.005)c=vec3(.99,.63,.27);
  }
  result=vec4(c,1.);
 }
 // 圆柱侧壁按视线求交，金属频闪刻线和顶面保持同一透视。
 float A=dot(d.xy,d.xy),B=dot(o.xy,d.xy),C=dot(o.xy,o.xy)-.512*.512;
 float det=B*B-A*C;
 if(det>0.){
  vec3 c=o+d*((-B-sqrt(det))/A);
  if(c.z<0.&&c.z>-.051){
   float a=atan(c.y,c.x);
   vec3 rim=steel(a*2.36)*(.76+.19*cos(600.*c.z));
   if(c.z<-.01 && c.z>-.036)rim*=.18+.61*smoothstep(-.23,.15,cos(215.*a))*smoothstep(-.6,.43,sin(c.z*507.));
   result=vec4(rim,1.);
  }
 }
 return result;
}
vec4 turntable(vec2 p,float lod,vec4 under){
 float r=length(p),a=atan(p.y,p.x);
 vec4 c=under;
 if(r<.487){
  vec4 record=vinyl(p,lod);
  c=vec4(mix(vec3(.058+.013*cos(550.*r)),record.rgb,solo.w),1.);
  if(r<.015)c=vec4(steel(a)+.12,1.);
 }
 if(r>.485 && r<.512){
   vec3 edge=steel(a)*(.34+.24*cos(r*1890.));
   edge+=steel(a)*(.75*stripe(r-.508,.001)+.93*stripe(r-.49,.001));
   if(r>.495 && r<.501)edge+=.27*ivory*smoothstep(.08,.7,cos(180.*a));
   c=vec4(edge,1.);
 }
 vec2 mount=vec2(.536,-.361);
 vec2 arm=rot(mix(1.77+.596*solo.y,1.375,smoothstep(.13,1.,solo.z)))*(p-mount);
 float dist=length(p-mount);
 float shade=length(vec2(arm.x-clamp(arm.x,-.11,.418),arm.y+.019+.017*solo.z));
 c.rgb*=1.-(.78-.29*solo.z)*band(shade,0.,.02+.012*solo.z);
 if(dist<.071){
   float theta=atan(p.y-mount.y,p.x-mount.x);
   c=vec4(steel(theta)*(.21+.31*stripe(dist-.066,.002)+.62*stripe(dist-.052,.0015))+.031,1.);
   if(dist<.042)c.rgb=steel(theta)*.92+.06+.047*cos(dist*1570.);
 }
 if(arm.x>-.118 && arm.x<.392 && abs(arm.y)<.009){
   c=vec4(steel(arm.y*168.-.8)*1.16,1.);
 }
 if(arm.x>-.128 && arm.x<-.056 && abs(arm.y)<.027){
  c=vec4(steel(arm.y*55.-.8)*(.76+.11*cos(arm.x*900.)),1.);
 }
 if(dist<.022)c=vec4(steel(a*6.)*.39+.1+ivory*.45*stripe(dist-.019,.001),1.);
 vec2 head=rot(.34)*(arm-vec2(.378,0.));
 if(head.x>-.011 && head.x<.073 && abs(head.y)<.022){
   c=vec4(vec3(.095,.091,.088)+ivory*(.24*band(head.y,-.016,.004)+.2*stripe(head.x-.059,.003)),1.);
   if(head.x>.059)c.rgb=ivory*(.62+.28*cos(head.y*119.));
   if(length(vec2(head.x-.024,abs(head.y)-.011))<.004)c.rgb=ivory*.68;
 }
 return c;
}
void main(){
 vec2 p=region.xy+region.zw*fragTexCoord;
 float lod=max(0.,log2(float(textureSize(texture0,0).x)*tint.w)-.46);
 if(solo.x>.5){
  vec3 origin=local(vec3(0.,0.,D)),dir=local(vec3(p,-D));
  vec2 top=(origin-dir*(origin.z/dir.z)).xy;
  if(solo.x>1.5){finalColor=vinyl(top,lod);finalColor.a*=state.z;return;}
  vec4 body=chassis(origin,dir,top);
  vec4 result=turntable(top,lod,body);
  finalColor=vec4(result.rgb,result.a*state.z);return;
 }
 vec3 o=local(vec3(0.,0.,D));vec3 d=local(vec3(p,-D));
 vec4 face=trace(o,d,lod);
 float factor=state.y;
 if(face.a<.001 && p.y>.403 && solo.z>.92){
  float dist=max(p.y-.47,0.);
  o.y=1.-o.y;d.y=-d.y;
  face=trace(o,d,lod+2.6+dist*18.);
  face.a*=.15*exp(-dist*13.)*(1.-smoothstep(.53,.70,p.y));
  factor*=.82;
 }
 if(face.a<.001)discard;
 finalColor=vec4(mix(vec3(.034,.030,.034),face.rgb,factor),state.z*face.a);
}
