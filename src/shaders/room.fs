#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 tone,view;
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
 vec2 p=(uv-vec2(.32,.32))*min(vec2(1.),vec2(aspect,1./aspect))+vec2(.32,.32);
 vec3 c=texture(texture0,p).rgb;
 float t=view.w;
 float scrim=smoothstep(.458,.579,uv.x);
 float floorShade=smoothstep(.64,1.,uv.y);
 float topShade=1.-smoothstep(.0,.17,uv.y);
 float shade=1.-.35*floorShade-.12*topShade;
 vec2 lamp=(p-vec2(.457,.303))*vec2(12.,6.7);
 float power=view.z<.5?1.:(view.z>1.5?.69:.08);
 if(uv.x<.59){
    float glass=(1.-smoothstep(.424,.45,p.y))*smoothstep(.005,.008,abs(p.x-.16))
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
    c+=power*exp(-dot(lamp,lamp))*(vec3(.18,.094,.026)+vec3(.18,.148,.067)*smoothstep(.36,.66,c.r));
 }
 c*=shade;
 vec3 panel=vec3(.027,.026,.034)+tone.rgb*.037+vec3(.025,.014,.009)*power;
 c=mix(c,c*.115+panel,scrim);
 c*=1.-view.y*(.66*floorShade+.47*topShade);
 finalColor=vec4(c,tone.a);
}
