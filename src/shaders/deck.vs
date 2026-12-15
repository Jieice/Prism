#version 330
in vec3 vertexPosition,vertexNormal;
in vec2 vertexTexCoord;
uniform vec4 pose,solo,region;
out vec3 point,normal,eye;
flat out int material;
mat2 turn(float a){float c=cos(a),s=sin(a);return mat2(c,s,-s,c);}
vec3 swivel(vec3 v){v.xz=turn(.093*solo.z)*v.xz;v.xy=turn(solo.y)*v.xy;return v;}
void main(){
 vec3 p=vertexPosition*vec3(1.,-1.,1.);
 normal=vertexNormal*vec3(1.,-1.,1.);
 material=int(vertexTexCoord.x+.5);
 if(vertexTexCoord.y>.5){p=swivel(p)+vec3(.536,-.361,.061);normal=swivel(normal);}
 point=p;
 eye=vec3(0.,0.,4.5);eye.xz=turn(pose.x)*eye.xz;eye.yz=turn(-pose.y)*eye.yz;
 p.yz=turn(pose.y)*p.yz;p.xz=turn(-pose.x)*p.xz;p.xy=turn(pose.z)*p.xy;
 float w=4.5-p.z;
 gl_Position=vec4(region.xy*w+p.xy*4.5*region.zw,-p.z,w);
}
