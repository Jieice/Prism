#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 tone,view,desk;
float hash(vec2 p){vec3 q=fract(p.xyx*vec3(.1031,.11369,.13787));q+=dot(q,q.yzx+19.19);return fract((q.x+q.y)*q.z);}
float bell(float x){return exp(-x*x);}
float rain(vec2 p,float t,float scale){
 vec2 q=vec2(p.x+.067*p.y,p.y)*vec2(75.,8.)*scale;
 q.y-=t*(1.7+.94*hash(vec2(floor(q.x),scale)));
 vec2 id=floor(q);float rnd=hash(id);
 vec2 d=fract(q)-vec2(.15+.7*rnd,.5);
 return smoothstep(.56,.94,hash(id+23.))*bell(d.x*32./scale)*bell(d.y*11.);
}
float pollen(vec2 p,float t){
 vec2 q=p*vec2(16.,9.)+vec2(-.105,.063)*t;
 vec2 cell=floor(q);float seed=hash(cell);
 vec2 d=fract(q)-.5-.26*vec2(cos(t*.58+seed*38.),sin(t*.44+seed*66.));
 return (.5+.5*cos(t*1.47+seed*32.))*smoothstep(.33,.78,seed)*exp(-dot(d,d)*2400.);
}
void main(){
 vec2 uv=fragTexCoord;
 float aspect=view.x*9./16.;
 vec2 p=(uv-vec2(.5,.43))*min(vec2(1.),vec2(aspect,1./aspect))+vec2(.5,.43);
 float pane=(1.-smoothstep(.29,.37,p.y))*smoothstep(.012,.023,abs(p.x-.19))
           *smoothstep(.013,.024,abs(p.x-.774))*smoothstep(.011,.021,abs(p.x-.976));
 vec3 c=texture(texture0,p).rgb;
 float t=view.w;

 float floorShade=smoothstep(.64,1.,uv.y);
 float topShade=1.-smoothstep(.0,.17,uv.y);
 float shade=1.-.35*floorShade-.12*topShade;
 vec2 lamp=(p-vec2(.243,.303))*vec2(12.,6.7);
 float power=view.z<.5?1.:(view.z>1.5?.69:.08);
 {
    float glass=pane
          *(1.-smoothstep(.001,.055,.073-length(lamp)*.08))*smoothstep(.031,.056,p.x);
    if(view.z<.5){
       float drops=rain(p,t,1.)+.47*rain(p,t,1.7);
       float glint=sin(t*1.95+hash(floor(p*vec2(311.,172.)))*61.);
       c+=glass*(.19*drops*vec3(.74,.86,1.)+.15*glint*c*smoothstep(.56,.92,max(c.r,c.g)));
       c+=vec3(.04,.053,.075)*glass*bell((p.x+.09*p.y-.174)*17.);
    }else{
       float x=p.x+.32*p.y+.026*sin(t*.31);
       float shaft=bell((x-.38)*11.)+.52*bell((x-.463)*38.)+.32*bell((x-.276)*43.);
       vec3 sun=view.z>1.5?vec3(1.,.57,.21):vec3(1.,.94,.76);
       c*=.94+.048*sin(7.*x+t*.47);
       c+=sun*(.098*shaft*(1.-floorShade)+pollen(p,t)*(.23+.27*shaft));
    }
    c+=vec3(.106,.074,.042)*glass*power*bell((p.x+.115*p.y-.35)*38.);
    c+=power*exp(-dot(lamp,lamp))*(vec3(.18,.094,.026)+vec3(.18,.148,.067)*smoothstep(.36,.66,c.r));
 }
 vec3 ambient=view.z<.5?vec3(.52,.71,1.):(view.z>1.5?vec3(1.,.61,.33):vec3(.86,.92,1.));
 c*=shade*(.88+.12*ambient);
 c*=1.-.27*bell((p.y-.48)*13.)*bell((p.x-.28)*3.);
 c+=ambient*.038*bell((p.x-.208)*5.)*bell((p.y-.22)*4.);
 // A broad pool of shade follows the subtitles, leaving both sides of the window open.
 float caption=bell((uv.y-.143)*6.3)*bell((uv.x-.5)*3.05);
 c*=1.-.77*caption;
 // 接触阴影跟随唱机的桌面投影，窗框和地平线保持固定。
 vec2 table=(uv-vec2(.5,.511))*vec2(view.x,1.)/desk.x;
 vec2 sd=abs(table-vec2(.018,.344))-vec2(.72,.179);
 float edge=length(max(sd,0.))+min(max(sd.x,sd.y),0.);
 c*=1.-.72*(1.-smoothstep(-.026,.07,edge))*desk.y;
 if(desk.z>.5){
  float varnish=bell((table.y-.60)*7.)*bell(table.x*1.65);
  c+=ambient*.052*varnish*(.64+.36*cos(table.y*318.+sin(table.x*6.)));
  c+=vec3(.09,.047,.012)*power*bell((p.x-.241)*18.)*bell((p.y-.623)*4.);
 }
 c*=1.-view.y*(.72*smoothstep(.73,.92,uv.y)+.58*topShade);
 c*=1.-.14*smoothstep(.29,.53,abs(uv.x-.5));
 finalColor=vec4(c,tone.a);
}
