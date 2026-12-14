#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform vec4 dims,tone;
float hash(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
float g(float p){return exp(-p*p);}
float edge(float x,float v,float s){return 1.-smoothstep(s,s+1./dims.y,abs(x-v));}
vec3 lumber(vec2 p){
 float v=p.y*460.+2.*sin(p.x*13.+sin(p.y*22.))+.54*sin(p.x*35.+p.y*47.);
 float b=.77+.12*sin(v*2.)+.094*sin(v*.96)+.055*sin(v*8.3)+.115*hash(floor(vec2(p.x*85.,v*2.)))+.12*hash(gl_FragCoord.xy);
 return vec3(.514,.282,.155)*b;
}
vec3 bronze(float t){return vec3(.997,.773,.47)*(.26+.69*g((t+.36)*3.)+.42*g((t+.12)*11.)+.25*g((t-.91)*9.))+.045;}
void main(){
 float u=fragTexCoord.x,x=abs(u-.5),y=fragTexCoord.y*.365+.45;
 float a=0.,lamp=.64+.54*g((u-.38)*3.);vec3 c=vec3(0.);
 if(dims.z<.5){
  if(y<.576)discard;
  c=lumber(vec2(u,y*1.33))*(.21+.65*smoothstep(.576,.704,y))*lamp;
  c+=.073*vec3(1.,.53,.21)*g((y-.676)*67.);
  a=smoothstep(.57,.605,y)*(1.-smoothstep(.727,.795,y));
 }else{
  float post=(x-.466)*dims.x/dims.y;
  if(y>.543&&y<.664&&abs(post)<.009){c=bronze(post/.009)*.86;a=1.;}
  float top=.545+.003*x;
  if(y>.524&&y<.58){
   float shaft=(y-top)/.0065;
   if(abs(shaft)<1.){c=bronze(shaft)*(.86+.083*cos(28.*x)+.19*g((x-.35)*16.));a=1.;}
   else if(a==0.)a=.52*g((y-top-.013)/.007);
   vec2 k=vec2(post,y-top);float r=length(k);
   if(r<.018){float t=atan(k.y,k.x);c=bronze(sin(t*2.)*.67)*.89+.23*edge(r,.015,.0004)-.22*edge(r,.011,.0008);a=1.;}
  }
  if(y>.692){
   c=lumber(vec2(u,1.71*y))*lamp*(.88-.67*smoothstep(.696,.781,y));
   c+=vec3(.5,.36,.22)*edge(y,.693,.00074)+.154*edge(y,.702,.0006);
   c*=1.-.51*edge(y,.71,.00075);a=1.-smoothstep(.747,.802,y);
   float trim=min(.054-x,.019-abs(y-.735));
   if(trim>0.){
    c=vec3(.103,.075,.053)+bronze((y-.735)/.020)*.097+.57*bronze((y-.735)/.019)*edge(trim,.0014,.00064);
    if(abs(x-.047)*dims.x/dims.y<.0035&&abs(y-.735)<.004)c=bronze((y-.735)/.004)*.68;
    a=1.;
   }
  }
 }
 if(a<.001)discard;
 finalColor=vec4(c,a*dims.w);
}
