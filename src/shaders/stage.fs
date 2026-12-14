#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 light, screen, mood, lighting;
float noise(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
float g(float x){return exp(-x*x);}
float grain(vec2 p){
 vec2 i=floor(p), u=fract(p); u=u*u*(3.-2.*u);
 return mix(mix(noise(i),noise(i+vec2(1.,0.)),u.x),mix(noise(i+vec2(0.,1.)),noise(i+1.),u.x),u.y);
}
void main(){
 vec2 uv=fragTexCoord; float x=uv.x,y=uv.y;
 float dust=noise(gl_FragCoord.xy)-.5;
 vec3 amber=vec3(1.,.565,.273), color=vec3(.062,.044,.037);
 if(lighting.x>.5) amber=lighting.x>1.5?vec3(1.,.36,.12):vec3(.83,.92,1.);
 float calm=max(light.w,mood.y);
 if(calm<1. && y<.82){
  // Quarter-sawn walnut under a narrow, warm spotlight.
  vec2 p=vec2(x*screen.z,y);
  float knot=grain(p*vec2(9.,3.));
  float u=p.x+.012*knot+.002*sin(p.y*13.+x*14.);
  float grainA=grain(vec2(u*88.,p.y*2.4));
  float grainB=grain(vec2(u*526.,p.y*7.));
  float wood=.71+.27*grainA+.19*grainB+.11*knot+.046*sin(u*887.+grainA*4.);
  float batten=fract((x-.654)*48.);
  float flute=(1.-.79*g((batten-.19)*5.2)-.27*g((batten-.3)*5.)+.46*g((batten-.6)*7.));
  wood*=mix(1.,flute,smoothstep(.58,.68,x));
  float falloff=g((x-.38-.11*y)*2.64)*g((y-.33)*1.84);
  float beam=g((x-.32-.13*y)*8.2)*g((y-.26)*3.5);
  vec3 lamp=mix(amber,light.rgb,.21);
  color=wood*(vec3(.114,.062,.042)+lamp*(.52*falloff+.55*beam+.198*g((x-.71)*6.)));
  color*=.43+.57*smoothstep(.0,.151,y);
  color*=1.-.65*smoothstep(.40,.67,y);
  color*=1.-.41*g((x-.553)*420.);
  color+=light.rgb*.1*falloff+amber*.056*beam;
  color=mix(color,vec3(.06,.041,.035),smoothstep(.63,.8,y));
 }
 if(calm>0.){
  vec2 pt=uv*.70+vec2(.12+.05*cos(mood.x*.15),.11+.05*sin(mood.x*.12));
  vec3 cover=mood.z>.5?textureLod(texture0,pt,mood.w).rgb:light.rgb;
  vec3 warm=mix(amber,light.rgb,.39);
  float area=g((x-.247)*3.3)*g((y-.38)*2.74);
  vec3 room=vec3(.065,.055,.059)+warm*area*.39+cover*area*.25;
  room+=warm*(.158*g((x+.228*y-.37)*9.)+.097*g((x+.228*y-.46)*26.))*g((y-.15)*2.8);
  room+=light.rgb*.22*g((x-.89)*2.56)*g((y-.31)*2.5);
  float edge=y+.068*x-.554;
  if(edge>0.){
   float t=edge*123.+.34*sin(8.*x);
   vec3 wood=vec3(.123,.072,.045)*(.72+.31*grain(vec2(x*4.,t))+.16*sin(t*5.3));
   room=mix(room,wood*(.42+1.26*area)+.094*light.rgb*area,mood.y*(1.-smoothstep(.31,.595,x)));
  }
  room*=1.-.52*smoothstep(.66,.96,y);
  color=mix(color,room,calm);
 }
 if(lighting.x>.5){float beam=g((x-.34+y*.29)*4.2); color+=amber*(.06+.105*beam)*g((y-.28)*2.6);}
 color*=1.-.24*smoothstep(.396,.55,abs(x-.5));
 finalColor=vec4(color+dust*.016,1.);
}
