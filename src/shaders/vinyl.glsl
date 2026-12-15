#version 330
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 lighting;
uniform vec4 pose;   // yaw, pitch, roll, extension
uniform vec4 state;  // rotation, brightness, opacity, artwork
uniform vec4 region;
uniform vec4 tint;
uniform vec4 solo;   // mode, arm angle, arm lift, record opacity (deck)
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
// 在分支外取射线导数，倾斜平面上一个像素覆盖的范围随深度变化。
vec3 rayX,rayY;
mat2 footprint(vec3 d,float t){
 return mat2(rayX.xy-d.xy*(rayX.z/d.z),rayY.xy-d.xy*(rayY.z/d.z))*t;
}
// 相邻像素的相位差接近半个周期时，周期纹理平滑退回平均亮度。
float detail(float phaseStep){return 1.-smoothstep(1.52,3.141593,phaseStep);}
float inside(float dist,float pixel){return 1.-smoothstep(-.6*pixel,.6*pixel,dist);}
float hairline(float x,float width,float pixel){
 return sat((width+.5*pixel-abs(x))/pixel)-sat((.5*pixel-width-abs(x))/pixel);
}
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
float luma(vec3 c){return dot(c,vec3(.2126,.7152,.0722));}
// 仅增强封面亮度边缘，限制到邻域范围，避免白边和暗边。
vec3 coverArt(vec2 uv,float lod,float strength){
 vec3 c=art(uv,lod);
 if(state.w<.5 || strength<=0.)return c;
 vec2 stepUV=vec2(exp2(lod)/float(textureSize(texture0,0).x),0.);
 vec4 around=vec4(luma(art(uv-stepUV,lod)),luma(art(uv+stepUV,lod)),
                  luma(art(uv-stepUV.yx,lod)),luma(art(uv+stepUV.yx,lod)));
 float y=luma(c);
 float low=min(y,min(min(around.x,around.y),min(around.z,around.w)));
 float high=max(y,max(max(around.x,around.y),max(around.z,around.w)));
 float gain=strength*smoothstep(.012,.075,high-low)*(1.-.62*smoothstep(.24,.72,high-low));
 float boost=clamp((y-dot(around,vec4(.25)))*gain,-.055,.055);
 return clamp(c+clamp(boost,low-y,high-y),0.,1.);
}
vec3 label(vec2 p,float r,float b,float lod,float dr,mat2 dp){
 vec2 q=rot(state.x)*p/.316;
 vec3 paper=mix(vec3(.91,.69,.47),tint.rgb,.44)+.15;
 // 沿透视压缩最强的方向分两次取样，保留另一方向的印刷细节。
 vec2 major=dot(dp[0],dp[0])>dot(dp[1],dp[1])?dp[0]:dp[1];
 vec2 offset=rot(state.x)*major*(.25/.316);
 vec3 ink=.5*(coverArt(q+.5-offset,lod,.38)+coverArt(q+.5+offset,lod,.38));
 vec3 c=mix(ink,paper,.06);
 vec3 border=paper*(.94+.06*cos(b*2.));
 float type=.5+.5*cos(92.*b)*detail(92.*dr/.29);
 border*=1.-.42*type*hairline(r-.291,.009,dr)*smoothstep(.23,.38,abs(sin(b*3.)));
 c=mix(c,border,inside(.271-r,dr));
 c+=.14*hairline(r-.255,.002,dr)-.16*hairline(r-.26,.002,dr);
 c*=1.-.63*hairline(r-.316,.002,dr)-.42*hairline(r-.274,.001,dr);
 c=mix(c,paper*(.92-.38*hairline(r-.048,.003,dr)),inside(r-.053,dr));
 return mix(c,vec3(.024),inside(r-.026,dr));
}
vec4 vinyl(vec2 p,float lod,mat2 dp){
 float r=length(p)/.486;
 float dr=max(.00001,length(normalize(p+vec2(1e-7))*dp)/.486);
 if(r>1.+dr)return vec4(0.);
 float a=atan(p.y,p.x),b=a-state.x;
 float axis=a+.035*sin(lighting.y*.62)+.22*pose.x+.36*pose.y+.022*sin(3.*b+r*6.);
 float facet=sin(axis+.91);
 float broad=band(facet,0.,.36), gleam=band(facet,.048,.103);
 float crossLight=band(cos(axis+.41),0.,.135);
 float cuts=band(r,.535,.007)+band(r,.646,.006)+band(r,.78,.006)+band(r,.882,.006);
 float radius=r+.00065*sin(b)+.00025*cos(5.*b);
 float rings=.56+.135*cos(206.*radius)*detail(206.*dr)
             +.13*cos(329.*radius+.73*sin(41.*radius))*detail(358.*dr)
             +.19*cos(441.*radius)*detail(441.*dr)+.11*cos(685.*radius)*detail(685.*dr);
 float tracks=1.-.48*cuts+.14*sin(63.*r)+.065*cos(135.*r);
 vec3 env=mix(silver,ivory,.45+.30*sin(axis));
 rings+=.055*cos(543.*radius-b)*detail(543.*dr);
 if(lighting.x>.5)env=mix(env,lighting.x>1.5?vec3(1.,.51,.29):silver,.42);
 vec3 c=vec3(.026,.026,.034)+(.027+.028*rings)*tracks;
 c+=env*(.175*broad+.163*gleam+.091*crossLight)*(.5+.83*rings)*tracks;
 c+=mix(tint.rgb,ivory,.37)*.086*band(sin(axis-1.07),0.,.43);
 c+=.112*ivory*band(facet,-.28,.019)*(.37+.7*rings);
 c+=env*(.072*band(facet,.105,.019)+.044*band(facet,.141,.012))*tracks;
 c+=silver*.043*band(cos(axis+.41),.166,.022)*smoothstep(.44,.85,r);
 c+=vec3(.116,.054,.019)*band(facet,.022,.12)*(.3+rings)*smoothstep(.41,.56,r);
 if(lighting.z>.5 && solo.x<.5){
  vec3 key=lighting.x<.5?vec3(.43,.68,1.):env;
  c+=key*(.24*band(facet,-.12,.18)+.21*band(facet,-.14,.034)+.13*crossLight)*(.32+rings)*tracks;
 }
 c*=1.-.63*cuts;
 c+=.135*hairline(r-.531,.0015,dr)+.13*hairline(r-.641,.0013,dr)
    +.125*hairline(r-.775,.0015,dr)+.11*hairline(r-.879,.0013,dr);
 if(r<.438+dr){
  vec3 runout=vec3(.035,.036,.044)+env*(.16*broad+.036*crossLight)+.05*hairline(r-.428,.002,dr);
  runout+=.034*pow(.5+.5*cos(108.*r-b),6.)*detail(216.*dr)+.105*hairline(r-.345,.002,dr);
  if(r<.326+dr){
   float texel=float(textureSize(texture0,0).x)*max(min(length(dp[0]),length(dp[1])),.5*max(length(dp[0]),length(dp[1])))/.316;
   runout=mix(runout,label(p,r,b,max(lod,log2(texel)-.47),dr,dp),inside(r-.326,dr));
  }
  c=mix(c,runout,inside(r-.438,dr));
 }
 if(r>.958-dr){
   vec3 rim=vec3(.032,.031,.04)+env*.17*broad;
   rim+=.116*hairline(r-.963,.001,dr)+.047*hairline(r-.974,.002,dr)+.13*hairline(r-.987,.002,dr);
   rim+=mix(silver,ivory,.55)*(.33+.29*sin(a-.84))*hairline(r-.996,.002,dr);
   c=mix(c,rim,inside(.958-r,dr));
 }
 if(solo.x<.5)c*=.27+.73*smoothstep(.475,.613,p.x+pose.w);
 return vec4(c,inside(r-1.,dr));
}
