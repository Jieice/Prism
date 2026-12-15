# Blender background build. One record diameter is 0.972 scene units.
import bpy as b, math, gzip,struct
from pathlib import Path
from mathutils import Vector
from math import pi,sin,cos
root=Path(__file__).resolve().parents[2];work=root/'.work/room';work.mkdir(exist_ok=True,parents=True)
b.ops.wm.read_factory_settings(use_empty=True)
mats=[]
for name,color in [('Walnut',(.35,.122,.046)),('Aluminium',(.63,.65,.68)),('Anodized',(.054,.054,.063)),('Brass',(.78,.46,.12)),('Rubber',(.013,.014,.018)),('Pilot',(1,.32,.036)),('Platter',(.4,.42,.44)),('Vinyl',(.021,.022,.027)),('Knurled',(.53,.53,.54)),('Ivory',(.94,.83,.6))]:
    m=b.data.materials.new(name);m.diffuse_color=(*color,1);m.metallic=.85 if len(mats) in (1,2,3,6,8) else 0;m.roughness=.3;mats.append(m)
arm=False
b.ops.object.empty_add(type='PLAIN_AXES',location=(.536,.361,.061));pivot=b.context.object;pivot.name='Tonearm pivot';pivot.empty_display_size=.06;pivot.rotation_euler.z=-1.89
def finish(name,m,bev=0):
    o=b.context.object;o.name=name;o.data.materials.append(mats[m]);o['finish']=m
    if arm:o.parent=pivot
    if bev:
        mod=o.modifiers.new('Machined edge','BEVEL');mod.width=bev;mod.segments=3 if bev>.004 else 1;mod.harden_normals=True
    return o
def box(name,m,x,y,z,w,d,h,bev=0,angle=0):
    b.ops.mesh.primitive_cube_add(size=1,location=(x,-y,z));o=b.context.object;o.dimensions=(w,d,h);b.ops.object.transform_apply(location=False,rotation=False,scale=True);o.rotation_euler.z=-angle
    return finish(name,m,bev)
def drum(name,m,x,y,z,r,h,bev=0,n=28,axis=0):
    b.ops.mesh.primitive_cylinder_add(vertices=n,radius=r,depth=h,location=(x,-y,z),rotation=(0,pi/2 if axis==1 else 0,0))
    o=finish(name,m,bev)
    for f in o.data.polygons:f.use_smooth=len(f.vertices)==4
    return o
def pin(name,m,p,q,r):
    a=Vector((p[0],-p[1],p[2]));v=Vector((q[0],-q[1],q[2]))-a;u=a+v*.5
    o=drum(name,m,u.x,-u.y,u.z,r,v.length,0,14);o.rotation_euler=v.to_track_quat('Z','Y').to_euler()
for x in (-.49,.654):
    for y in (-.47,.47):
        drum('Isolator',4,x,y,-.224,.071,.058,.006);drum('Foot ring',1,x,y,-.219,.072,.009,.001)
for m,z,w,d,h,r in [(2,-.194,1.377,1.1,.034,.013),(3,-.174,1.38,1.11,.005,.002),(0,-.122,1.407,1.134,.103,.018),(2,-.074,1.395,1.121,.015,.006),(1,-.064,1.381,1.107,.006,.002),(0,-.058,1.376,1.103,.009,.004)]:box('Plinth',m,.088,0,z,w,d,h,r)
for m,z,r,h,bev in [(4,-.048,.524,.014,.003),(6,-.025,.512,.042,.003),(1,-.005,.511,.008,.002),(4,-.003,.49,.005,.001),(7,-.001,.486,.002,0),(1,.011,.012,.031,.002)]:drum('Platter',m,0,0,z,r,h,bev,160 if r>.4 else 32)
for x in (-.505,.512,.656):
    for m,z,r,h in [(4,-.052,.061,.006),(3,-.048,.054,.004),(8,-.026,.048,.042),(1,-.004,.046,.005),(2,0,.038,.005)]:drum('Speed and power',m,x,.445,z,r,h,.0016,36)
    if x<0:drum('Pilot',5,x,.445,.003,.011,.002)
    else:
        a=-.71 if x<.6 else .72;box('Index',9,x+.025*sin(a),.445-.025*cos(a),.003,.004,.022,.001,0,a)
        for j in range(-5,6):
            t=j*.27;box('Calibration',9,x+.071*sin(t),.445-.071*cos(t),-.053,.002,.011 if j%5==0 else .006,.001,0,t)
