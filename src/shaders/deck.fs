in vec3 point,normal,eye;
flat in int material;
vec3 steel(float a){
 float n=.385+.13*sin(a*3.)+.23*cos(a*2.+.34)+.27*band(sin(a+.6),0.,.12);
 n+=.29*band(sin(a+.43),0.,.038)+.18*band(sin(a-1.22),0.,.076);
 return mix(silver,ivory,.55)*n;
}
float fiber(vec2 p){
 vec2 i=floor(p),f=fract(p);f=f*f*(3.-2.*f);
 return mix(mix(noise(i),noise(i+vec2(1,0)),f.x),mix(noise(i+vec2(0,1)),noise(i+1.),f.x),f.y)-.5;
}

vec3 walnut(vec3 p,vec3 n){
 float u=p.x+.19*p.y;
 float v=150.*(abs(n.z)>.7?p.y:p.z)+.77*sin(8.*u+2.*sin(5.*p.z))+.37*sin(23.*u);
 float dv=length(vec2(dFdx(v),dFdy(v)));
 float fine=fiber(vec2(u*17.,v*1.09))*(1.-smoothstep(.42,1.38,dv));
 float deep=fiber(vec2(u*6.7,v*.53));
 float grain=.91+.13*cos(v)*detail(dv)+.088*cos(4.*v+.33*sin(u*40.))*detail(4.*dv)
            +.044*sin(11.*v)*detail(11.*dv)+.06*sin(.43*v+2.*sin(5.*u));
 vec3 c=vec3(.55,.299,.147)*grain*(1.+.34*deep+.31*fine);
 if(n.z>.7){
    c*=.25+.75*smoothstep(.515,.59,length(p.xy));
    c*=1.-.77*band(length(p.xy-vec2(.543,-.344)),0.,.099);
    for(int i=0;i<3;i++)c*=1.-.87*band(length(p.xy-vec2(i==0?-.498:.519+.144*float(i-1),.467)),0.,.067);
 }
 return c;
}
void main(){
 vec3 p=point,n=normalize(normal),v=normalize(eye-p),r=reflect(-v,n);
 vec3 light=lighting.x<.5?vec3(1.,.85,.66):(lighting.x<1.5?vec3(.84,.94,1.):vec3(1.,.61,.34));
 float lit=max(dot(n,normalize(vec3(-.44,-.38,.81))),0.);
 float edge=pow(1.-sat(dot(n,v)),4.);
 float soft=band(r.x,-.39,.33)+.72*band(r.x,.58,.27);
 float strip=band(r.x,-.49,.072)+.64*band(r.x,.66,.045)+.35*band(r.y,-.21,.065);
 vec3 sky=silver*(.16+.23*soft)+light*(.11+.42*strip+.34*lit)+edge*.17;
 vec3 c=sky;
 mat2 dp=mat2(dFdx(p.xy),dFdy(p.xy));
 if(material==0)c=walnut(p,n)*(.49+.52*lit)*mix(vec3(1.),light,.34)+sky*(.033+.18*edge);
 if(material==2)c=vec3(.043,.044,.053)+sky*(.13+.22*edge);
 if(material==3)c=sky*vec3(1.22,.83,.41);
 if(material==4)c=vec3(.024,.025,.032)+sky*.052;
 if(material==5)c=vec3(1.,.52,.15)+sky*.21;
 if(material==6){
    float a=atan(p.y,p.x),da=length(vec2(-p.y,p.x)*dp)/.262;
    float dz=max(.00001,length(vec2(dFdx(p.z),dFdy(p.z))));
    float studs=.5+.5*cos(160.*a)*detail(160.*da);
    float row=hairline(p.z+.019,.004,dz)+hairline(p.z+.032,.003,dz);
    c=mix(steel(a*2.+.32),sky,.31)*(.68+.2*cos(480.*p.z)*detail(480.*dz));
    c=mix(c,sky*(.12+1.21*studs*row),hairline(p.z+.025,.014,dz));
    c+=ivory*.31*hairline(p.z+.042,.0015,dz);
 }
 if(material==1&&length(p.xy)>.485&&n.z>.9){
    float rad=length(p.xy),a=atan(p.y,p.x);
    if(rad<.513&&p.z<0.){
      float dr=max(.00001,length(normalize(p.xy)*dp));
      c=steel(a)*(.55+.13*cos(rad*880.)*detail(880.*dr));
      c+=ivory*(.51*hairline(rad-.508,.0016,dr)+.35*hairline(rad-.49,.0016,dr));
      c+=.24*ivory*hairline(rad-.498,.003,dr)*(.5+.5*cos(180.*a)*detail(180.*dr/.49));
    }
 }
 if(material==7){
    float rad=length(p.xy);
    vec3 disc=vinyl(p.xy,0.,dp).rgb;
    c=mix(vec3(.051+.013*cos(550.*rad)*detail(550.*tint.w)),disc,solo.w);
    c*=1.-.58*band(rad,.014,.005);
 }
 if(material==8){
    float along=abs(n.z)>.75?p.x:p.z;
    c*=.83+.122*cos(along*880.)*detail(880.*tint.w);
 }
 if(material==9)c=ivory*.92;
 if(p.z<=.001&&p.x>.07&&p.y<.26){
    vec2 arm=rot(solo.y)*(p.xy-vec2(.536,-.361)-vec2(.017,.029)*(1.+solo.z));
    float dist=length(vec2(arm.x-clamp(arm.x,-.139,.44),arm.y));
    c*=1.-(.69-.24*solo.z)*band(dist,0.,.026+.015*solo.z);
    c*=1.-.56*band(length(arm-vec2(.42,.011)),0.,.042);
 }
 // 窗光和台灯分别从唱机左右两侧落下。
 float lamp=band(p.x-.26*p.y,.56,.45);
 float window=band(p.x+.23*p.y,-.34,.46);
 vec3 warm=vec3(1.,.53,.22),cool=vec3(.42,.62,1.);
 if(lighting.x<.5)c=c*vec3(.91,.89,.88)+(.32*c+.023)*(lamp*warm+.77*window*cool)*sat(n.z);
 else if(lighting.x<1.5)c+=window*(.15*c+.024)*silver*sat(n.z);
 else c+=window*(.34*c+.04)*warm*sat(n.z);
 finalColor=vec4(c,state.z);
}
