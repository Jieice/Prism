# Run blender -b -t 5 -P tools/room/cabinet.py, then pack.py
import bpy as b, math
from pathlib import Path
from mathutils import Vector
from math import sin,cos,pi
root=Path(__file__).resolve().parents[2]
work=root/'.work/v242'
work.mkdir(parents=True,exist_ok=True)
b.ops.wm.read_factory_settings(use_empty=True)
s=b.context.scene
s.render.engine='CYCLES'; s.cycles.samples=22;s.cycles.max_bounces=3;s.cycles.use_denoising=True
s.render.resolution_x=1920;s.render.resolution_y=1080;s.render.resolution_percentage=100
s.render.image_settings.file_format='PNG';s.render.image_settings.color_mode='RGBA';s.render.film_transparent=True
s.world=b.data.worlds.new('Air'); s.world.use_nodes=True
s.view_settings.view_transform='AgX';s.view_settings.look='AgX - Medium High Contrast'
def shader(m):return m.node_tree.nodes.get('Principled BSDF')
def mat(name,rgb,metal=0,rough=.48):
    m=b.data.materials.new(name);m.use_nodes=True;p=shader(m)
    p.inputs['Base Color'].default_value=(*rgb,1);p.inputs['Metallic'].default_value=metal;p.inputs['Roughness'].default_value=rough
    return m
wood=mat('Walnut',(.21,.08,.034),0,.36); tree=wood.node_tree
coord=tree.nodes.new('ShaderNodeTexCoord');vec=tree.nodes.new('ShaderNodeVectorMath');vec.operation='MULTIPLY';vec.inputs[1].default_value=(3,115,66)
tree.links.new(coord.outputs['Generated'],vec.inputs[0]);noise=tree.nodes.new('ShaderNodeTexNoise');noise.inputs['Detail'].default_value=6;noise.inputs['Distortion'].default_value=.55
tree.links.new(vec.outputs[0],noise.inputs[0]);ramp=tree.nodes.new('ShaderNodeValToRGB');ramp.color_ramp.elements[0].position=.26;ramp.color_ramp.elements[0].color=(.038,.011,.006,1);ramp.color_ramp.elements[1].position=.74;ramp.color_ramp.elements[1].color=(.32,.119,.041,1)
tree.links.new(noise.outputs[0],ramp.inputs[0]);tree.links.new(ramp.outputs[0],shader(wood).inputs[0]);
black=mat('Graphite',(.018,.019,.022));rubber=mat('Cone',(.045,.04,.042),.22);gold=mat('Brass',(.61,.32,.09),.81,.23);wall=mat('Plaster',(.18,.128,.098));paper=mat('Linen',(.93,.68,.37));white=mat('Clay',(.52,.42,.29));leaf=mat('Olive',(.047,.116,.035))
def obj(m,bev=0):
    o=b.context.object;o.data.materials.append(m)
    if bev:
        mod=o.modifiers.new('Round','BEVEL');mod.width=bev/300;mod.segments=3
    return o
def box(x,y,z,w,d,h,m,bev=0):
    b.ops.mesh.primitive_cube_add(size=1,location=(x/300,y/300,z/300));o=b.context.object;o.dimensions=(w/300,d/300,h/300);b.ops.object.transform_apply(location=False,rotation=False,scale=True);return obj(m,bev)
def cyl(x,y,z,r,h,m,bev=0,side=False):
    b.ops.mesh.primitive_cylinder_add(vertices=80,radius=r/300,depth=h/300,location=(x/300,y/300,z/300),rotation=(pi/2 if side else 0,0,0));return obj(m,bev)
def beam(start,end,r,m):
    a=Vector(start);v=Vector(end)-a;o=cyl(*(a+v*.5),r,v.length,m);o.rotation_euler=v.to_track_quat('Z','Y').to_euler()
def light(name,loc,target,size):
    b.ops.object.light_add(type='AREA',location=Vector(loc)/300);o=b.context.object;o.name=name;o.rotation_euler=(Vector(target)-Vector(loc)).to_track_quat('-Z','Y').to_euler();o.data.size=size/300;return o.data
