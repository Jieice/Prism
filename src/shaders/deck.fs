flat in int material;
in vec4 point;
in vec3 normal;
flat in vec3 eye;
uniform sampler2D roomMap,depthMap;
uniform vec4 shadowView,controls;
float occlusion(vec3 p){
 vec3 projected=vec3((p.xy-p.z*shadowView.xy)*vec2(.444,.515)+.5,.50-p.z);
 vec2 uv=projected.xy;
 float z=projected.z-.002-max(abs(dFdx(projected.z)),abs(dFdy(projected.z)))*1.8;
 float shadow=0.;
 for(int j=-1;j<=1;j++)for(int i=-1;i<=1;i++){
   vec2 depth=texture(depthMap,uv+vec2(i,j)/1024.).rg;
   shadow+=smoothstep(.0,.004,z-depth.r-depth.g/255.);
 }
 return shadow/9.;
}
vec3 relief(vec3 p,vec3 n){
 vec3 dx=dFdx(p),dy=dFdy(p);
 float lateral=abs(n.z)>.72?p.y:p.z;
 float g=154.*lateral+1.4*sin(8.*p.x+sin(lateral*24.))+.26*sin(37.*p.x);
 float h=.00039*sin(g)+.000105*sin(g*3.1)+.00008*sin(g*6.);
 if(material==7){float r=length(p.xy);h=.00005*sin(1470.*r-2.*state.x)*smoothstep(.163,.19,r);}
 else if(material!=0)h=.000038*sin(lateral*1040.+sin(p.x*25.));
 vec3 a=cross(dy,n),b=cross(n,dx);float det=dot(dx,a);
 return normalize(max(abs(det),1e-11)*n-sign(det)*(a*dFdx(h)+b*dFdy(h)));
}
vec3 gloss(vec3 n,vec3 v,vec3 l,float rough,vec3 f0){
 vec3 h=normalize(l+v);float nh=sat(dot(n,h)),nl=sat(dot(n,l)),nv=max(.001,dot(n,v));
 float a2=pow(rough,4.),k=sq(rough+1.)*.125;
 float d=a2/(3.14159*sq(1.+nh*nh*(a2-1.)));
 vec3 f=f0+(1.-f0)*pow(1.-sat(dot(v,h)),5.);
 return d*f*nl/(4.*mix(nv,1.,k)*mix(nl,1.,k));
}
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
 float grain=.91+.13*cos(v)*detail(dv)+.105*cos(4.*v+.33*sin(u*40.))*detail(4.*dv)
            +.044*sin(11.*v)*detail(11.*dv)+.06*sin(.43*v+2.*sin(5.*u));
 vec3 c=vec3(.49,.265,.146)*grain*(1.+.34*deep+.31*fine);
 if(n.z>.7){
    c*=.25+.75*smoothstep(.515,.59,length(p.xy));
    c*=1.-.77*band(length(p.xy-vec2(.543,-.344)),0.,.099);
    for(int i=0;i<3;i++)c*=1.-.87*band(length(p.xy-vec2(i==0?-.498:.519+.144*float(i-1),.467)),0.,.067);
 }
 return c;
}
void main(){
 if(shadowView.z>.5){float z=gl_FragCoord.z*255.;finalColor=vec4(floor(z)/255.,fract(z),0.,1.);return;}
 // 还原齐次坐标，避免透视插值的缩放改变唱标半径和阴影坐标。
 vec3 p=point.xyz/point.w,n=normalize(normal),v=normalize(eye-p);
 if(lighting.z>.5)n=relief(p,n);
 vec3 r=reflect(-v,n);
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
    c*=.86+.16*cos(along*880.)*detail(880.*length(vec2(dFdx(along),dFdy(along))));
 }
 if(material==9)c=ivory*.92;
 if(shadowView.w<.5&&p.z<=.001&&p.x>.07&&p.y<.26){
    vec2 arm=rot(solo.y)*(p.xy-vec2(.536,-.361)-vec2(.017,.029)*(1.+solo.z));
    float dist=length(vec2(arm.x-clamp(arm.x,-.139,.44),arm.y));
    c*=1.-(.69-.24*solo.z)*band(dist,0.,.026+.015*solo.z);
    c*=1.-.56*band(length(arm-vec2(.42,.011)),0.,.042);
 }
 // 窗光和台灯分别从唱机左右两侧落下。
 float lamp=band(p.x-.26*p.y,-.54,.50);
 float window=band(p.x+.23*p.y,.24,.48);
 vec3 warm=vec3(1.,.53,.22),cool=vec3(.42,.62,1.);
 if(lighting.x<.5)c=c*vec3(.91,.89,.88)+(.32*c+.023)*(lamp*warm+.77*window*cool)*sat(n.z);
 else if(lighting.x<1.5)c+=window*(.15*c+.024)*silver*sat(n.z);
 else c+=window*(.34*c+.04)*warm*sat(n.z);
 if(material==1||material==3||material==8){
    float bevel=band(r.z,.49,.093)+.62*band(r.x,-.84,.044);
    c+=.18*bevel*mix(silver,ivory,.48);
 }
 float rimLight=pow(1.-sat(dot(v,n)),2.)*max(0.,dot(n,normalize(vec3(-.81,-.57,.37))));
 c+=mix(light,cool,lighting.x<.5?.72:.0)*rimLight*.38;
 c*=1.-.21*band(p.x-.36*p.y,-.21,.082)*sat(n.z)*(lighting.x<.5?.25:1.);
 if(lighting.z>.5){
  bool metal=material==1||material==3||material==6||material==8;
  float rough=metal?.31:(material==7?.29:.48);
  vec3 f0=metal?mix(silver,ivory,material==3?.95:.19)*.61:vec3(.043);
  vec3 l=normalize(vec3(shadowView.xy,1.));
  float shade=shadowView.w>.5?occlusion(p):0.;
  vec3 bounced=vec3(0.);
  if(lighting.w>.5){
    vec2 uv=clamp(vec2(.5+.45*r.x,.34-.27*r.z+.08*r.y),.004,.996);
    vec2 dx=vec2(.014*rough,0.);
    bounced=.25*(texture(roomMap,uv+dx).rgb+texture(roomMap,uv-dx).rgb+texture(roomMap,uv+dx.yx).rgb+texture(roomMap,uv-dx.yx).rgb);
  }
  if(controls.w>.5)bounced=bounced.bgr;
  float fresnel=pow(1.-sat(dot(n,v)),4.);
  c+=bounced*(metal?.36:(material==7?.095:.042))*(.58+fresnel);
  c+=light*(.27*gloss(n,v,l,rough,f0)+.12*gloss(n,v,normalize(vec3(-.49,.48,1.)),.43,f0));
  c*=.93+.17*sat(dot(n,l));
  c*=1.-.64*shade;
  vec3 key=lighting.x<.5?vec3(.55,.78,1.):light;
  float streak=p.x+.37*p.y;
  float shaft=band(streak,-.23,.176)+.42*band(streak,.345,.09);
  if(material==7 && length(p.xy)>.16){
    float a=atan(p.y,p.x)+.05*sin(8.*length(p.xy));
    float gleam=band(sin(a+.93),0.,.17)+.53*band(sin(a+.69),0.,.028);
    c=c*vec3(.74,.83,1.02)+(.10+.42*gleam)*bounced+.24*gleam*key*(.55+sat(n.z));
    c+=.14*shaft*key*sat(n.z);
  }
  if(metal)c=c*1.08+.24*key*band(r.x,-.33,.13)+.18*warm*band(r.x,.48,.18);
  if(material==0)c=c*vec3(1.11,.93,.88)+.17*shaft*key*sat(n.z);
  c*=1.-.24*band(streak,.04,.052)*sat(n.z);
  c+=.10*light*band(p.x-.24*p.y,.59,.043)*sat(n.z);
 }
 if(material==5 && p.x<0.)c=mix(vec3(.24,.09,.035),vec3(1.,.72,.26),controls.z);
 finalColor=vec4(c*mix(1.,state.z,state.y),state.z);
}
