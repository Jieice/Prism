#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform vec4 dims;
uniform vec4 tone;
float hash(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
float g(float p){return exp(-p*p);}
float edge(float x,float v,float s){return 1.-smoothstep(s,s+1./dims.y,abs(x-v));}
vec3 lumber(vec2 p){
 float v=p.y*315.+1.1*sin(p.x*21.+sin(p.y*33.))+.45*sin(p.x*47.+p.y*82.);
 float b=.75+.12*sin(v*2.)+.13*sin(v*.96)+.065*sin(v*9.3)+.12*hash(floor(vec2(p.x*85.,v*2.)))+.11*hash(floor(gl_FragCoord.xy));
 return vec3(.424,.226,.133)*b;
}
vec3 bronze(float t){return vec3(.985,.778,.518)*(.25+.64*g((t+.36)*3.)+.44*g((t+.12)*11.)+.24*g((t-.91)*9.))+.055;}
void main(){
 float x=abs(fragTexCoord.x-.5),y=fragTexCoord.y*.488+.185;
 float a=1.; vec3 c=vec3(.0);float border=.469;
 float px=1./dims.y;
 if(dims.z<.5){
  a=.88*g((y-.591)*34.)*(1.-smoothstep(.384,.51,x));
  if(x<border-.024 && y>.406 && y<.526){
   c=lumber(vec2(x,y))*(.24+.44*edge(y,.409,.001));a=1.;
   c+=.1*vec3(1.,.76,.5)*g((y-.407)*369.);
  }
  if(y>.486&&y<.562){
   float k=(y-.486)/.076;
   if(x<border-.025*(1.-k)){
    c=lumber(vec2(fragTexCoord.x,y*1.96))*(.33+.64*k);
    c+=.068*vec3(1.,.71,.55)*g((y-.548)*72.);
    float slot=fract((x-.292)/.037+.5)-.5;
    if(x>.255)c*=1.-.65*g((slot+.11)*14.);
    a=1.;
   }
  }
 }else{
  a=0.;
  float post=abs(x-.463);
  if(y>.387&&y<.585 && post<.010){
   float r=(x-.463)/.010;
   c=lumber(vec2(y,x))*(1.-.52*smoothstep(.48,.55,r));
   c+=.36*edge(x,.456,.0005)+.21*edge(y,.388,.001);a=1.;
  }
  if(y>.503&&y<.550 && x<.464){
   float top=.514+.003*x;
   a=.46*g((y-top-.007)/.007);
   if(abs(y-top)<.004){c=bronze((y-top)/.004)*(.81+.13*sin(43.*x)+.14*g((x-.32)*17.));a=1.;}
   if(abs(x-.449)<.0027&&y>top){c=bronze((x-.449)/.0027);a=1.;}
  }
  if(x<.473&&y>.545&&y<.6){
   c=lumber(vec2(fragTexCoord.x,y))*(.66+.31*g((x-.228)*5.))*(1.-.48*smoothstep(.574,.598,y));
   if(y<.554)c=lumber(vec2(fragTexCoord.x,2.*y))*1.34;
   c+=vec3(.42,.32,.22)*edge(y,.546,.00055)+.118*edge(y,.554,.00018);
   c*=1.-.65*edge(y,.595,.0014)-.45*edge(x,.451,.0004);
   if(x<.048&&abs(y-.575)<.015){
     float trim=min(.048-x,.015-abs(y-.575));
     c=vec3(.1,.074,.054)+bronze((y-.575)/.015)*.088+.41*bronze((y-.575)/.015)*edge(trim,.001,.00065);
    }
   if(abs(x-.462)<.005){vec2 q=vec2((x-.462)*dims.x/dims.y,y-.574);float r=length(q);if(r<.0046)c=bronze(q.y/.0046)*(1.-.8*edge(q.x+q.y,.0,.0003));}
   a=1.;
  }
  if(y>.6 && y<.609&&x>.396 && x<.443){a=1.;c=bronze((x-.42)/.024)*.234;}
 }
 if(a<.001)discard;
 finalColor=vec4(c,a*dims.w);
}
