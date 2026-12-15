#version 330
in vec2 fragTexCoord;
out vec4 finalColor;
uniform sampler2D texture0;
uniform vec4 light, lighting;
float bell(float x){return exp(-x*x);}
void main(){
    vec2 uv=fragTexCoord;
    float ly=light.w, x=uv.x, y=uv.y;
    // In the lyric view move in towards the left bay, keeping the sleeve on the runner.
    vec2 bay=vec2(.105+x*.764,.165+y*.87);
    vec2 pt=mix(uv,bay,ly);
    float high=1.-smoothstep(.40,.645,pt.y);

    vec3 c=texture(texture0,clamp(vec2(pt.x,pt.y*1.25),.001,.999)).rgb;
    vec3 ink=vec3(.058,.052,.062)+light.rgb*.019;
    float edge=bell((pt.x-.5)*2.2);
    float left=bell((pt.x+.145*pt.y-.287)*7.);
    float right=bell((pt.x-.112*pt.y-.71)*6.);
    vec3 key=lighting.x<.5?vec3(.83,.86,.97):(lighting.x<1.5?vec3(.91,.98,1.):vec3(1.,.56,.24));
    vec3 fill=lighting.x<.5?vec3(1.,.59,.28):(lighting.x<1.5?vec3(.91,.83,.73):vec3(.89,.51,.34));
    c=pow(c,vec3(1.18))*(.71+.37*edge);
    c*=.79+key*left*.51+fill*right*.42;
    c+=(key*.062*left+fill*.061*right)*high+light.rgb*.053*edge*high;
    c*=.32+.68*smoothstep(.03,.156,pt.y);
    c*=1.-.35*bell((pt.y-.56)*17.);
    c=mix(c,ink,smoothstep(.737,.803,pt.y));
    c=mix(c,ink+.036*light.rgb+c*.135,ly*smoothstep(.359,.56,x));
    c*=.37+.63*smoothstep(.065,.19,y);
    if(lighting.w>.5){
        float grain=sin(920.*pt.y+3.*sin(11.*pt.x+pt.y*22.));
        float bayLight=bell((pt.y-.29)*4.2)*smoothstep(.068,.185,pt.y);
        vec3 pools=key*left+fill*right;
        c*=.81+.53*pools*bayLight;
        c+=(.154*pools+.047*light.rgb)*bayLight*(1.-.82*ly*smoothstep(.35,.55,x));
        float runner=bell((pt.y-.674)*23.);
        c+=runner*(key*left+fill*right+.33*light.rgb)*(.19+.034*grain);
        c+=.095*key*bell((pt.x+.23*pt.y-.39)*16.)*(.82+.18*grain)*high;
        c*=1.+.09*grain*smoothstep(.43,.64,pt.y)*(1.-smoothstep(.705,.78,pt.y));
    }
    finalColor=vec4(c,1.);
}