# Match the shelf lip to the contact plane at 69% of the player height.
a=.245
b.ops.object.camera_add(location=(0,-1750*cos(a)/300,(217+1750*sin(a))/300),rotation=(pi/2-a,0,0))
s.camera=b.context.object
s.camera.data.lens=1750*36/1920
s.camera.data.clip_start=.02
felt=mat('Midnight suede',(.033,.025,.022),0,.76)
oak=mat('Ribbed walnut',(.141,.057,.025),0,.4)
trim=mat('Satin champagne',(.47,.28,.13),.73,.39)
emit=mat('Diffuser',(1,.59,.28))
shader(emit).inputs['Emission Color'].default_value=(1,.59,.24,1)
shader(emit).inputs['Emission Strength'].default_value=3.8
# Recessed back, lining, fluted wings and underside of the canopy.
box(0,592,398,2900,46,1200,black)
box(0,553,372,1560,42,800,felt,20)
for side in [-1,1]:
    for j in range(15):
        box(side*(798+j*39),543,392,31,51,820,oak,6)
    box(side*771,505,375,6,10,750,trim,2)
    box(side*1160,286,370,76,551,825,wood,8)
    box(side*1102,277,348,17,533,770,oak,4)
    box(side*1091,272,359,4,505,734,black,3)
    for j in range(8):
        box(side*1085,64+57*j,362,22,29,732,oak,4)
box(0,158,720,2620,845,75,wood,5)
box(0,479,677,2270,36,12,trim,3)
box(0,480,670,2260,26,5,emit,2)
# Lower cabinet with a recessed runner, curved edge and inset number plate.
box(0,307,-191,2840,490,266,black,4)
box(0,310,-39,2490,620,78,wood,10)
box(0,291,1,2180,462,4,felt,2)
for y in (59,524):box(0,y,1,2160,3,3,trim,1)
box(0,0,-15,2530,3,2.6,trim,1)
box(0,-3,-47,234,6,50,black,5)
box(0,-7,-47,229,4,46,trim,4)
box(0,-10,-47,222,3,39,felt,3)
for side in [-1,1]:
    cyl(side*99,-13,-47,4,4,trim,1,True)
    box(side*99,-15,-47,5,.9,1,black).rotation_euler.y=side*.4
    for j in range(3):
        box(side*(195+j*22),-2,-45,3,4,23-5*j,trim,1)
# A single Cycles beauty pass keeps the front lip and cabinet in the same light.
base=list(s.objects)
for side in (-1,1):
    box(side*735,46,37,452,36,74,wood,9)
    box(side*735,26,56,443,5,3,trim,1)
    box(side*735,26,12,443,5,2,black,1)
    for x in (531,939):
        cyl(side*x,25,35,7,4,trim,1,True)
        box(side*x,22,35,8,2,1.4,black).rotation_euler.y=.55*side
        box(side*x,48,79,22,26,34,black,4)
        box(side*x,48,92,24,28,5,trim,2)
    beam((side*516,48,100),(side*954,48,100),5,trim)
rails=[o for o in s.objects if o not in base]
for side in (-1,1):
    key=light('Recessed light',(side*638,180,630),(side*658,511,182),186)
    key.color=(1,.65,.38) if side>0 else (.82,.74,.65)
    key.energy=49 if side>0 else 47
    edge=light('Strip',(side*489,464,651),(side*489,556,185),920)
    edge.shape='RECTANGLE';edge.size_y=.1;edge.energy=32;edge.color=(1,.54,.22)
light('Softbox',(-380,-789,680),(329,54,61),720).energy=138
bounce=light('Card',(730,-412,180),(526,86,120),451);bounce.energy=21;bounce.color=(1,.66,.39)
s.world.node_tree.nodes.get('Background').inputs[1].default_value=.14
b.ops.wm.save_as_mainfile(filepath=str(work/'Cabinet.blend'))
s.render.filepath=str(work/'complete.png')
b.ops.render.render(write_still=True)
for o in rails:o.visible_camera=False
s.render.filepath=str(work/'cabinet.png')
b.ops.render.render(write_still=True)
for o in base:
    if o.type=='MESH':o.visible_camera=False
for o in rails:o.visible_camera=True
s.render.use_border=True;s.render.border_min_y=.29;s.render.border_max_y=.53
s.render.filepath=str(work/'rails.png')
b.ops.render.render(write_still=True)
