#version 330
in vec3 vertexPosition,vertexNormal;
in vec2 vertexTexCoord;
uniform vec4 pose,solo,region,shadowView;
uniform vec4 controls;
out vec4 point;
out vec3 normal;
flat out vec3 eye;
flat out int material;
mat2 turn(float a){float c=cos(a),s=sin(a);return mat2(c,s,-s,c);}
vec3 swivel(vec3 v){v.xz=turn(.093*solo.z)*v.xz;v.xy=turn(solo.y)*v.xy;return v;}
void main(){
 vec3 p=vertexPosition*vec3(1.,-1.,1.);
 normal=vertexNormal*vec3(1.,-1.,1.);
 material=int(vertexTexCoord.x+.5);
 int part=int(vertexTexCoord.y+.5);
 if(part==1){p=swivel(p)+vec3(.536,-.361,.061);normal=swivel(normal);}
 if(part==2)p.y+=mix(-.199,.241,pose.w)-.055;
 if(part==3){
    bool left=p.x<.59;vec2 center=vec2(left?.512:.656,.445);
    p.xy=center+turn(left?controls.y*2.26+.71:controls.x*4.52-2.98)*(p.xy-center);
 }
 point=vec4(p,1.);
 // 沿入射光将世界坐标投影到光源平面，阴影和实体共享唱臂变换。
 vec3 projected=vec3((p.xy-p.z*shadowView.xy)*vec2(.444,.515)+.5,.50-p.z);
 if(shadowView.z>.5){gl_Position=vec4(projected*2.-1.,1.);eye=vec3(0.);return;}
 eye=vec3(0.,0.,4.5);eye.xz=turn(pose.x)*eye.xz;eye.yz=turn(-pose.y)*eye.yz;
 p.yz=turn(pose.y)*p.yz;p.xz=turn(-pose.x)*p.xz;p.xy=turn(pose.z)*p.xy;
 float w=4.5-p.z;
 gl_Position=vec4(region.xy*w+p.xy*4.5*region.zw,-p.z,w);
}