box('Pitch',2,.71,.021,-.052,.058,.533,.006,.003);box('Slot',4,.704,.021,-.048,.01,.49,.003)
for i in range(-10,11):box('Pitch scale',9,.728,.021+i*.023,-.048,.016 if i%5==0 else .008,.002,.002)
box('Fader',1,.704,.055,-.035,.062,.041,.025,.004);box('Mark',4,.704,.055,-.022,.057,.004,.002)
box('Badge',3,.568,.567,-.12,.209,.006,.047,.002);box('Enamel',2,.568,.571,-.12,.202,.003,.041,.001)
for j,h in enumerate([.012,.019,.028,.017,.024,.012]):box('Equalizer',9,.548+j*.008,.573,-.12,.004,.002,h)
for m,z,r,h in [(4,-.047,.092,.015),(1,-.035,.084,.011),(2,-.024,.074,.011),(3,-.017,.066,.006),(8,.001,.061,.031),(2,.028,.05,.028)]:drum('Bearing',m,.536,-.361,z,r,h,.002,36)
drum('Arm rest',2,.592,-.08,-.008,.021,.094,.003);drum('Cue lift',1,.592,-.08,.039,.023,.009,.002)
arm=True
for m,x,r,h in [(1,.102,.012,.53),(2,-.144,.034,.024),(8,-.102,.041,.063),(3,-.07,.042,.005),(2,-.058,.036,.019),(1,.083,.016,.018),(2,.313,.013,.009),(1,.35,.018,.031),(3,.368,.018,.006)]:drum('Arm and counterweight',m,x,0,0,r,h,.0016,28,1)
for m,z,r,h in [(1,0,.045,.056),(2,.029,.041,.009),(3,.035,.032,.005),(1,.04,.023,.008)]:drum('Gimbal',m,0,0,z,r,h,.002)
box('Adjustment',4,0,0,.044,.027,.004,.002)
box('Headshell',2,.409,.007,0,.097,.053,.025,.005,.21);box('Cartridge',5,.431,.012,-.023,.04,.036,.024,.003,.21)
for i in (-1,1):
    drum('Screw',1,.421,.01+i*.014,.014,.006,.004,.001,20);box('Slot',4,.421,.01+i*.014,.016,.008,.002,.001)
    box('Vent',4,.394,.005+i*.01,.013,.022,.007,.002,0,.21)
pin('Cantilever',1,(.415,.01,-.035),(.439,.014,-.054),.0025);pin('Stylus',9,(.439,.014,-.054),(.439,.014,-.061),.0018)
pin('Finger lift',1,(.399,-.014,.003),(.422,-.084,.017),.0045)
b.ops.wm.save_as_mainfile(filepath=str(work/'PrismDeck.blend'))
# Export indexed corner normals. Moving parts stay in pivot space.
graph=b.context.evaluated_depsgraph_get();verts={};idx=[]
for o in b.context.scene.objects:
    if o.type!='MESH':continue
    obj=o.evaluated_get(graph);mesh=obj.to_mesh();mesh.calc_loop_triangles();mat=o.matrix_local;nm=mat.to_3x3();normals=mesh.corner_normals
    part=1 if o.parent==pivot else 2 if o.name in ('Fader','Mark') else 3 if o.name.startswith('Index') else 0
    for tri in mesh.loop_triangles:
        for loop in tri.loops:
            p=mat@mesh.vertices[mesh.loops[loop].vertex_index].co;n=nm@normals[loop].vector
            data=struct.pack('<6hBB',*[round(t*30000) for t in (*p,*n)],o['finish'],part);idx.append(verts.setdefault(data,len(verts)))
    obj.to_mesh_clear()
assert len(verts)<65536,len(verts)
raw=struct.pack('<II',len(verts),len(idx))+b''.join(verts)+struct.pack(f'<{len(idx)}H',*idx)
(root/'src/assets/deck.gz').write_bytes(gzip.compress(raw,mtime=0));print('Mesh:',len(verts),'vertices',len(idx)//3,'triangles')
