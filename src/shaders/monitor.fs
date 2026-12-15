#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform vec4 box,beam;
float band(float x,float w){return exp(-x*x/(w*w));}
vec3 driver(vec2 p,vec3 c,bool tweeter){
 float r=length(p),a=atan(p.y,p.x),key=.52+.48*cos(a+2.15);
 float pulse=tweeter?0.:beam.w;
 r*=1.-.049*pulse*(1.-smoothstep(.4,.85,r));
 float cone=.098+.075*pulse+.078*key+.035*cos(r*39.)*band(r-.47,.21);
 vec3 rim=mix(vec3(.24,.13,.053),vec3(1.,.79,.44),key);
 vec3 body=vec3(.047)+vec3(.82,.87,1.)*cone*(1.-smoothstep(.65,.91,r));
 body+=vec3(.24)*key*band(r-.78,.052)-.07*band(r-.68,.036);
 body+=rim*(.79*band(r-.974,.016)+.23*band(r-.867,.012));
 body+=.4*band(r-.925,.03)*pow(max(0.,cos(6.*a)),32.);
 vec3 cap=tweeter?rim*.66:vec3(.078,.086,.098);
 cap+=vec3(.38)*band(length(p+vec2(.11,.14)),.116);
 body=mix(body,cap,1.-smoothstep(.29,.326,r));
 return mix(body,c,smoothstep(.983,1.,r));
}
void main(){
 vec2 p=(fragTexCoord-.5)*vec2(.86,1.);
 float yaw=.21*box.x;float pitch=.217-.048*box.y;
 if(abs(yaw)<.00001)yaw=.00001;
 vec3 ray=normalize(vec3(yaw,pitch,-1.));vec3 origin=vec3(p,0.)-ray*2.;
 vec3 size=vec3(.235,.425,.205);
 vec3 u=(-size-origin)/ray,v=(size-origin)/ray;
 vec3 n=min(u,v),f=max(u,v);float nearT=max(n.x,max(n.y,n.z));
 if(nearT>min(f.x,min(f.y,f.z)))discard;
 vec3 q=origin+nearT*ray;
 float grain=sin((q.x+q.z)*220.+sin(q.y*9.+sin(q.y*3.+q.z*9.))*2.);
 vec3 c=vec3(.41,.19,.087)*(.86+.14*grain+.04*cos(q.z*83.));
 if(nearT==n.x)c*=.63;
 if(nearT==n.y)c+=vec3(.19,.15,.11);
 if(nearT==n.z){
   float edge=min(.235-abs(q.x),.425-abs(q.y));
   c=mix(c,vec3(.088,.082,.081)+.038*cos(4.*q.y),smoothstep(.008,.018,edge));
   c+=.28*band(edge-.009,.0027);
   c=driver((q.xy-vec2(0.,.083))/.202,c,false);
   c=driver((q.xy-vec2(0.,-.222))/.109,c,true);
   if(abs(q.x)<.066&&abs(q.y-.342)<.014)c=vec3(.72,.48,.25)*(.85+.15*cos(q.x*316.));
 }
 vec3 light=beam.x<.5?vec3(.68,.81,1.):(beam.x<1.5?vec3(1.,.99,.94):vec3(1.,.65,.39));
 c*=light*1.2;
 if(beam.y>.5){c+=light*.21*band(q.x+.2*q.y+.16,.074);c+=vec3(.22,.137,.06)*band(q.x-.232,.008);}
 finalColor=vec4(c+.045*beam.z,box.w);
}
