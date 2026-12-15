#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 lighting;
void main(){
    vec4 lip=texture(texture0,fragTexCoord);
    if(lip.a<.002)discard;
    vec3 c=lip.rgb/lip.a;
    float x=fragTexCoord.x;
    float mid=exp(-pow(abs(x-.5)*2.2,2.));
    vec3 key=lighting.x<.5?vec3(.86,.89,1.):(lighting.x<1.5?vec3(.98,1.,1.):vec3(1.,.81,.63));
    c=pow(c,vec3(1.16))*(.74+.37*mid)*mix(key,vec3(1.,.88,.73),x);
    finalColor=vec4(c,lip.a*lighting.w);
}
