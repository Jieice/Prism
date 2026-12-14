#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 light;
uniform vec4 screen;
uniform vec4 mood; // time, mode, hasCover, texture mip
float noise(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
float bulb(vec2 p,vec2 scale){p*=scale;return exp(-dot(p,p));}
void main(){
 vec2 uv=fragTexCoord;
 vec2 p=vec2((uv.x-screen.x)*screen.z,uv.y-screen.y);
 float t=mood.x*.16;
 vec3 art=light.rgb;
 vec3 ink=vec3(.029,.03,.039);
 vec3 amber=vec3(.98,.685,.422);
 vec3 fill=mix(art,amber,.28);
 vec3 deep=mix(vec3(.19,.25,.34),art,.41);
 float floorY=p.y-screen.w;
 vec2 pt=uv*.70+vec2(.12+.055*cos(t),.11+.058*sin(t));
 vec3 tex=textureLod(texture0,pt,mood.w).rgb;
 if(mood.z<.5)tex=art;
 vec3 bloom=pow(max(tex,vec3(0.)),vec3(1.32))*1.36;
 float flow=p.x+.82*p.y+.085*sin(4.7*p.y+1.9*p.x+t)+.075*sin(3.*p.x-3.*p.y-1.7*t);
 float silk=exp(-pow(abs((flow+.53)*6.),2.))+.38*exp(-pow(abs((flow+.29)*13.),2.));
 float edging=exp(-pow(abs((flow+.68)*25.),2.));
 vec3 col=ink+mix(bloom,fill,.46)*bulb(p+vec2(.11,.05),vec2(1.87,3.35));
 col+=fill*bulb(p+vec2(.38,.085),vec2(2.53,4.88))*.34;
 col+=deep*bulb(p-vec2(.39,-.05),vec2(3.7,4.6))*.73;
 col+=mix(amber,bloom,.74)*bulb(vec2(p.x,floorY+.028),vec2(1.54,9.2))*.30;
 col+=(silk*.18+edging*.035)*mix(fill,bloom,.54)*(1.-smoothstep(.03,.36,p.y));
 col=mix(col,col*vec3(.48,.495,.52),smoothstep(-.034,.05,floorY));
 col+=fill*.063*bulb(vec2(p.x,floorY-.01),vec2(1.42,10.));
 col+=.016*vec3(1.,.82,.68)*bulb(uv-vec2(.5,1.0),vec2(2.,3.));
 if(mood.y>0.){
  vec3 base=col;
  vec3 warm=mix(bloom,fill,.42);
  col=ink+warm*.49*bulb(p+vec2(.10,.13),vec2(1.37,1.88));
  col+=mix(fill,amber,.35)*.48*bulb(p-vec2(.22,.02),vec2(3.9,2.7));
  col+=deep*.42*bulb(p-vec2(.69,-.32),vec2(1.36,3.6));
  col+=(.55*silk+.095*edging)*warm*bulb(p+vec2(.18,.24),vec2(1.62,2.37));
  col+=bloom*.17*bulb(uv-vec2(.88,.74),vec2(3.,3.9));
  col*=1.-.43*smoothstep(.62,1.,uv.y);
  col*=.67;
  col+=vec3(.23,.16,.086)*bulb(uv-vec2(.255,.465),vec2(3.,3.));
  col=mix(base,col,mood.y);
 }
 // Keep light sleeves from washing out the lyrics and title bar.
 float peak=max(max(col.r,col.g),col.b);
 float dim=.43*smoothstep(.36,.79,peak);
 col*=1.-dim*max(1.-smoothstep(.04,.18,uv.y),smoothstep(.455,.599,uv.x)*max(mood.y,1.-smoothstep(.31,.43,screen.x)));
 col*=1.-.32*smoothstep(.28,.59,abs(uv.x-.5));
 float ray=uv.x+.43*uv.y+.023*sin(t);
 float spill=(.75*bulb(vec2(ray-.364,uv.y-.24),vec2(10.,2.87))+.26*bulb(vec2(ray-.484,uv.y-.155),vec2(24.,3.1)));
 col+=mix(amber,art,.36)*.131*spill;
 col*=1.-.31*(1.-smoothstep(.02,.17,uv.y));
 col+=(noise(gl_FragCoord.xy)-.5)*.021;
 finalColor=vec4(col,1.);
}
