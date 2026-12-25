import bpy, math, random, sys
from mathutils import Vector
def reset(w,h,spp,transparent=False,look='AgX - Medium High Contrast'):
    bpy.ops.wm.read_factory_settings(use_empty=True)
    s=bpy.context.scene; s.render.engine='CYCLES'; c=s.cycles
    c.device='CPU'; c.samples=spp; c.use_adaptive_sampling=True; c.adaptive_threshold=.03; c.use_denoising=True
    try: c.denoiser='OPENIMAGEDENOISE'
    except Exception as e: print('no denoiser',e)
    c.max_bounces=6; c.diffuse_bounces=4; c.glossy_bounces=3; c.transmission_bounces=4; c.caustics_reflective=False; c.caustics_refractive=False
    s.render.resolution_x=w; s.render.resolution_y=h; s.render.film_transparent=transparent
    s.view_settings.view_transform='AgX'
    try: s.view_settings.look=look
    except Exception as e: print(e)
    s.render.image_settings.file_format='PNG'
    w_=bpy.data.worlds.new('w'); s.world=w_; w_.use_nodes=True
    return s
def world(col,k):
    n=bpy.context.scene.world.node_tree.nodes['Background']; n.inputs[0].default_value=(*col,1); n.inputs[1].default_value=k
def hexc(h):
    h=h.lstrip('#'); v=[int(h[i:i+2],16)/255 for i in (0,2,4)]
    return tuple(x/12.92 if x<=.04045 else ((x+.055)/1.055)**2.4 for x in v)
def mat(col,rough=.6,em=0,metal=0,coat=0,trans=0,sub=0,ecol=None):
    m=bpy.data.materials.new('m'); m.use_nodes=True; b=m.node_tree.nodes['Principled BSDF']
    c=hexc(col) if isinstance(col,str) else col
    b.inputs['Base Color'].default_value=(*c,1); b.inputs['Roughness'].default_value=rough; b.inputs['Metallic'].default_value=metal
    b.inputs['Coat Weight'].default_value=coat; b.inputs['Transmission Weight'].default_value=trans
    if sub: b.inputs['Subsurface Weight'].default_value=sub
    if em: b.inputs['Emission Color'].default_value=(*(hexc(ecol) if ecol else c),1); b.inputs['Emission Strength'].default_value=em
    return m
def pic(path,em=1.0):
    m=bpy.data.materials.new('p'); m.use_nodes=True; t=m.node_tree; b=t.nodes['Principled BSDF']; i=t.nodes.new('ShaderNodeTexImage'); i.image=bpy.data.images.load(path)
    b.inputs['Base Color'].default_value=(0,0,0,1); b.inputs['Roughness'].default_value=.3
    t.links.new(i.outputs[0],b.inputs['Emission Color']); b.inputs['Emission Strength'].default_value=em
    return m
def _done(o,m,bev,seg=3,smooth=True):
    if m: o.data.materials.append(m)
    if bev:
        d=o.modifiers.new('b','BEVEL'); d.width=bev; d.segments=seg; d.limit_method='ANGLE'; d.angle_limit=math.radians(40)
    if smooth:
        for p in o.data.polygons: p.use_smooth=True
        n=o.modifiers.new('n','WEIGHTED_NORMAL'); n.keep_sharp=True
    return o
def box(x,y,z,sx,sy,sz,m,bev=.03,rot=(0,0,0),seg=3):
    """x,y,z: the lowest corner"""
    bpy.ops.mesh.primitive_cube_add(size=1,location=(x+sx/2,y+sy/2,z+sz/2)); o=bpy.context.object; o.scale=(sx,sy,sz)
    bpy.ops.object.transform_apply(location=False,rotation=False,scale=True); o.rotation_euler=rot
    return _done(o,m,min(bev,sx/2.01,sy/2.01,sz/2.01),seg)
def cyl(x,y,z,r,h,m,bev=.02,r2=None,rot=(0,0,0),v=64):
    if r2 is None: bpy.ops.mesh.primitive_cylinder_add(radius=r,depth=h,vertices=v,location=(x,y,z+h/2))
    else: bpy.ops.mesh.primitive_cone_add(radius1=r,radius2=r2,depth=h,vertices=v,location=(x,y,z+h/2))
    o=bpy.context.object; o.rotation_euler=rot
    return _done(o,m,bev)
def ball(x,y,z,r,m,sc=(1,1,1),seg=48):
    bpy.ops.mesh.primitive_uv_sphere_add(radius=r,location=(x,y,z),segments=seg,ring_count=seg//2); o=bpy.context.object; o.scale=sc
    return _done(o,m,0)
def quad(p0,u,v,m):
    """a picture plane: p0 is its lower left corner, u to the right, v up"""
    p0,u,v=Vector(p0),Vector(u),Vector(v); me=bpy.data.meshes.new('q'); me.from_pydata([p0,p0+u,p0+u+v,p0+v],[],[(0,1,2,3)])
    uv=me.uv_layers.new(); 
    for i,c in enumerate([(0,0),(1,0),(1,1),(0,1)]): uv.data[i].uv=c
    o=bpy.data.objects.new('q',me); bpy.context.collection.objects.link(o); me.materials.append(m); return o
def area(loc,to,size,power,col='#ffffff',shape='DISK'):
    l=bpy.data.lights.new('a','AREA'); l.energy=power; l.color=hexc(col); l.size=size; l.shape=shape
    o=bpy.data.objects.new('a',l); o.location=loc; o.rotation_euler=(Vector(to)-Vector(loc)).to_track_quat('-Z','Y').to_euler(); bpy.context.collection.objects.link(o); return o
def point(loc,power,col,r=.1):
    l=bpy.data.lights.new('p','POINT'); l.energy=power; l.color=hexc(col); l.shadow_soft_size=r
    o=bpy.data.objects.new('p',l); o.location=loc; bpy.context.collection.objects.link(o); return o
def cam(loc,to,ortho=None,lens=50,dof=None):
    c=bpy.data.cameras.new('c'); o=bpy.data.objects.new('c',c); o.location=loc; o.rotation_euler=(Vector(to)-Vector(loc)).to_track_quat('-Z','Y').to_euler()
    bpy.context.collection.objects.link(o); bpy.context.scene.camera=o; c.clip_end=500
    if ortho: c.type='ORTHO'; c.ortho_scale=ortho
    else: c.lens=lens
    if dof: c.dof.use_dof=True; c.dof.focus_distance=dof[0]; c.dof.aperture_fstop=dof[1]
    return o
def out(p):
    s=bpy.context.scene; s.render.filepath=p; bpy.ops.render.render(write_still=True)
