# Run blender -b -t 5 -P tools/room/interior.py, then sky.py
import bpy as b, math, random, sys
from pathlib import Path
from mathutils import Vector
from math import sin,cos,pi
root=Path(__file__).resolve().parents[2]
work=root/'.work/v242'
work.mkdir(parents=True,exist_ok=True)
b.ops.wm.read_factory_settings(use_empty=True)
s=b.context.scene
s.render.engine='CYCLES'; s.cycles.samples=20;s.cycles.max_bounces=3;s.cycles.use_denoising=True
s.render.resolution_x=1920;s.render.resolution_y=1080;s.render.resolution_percentage=100
s.render.image_settings.file_format='PNG';s.render.image_settings.color_mode='RGBA';s.render.film_transparent=True
s.world=b.data.worlds.new('Air'); s.world.use_nodes=True
s.view_settings.view_transform='AgX';s.view_settings.look='AgX - Medium High Contrast'
def shader(m):return m.node_tree.nodes.get('Principled BSDF')
def mat(name,rgb,metal=0,rough=.48):
    m=b.data.materials.new(name);m.use_nodes=True;p=shader(m)
    p.inputs['Base Color'].default_value=(*rgb,1);p.inputs['Metallic'].default_value=metal;p.inputs['Roughness'].default_value=rough
    return m
wood=mat('Walnut',(.21,.08,.034),0,.39); tree=wood.node_tree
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
# A 23 degree view keeps the desktop and the window sill in the same plane as the deck.
a=.405; target=Vector((960,-132,0))/300
b.ops.object.camera_add(location=target+Vector((0,-cos(a),sin(a)))*10,rotation=(pi/2-a,0,0));s.camera=b.context.object;s.camera.data.type='ORTHO';s.camera.data.ortho_scale=6.4
box(960,-900,-35,2240,1910,70,wood,6)
# Tall panes with recessed bronze rails and dark seals.
for x in [365,1486,1874]:
    box(x,38,325,20,71,1100,black,2)
    box(x-8,1,325,2.4,4,1100,gold,.7)
    box(x+6,1,325,1.3,3,1100,rubber,.4)
box(960,16,5,2100,41,19,black,2)
# Integrated amplifier and illuminated meters on the right.
box(1533,-173,81,473,270,143,black,9)
box(1164,-310,81,468,8,134,rubber,4)
for x in (1364,1494):
    box(x,-315,109,112,5,51,gold,3);box(x,-319,109,106,5,46,paper,2)
    for i in range(-6,7):
        t=i*.12;box(x+53*sin(t),-323,75+48*cos(t),1.7,2,5,black).rotation_euler.y=t
    beam((x,-324,90),(x-14,-324,119),1.2,black)
    for dx in (-31,5,41):cyl(x+dx,-325,49,11,17,gold,1,True)
for x in (1621,1723):cyl(x,-328,80,38,33,gold,3,True)
# Two-way bookshelf monitor.
for x in (1215,1870):
    box(x,-133,191,205,222,382,wood,7);box(x,-248,191,194,14,368,black,4)
    for z,r in ((129,82),(289,45)):
        for n,(k,m) in enumerate(((1,gold),(.974,black),(.88,rubber),(.76,black),(.71,rubber),(.37,black),(.32,gold if z>200 else rubber))):cyl(x,-257-n*3,z,r*k,5,m,2,True)
        for k in range(6):cyl(x+r*.93*cos(k*pi/3),-264,z+r*.93*sin(k*pi/3),2,2,gold,0,True)
    box(x,-257,356,31,4,6,gold,1)
# Opal mushroom light with a brushed brass stem.
x,y=467,-110
for r,z,h,m in [(67,10,20,black),(64,20,5,gold),(16,32,23,gold),(5,141,220,gold),(14,238,21,black)]:cyl(x,y,z,r,h,m,2)
for z,r,h,m in [(242,99,11,gold),(239,95,11,paper),(281,32,35,gold)]:cyl(x,y,z,r,h,m,4)
b.ops.mesh.primitive_uv_sphere_add(segments=96,ring_count=48,radius=1,location=(x/300,y/300,252/300));o=obj(paper);o.scale=(.288,.288,.172)
for f in o.data.polygons:f.use_smooth=True
cyl(x,y,307,10,7,gold,2);shader(paper).inputs['Emission Color'].default_value=(1,.49,.155,1)
# Potted branches by the window.
cyl(-40,-184,77,79,154,white,13);cyl(-40,-184,154,72,6,black);random.seed(4)
for i in range(16):
    p=Vector((-40,-184,150));q=Vector((random.uniform(-118,70),random.uniform(-251,-100),random.uniform(155,345)));beam(p,q,1.7,leaf)
    for j in range(3):
        a1=random.uniform(0,pi*2);v=Vector((cos(a1),sin(a1),random.uniform(.25,1.5))).normalized();pt=p.lerp(q,1-j*.22)+v*39
        b.ops.mesh.primitive_uv_sphere_add(segments=16,ring_count=8,radius=1,location=pt/300);o=obj(leaf);o.scale=(.062,.008,.162);o.rotation_euler=v.to_track_quat('Z','Y').to_euler()
def light(name,loc,target,size):
    b.ops.object.light_add(type='AREA',location=Vector(loc)/300);o=b.context.object;o.name=name;o.rotation_euler=(Vector(target)-Vector(loc)).to_track_quat('-Z','Y').to_euler();o.data.size=size/300;return o.data
side=light('Side reflection',(1690,-821,549),(1510,-171,151),685)
side.energy=73;side.color=(1,.78,.53)
win=light('Window',(344,-54,495),(999,-810,0),464);fill=light('Bounce',(800,-1230,820),(650,0,0),1100)
lamp=light('Reading lamp',(467,-110,192),(476,-277,0),180);lamp.color=(1,.47,.16)
for mode in range(3):
    win.energy=[47,257,185][mode];win.color=[(.28,.51,1),(.88,.94,1),(1,.37,.12)][mode]
    lamp.energy=[46,4,31][mode];shader(paper).inputs['Emission Strength'].default_value=[2.5,.29,1.85][mode]
    fill.energy=[52,114,71][mode];fill.color=[(1,.68,.41),(.96,.94,1),(1,.64,.39)][mode]
    s.world.node_tree.nodes.get('Background').inputs[1].default_value=.22
    s.render.filepath=str(work/f'interior{mode}.png')
    if mode==0:b.ops.wm.save_as_mainfile(filepath=str(work/'Panorama.blend'))
    b.ops.render.render(write_still=True)
