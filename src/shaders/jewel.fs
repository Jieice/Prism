in vec2 fragTexCoord;
vec3 front(vec2 p,float lod){
 vec2 uv=p+.5;
 float x=uv.x,y=uv.y;
 float ex=.5-abs(p.x),ey=.5-abs(p.y),edge=min(ex,ey);
 float l=x+.54*y+pose.x*.67-.83*pose.y;
 float ratio=float(textureSize(texture0,0).x)*tint.w;
 float gain=mix(.63,.26,smoothstep(.55,1.6,ratio));
 vec3 col=coverArt(uv,lod,gain*smoothstep(.44,.89,solo.z)*(1.-smoothstep(.8,1.6,lod)));
 float grazing=band(l,1.44*solo.w-.58,.124)*solo.w;
 col+=ivory*(.082*grazing+.038*solo.y*band(x,.84,.19));
 col*=1.-.21*band(x,.026,.005)-.23*band(x,.998,.005);
 col+=ivory*(.026*band(l,.45,.25)+.022*band(l,1.19,.32)+.087*band(x,.015,.007));
 col+=.013*(noise(gl_FragCoord.xy)-.5);
 col+=ivory*(.26*stripe(edge-.001,.0008)+.08*stripe(x-.033,.0006))*(.6+.4*cos(l*4.));
 col+=.075*ivory*band(ey,.002,.006)*band(x,.16,.36);
 vec3 rimLight=lighting.x<.5?vec3(.61,.78,1.):(lighting.x<1.5?silver:vec3(1.,.67,.38));
 col*=.82+.18*smoothstep(.0,.34,1.-y)+.075*(1.-x);
 col+=rimLight*(.065*band(l,.41,.18)+.16*band(ey,.003,.003)*(1.-y));
 col+=ivory*.14*band(x,.995,.003)*band(y,.43,.38);
 if(lighting.z>.5){
   float tooth=noise(floor(uv*720.))-.5;
   float coat=band(l+.009*tooth,.21,.049)+.56*band(l,.31,.027);
   float pane=l+.23*solo.w;
   float gloss=.14*band(pane,.52,.19)+.07*band(pane,.39,.023)+.08*band(pane,1.34,.16);
   col*=1.-.15*smoothstep(.61,1.,y);
   col+=rimLight*(1.-col)*(.17*coat+gloss+.022*tooth+.32*band(edge,.002,.002));
 }
 return col;
}
vec4 trace(vec3 o,vec3 d,float lod){
 vec3 inv=1./d;
 vec3 a=(-halfBox-o)*inv,b=(halfBox-o)*inv;
 vec3 n=min(a,b),f=max(a,b);
 float t=max(n.x,max(n.y,n.z));float farT=min(f.x,min(f.y,f.z));
 if(t>farT){
  if(pose.w<.012)return vec4(0.);
  float hit=(-.023-o.z)/d.z;
  return vinyl((o+hit*d).xy-vec2(pose.w,0.),lod,footprint(d,hit));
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
void main(){
 vec2 p=region.xy+region.zw*fragTexCoord;
 float lod=max(0.,log2(float(textureSize(texture0,0).x)*tint.w)-.46);
 vec3 origin=local(vec3(0.,0.,D)),dir=local(vec3(p,-D));
 rayX=dFdx(dir);rayY=dFdy(dir);
 if(solo.x>.5){
  mat2 dp=footprint(dir,-origin.z/dir.z);
  vec2 top=(origin-dir*(origin.z/dir.z)).xy;
  finalColor=vinyl(top,lod,dp);finalColor.a*=state.z;return;
 }
 vec3 o=origin,d=dir;
 vec4 face=trace(o,d,lod);
 float factor=state.y;
 if(face.a<.001 && p.y>.403 && solo.z>.92){
  float dist=max(p.y-.47,0.);
  o.y=1.-o.y;d.y=-d.y;rayX.y=-rayX.y;rayY.y=-rayY.y;
  face=trace(o,d,lod+2.6+dist*18.);
  face.a*=.15*exp(-dist*13.)*(1.-smoothstep(.53,.70,p.y));
  factor*=.82;
 }
 if(face.a<.001)discard;
 finalColor=vec4(mix(vec3(.034,.030,.034),face.rgb,factor),state.z*face.a);
}
