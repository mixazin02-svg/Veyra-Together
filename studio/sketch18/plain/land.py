import bpy,sys,math,random
from mathutils import noise,Vector
which,out,W,SPP=sys.argv[1],sys.argv[2],int(sys.argv[3]),int(sys.argv[4])
bpy.ops.wm.read_factory_settings(use_empty=True)
sc=bpy.context.scene; sc.render.engine='CYCLES'; c=sc.cycles; c.samples=SPP; c.use_denoising=True; c.max_bounces=5; c.volume_bounces=0; c.use_adaptive_sampling=True
sc.render.resolution_x=W; sc.render.resolution_y=W*9//16; sc.view_settings.view_transform='AgX'; sc.view_settings.look='AgX - Medium High Contrast'
sc.render.image_settings.file_format='PNG'; sc.render.filepath=out
def mat(n):
    m=bpy.data.materials.new(n); m.use_nodes=True; return m,m.node_tree.nodes,m.node_tree.links
def world(col,st,sky=None):
    w=bpy.data.worlds.new('w'); sc.world=w; w.use_nodes=True; n=w.node_tree.nodes; l=w.node_tree.links; bg=n['Background']; bg.inputs[1].default_value=st
    if sky:
        t=n.new('ShaderNodeTexSky')
        for k in('SKY_MULTIPLE_SCATTERING','NISHITA','MULTIPLE_SCATTERING'):
            try: t.sky_type=k; break
            except TypeError: pass
        t.sun_elevation=math.radians(sky[0]); t.sun_rotation=math.radians(sky[1]); t.sun_disc=False
        for k,v in(('dust_density',sky[2]),('aerosol_density',sky[2])):
            if hasattr(t,k): setattr(t,k,v)
        l.new(t.outputs[0],bg.inputs[0])
    else: bg.inputs[0].default_value=(*col,1)
def sun(el,rot,st,col,ang=2):
    L=bpy.data.lights.new('s','SUN'); L.energy=st; L.color=col; L.angle=math.radians(ang); o=bpy.data.objects.new('s',L); sc.collection.objects.link(o); o.rotation_euler=(math.radians(90-el),0,math.radians(rot))
def cam(p,t,lens):
    C=bpy.data.cameras.new('c'); C.lens=lens; C.clip_end=20000; o=bpy.data.objects.new('c',C); sc.collection.objects.link(o); o.location=p; o.rotation_euler=(Vector(t)-Vector(p)).to_track_quat('-Z','Y').to_euler(); sc.camera=o; return C
def haze(size,z,d,col,ani=.4):
    bpy.ops.mesh.primitive_cube_add(size=1,location=(0,size/2-50,z/2-1)); o=bpy.context.object; o.scale=(size,size,z); m,n,l=mat('h'); n.remove(n['Principled BSDF']); v=n.new('ShaderNodeVolumePrincipled'); v.inputs['Density'].default_value=d; v.inputs['Color'].default_value=(*col,1); v.inputs['Anisotropy'].default_value=ani; l.new(v.outputs[0],n['Material Output'].inputs['Volume']); o.data.materials.append(m)
def terrain(nx,ny,x0,x1,y0,y1,h):
    vs=[];fs=[]
    for j in range(ny+1):
        t=j/ny; y=y0+(y1-y0)*t**1.7
        for i in range(nx+1):
            x=x0+(x1-x0)*i/nx; x*= .25+.75*t**1.0
            vs.append((x,y,h(x,y)))
    for j in range(ny):
        for i in range(nx):
            a=j*(nx+1)+i; fs.append((a,a+1,a+nx+2,a+nx+1))
    me=bpy.data.meshes.new('t'); me.from_pydata(vs,[],fs); me.shade_smooth() if hasattr(me,'shade_smooth') else None; o=bpy.data.objects.new('t',me); sc.collection.objects.link(o); return o
def ridged(x,y,s,o=8,off=0):
    return noise.ridged_multi_fractal(Vector((x*s+off,y*s,off)),1.0,2.1,o,1.0,2.0,noise_basis='PERLIN_ORIGINAL')
def rocky(o,rock,top,lo,hi,steep=.62):
    m,n,l=mat('r'); b=n['Principled BSDF']; b.inputs['Roughness'].default_value=.95
    g=n.new('ShaderNodeNewGeometry'); s=n.new('ShaderNodeSeparateXYZ'); l.new(g.outputs['Normal'],s.inputs[0]); p=n.new('ShaderNodeSeparateXYZ'); l.new(g.outputs['Position'],p.inputs[0])
    nz=n.new('ShaderNodeTexNoise'); nz.inputs['Scale'].default_value=.045; nz.inputs['Detail'].default_value=12; l.new(g.outputs['Position'],nz.inputs['Vector'])
    a=n.new('ShaderNodeMath'); a.operation='MULTIPLY_ADD'; a.inputs[1].default_value=.35; l.new(nz.outputs[0],a.inputs[0]); l.new(s.outputs[2],a.inputs[2])
    r=n.new('ShaderNodeMapRange'); r.inputs[1].default_value=steep+.12; r.inputs[2].default_value=steep+.24; l.new(a.outputs[0],r.inputs[0])
    hh=n.new('ShaderNodeMapRange'); hh.inputs[1].default_value=lo; hh.inputs[2].default_value=hi; l.new(p.outputs[2],hh.inputs[0]); mu=n.new('ShaderNodeMath'); mu.operation='MULTIPLY'; l.new(r.outputs[0],mu.inputs[0]); l.new(hh.outputs[0],mu.inputs[1])
    rc=n.new('ShaderNodeValToRGB'); rc.color_ramp.elements[0].color=(*[q*.45 for q in rock],1); rc.color_ramp.elements[1].color=(*[q*1.5 for q in rock],1); l.new(nz.outputs[0],rc.inputs[0])
    mx=n.new('ShaderNodeMixRGB'); l.new(mu.outputs[0],mx.inputs[0]); l.new(rc.outputs[0],mx.inputs[1]); mx.inputs[2].default_value=(*top,1); l.new(mx.outputs[0],b.inputs['Base Color'])
    bp=n.new('ShaderNodeBump'); bp.inputs['Strength'].default_value=.9; bp.inputs['Distance'].default_value=6; l.new(nz.outputs[0],bp.inputs['Height']); l.new(bp.outputs[0],b.inputs['Normal']); o.data.materials.append(m)
def water(col,rough,sc_,st,z=0,size=9000):
    bpy.ops.mesh.primitive_plane_add(size=size,location=(0,size/2-200,z)); o=bpy.context.object; m,n,l=mat('w'); b=n['Principled BSDF']; b.inputs['Base Color'].default_value=(*col,1); b.inputs['Roughness'].default_value=rough; b.inputs['IOR'].default_value=1.33
    t=n.new('ShaderNodeTexNoise'); t.inputs['Scale'].default_value=sc_; t.inputs['Detail'].default_value=6; g=n.new('ShaderNodeNewGeometry'); mp=n.new('ShaderNodeMapping'); mp.inputs['Scale'].default_value=(.35,1,1); l.new(g.outputs['Position'],mp.inputs[0]); l.new(mp.outputs[0],t.inputs['Vector']); bp=n.new('ShaderNodeBump'); bp.inputs['Strength'].default_value=st; bp.inputs['Distance'].default_value=.6; l.new(t.outputs[0],bp.inputs['Height']); l.new(bp.outputs[0],b.inputs['Normal']); o.data.materials.append(m)
if which=='peak':      # a lake under snowy peaks at sunset
    def h(x,y):
        v=ridged(x,y,.0011,9,3.3)*330*min(1,max(0,(y-500)/1500)); v+=ridged(x,y,.004,6,9)*26; side=max(0,abs(x)-90-y*.12); v+=min(260,side*.55)*noise.fractal(Vector((x*.004,y*.004,2)),1,2,5)*.7+min(90,side*.32); return v-34-max(0,900-y)*.09*(1 if abs(x)<260+y*.5 else .5)
    o=terrain(520,420,-2600,2600,20,4600,h); rocky(o,(.09,.075,.07),(.86,.88,.95),150,300)
    water((.01,.025,.035),.04,.35,.35); world(0,.75,(3,-35,2.6)); sun(9,-58,9,(1,.55,.30)); haze(9000,700,.00012,(1,.70,.62),.6); cam((0,-10,14),(30,900,95),30)
elif which=='city':     # a wet avenue at night
    random.seed(7); world((.010,.012,.035),1)
    m,n,l=mat('road'); b=n['Principled BSDF']; b.inputs['Base Color'].default_value=(.012,.012,.016,1); t=n.new('ShaderNodeTexNoise'); t.inputs['Scale'].default_value=.6; t.inputs['Detail'].default_value=8; g=n.new('ShaderNodeNewGeometry'); l.new(g.outputs['Position'],t.inputs['Vector']); r=n.new('ShaderNodeMapRange'); r.inputs[1].default_value=.42; r.inputs[2].default_value=.62; r.inputs[3].default_value=.07; r.inputs[4].default_value=.45; l.new(t.outputs[0],r.inputs[0]); l.new(r.outputs[0],b.inputs['Roughness']); bp=n.new('ShaderNodeBump'); bp.inputs['Strength'].default_value=.12; l.new(t.outputs[0],bp.inputs['Height']); l.new(bp.outputs[0],b.inputs['Normal'])
    bpy.ops.mesh.primitive_plane_add(size=1600,location=(0,600,0)); bpy.context.object.data.materials.append(m)
    def emit(c,s):
        m,n,l=mat('e'); b=n['Principled BSDF']; b.inputs['Emission Color'].default_value=(*c,1); b.inputs['Emission Strength'].default_value=s; b.inputs['Base Color'].default_value=(0,0,0,1); return m
    def tower(warm):
        m,n,l=mat('b'); b=n['Principled BSDF']; b.inputs['Base Color'].default_value=(.02,.02,.03,1); b.inputs['Roughness'].default_value=.25; g=n.new('ShaderNodeNewGeometry'); s=n.new('ShaderNodeVectorMath'); s.operation='DIVIDE'; s.inputs[1].default_value=(2.4,2.4,3.4); l.new(g.outputs['Position'],s.inputs[0]); f=n.new('ShaderNodeVectorMath'); f.operation='FLOOR'; l.new(s.outputs[0],f.inputs[0]); w=n.new('ShaderNodeTexWhiteNoise'); l.new(f.outputs[0],w.inputs['Vector']); fr=n.new('ShaderNodeVectorMath'); fr.operation='FRACTION'; l.new(s.outputs[0],fr.inputs[0]); x=n.new('ShaderNodeSeparateXYZ'); l.new(fr.outputs[0],x.inputs[0])
        def gt(o,v):
            q=n.new('ShaderNodeMath'); q.operation='GREATER_THAN'; q.inputs[1].default_value=v; l.new(o,q.inputs[0]); return q.outputs[0]
        def mul(a,b_):
            q=n.new('ShaderNodeMath'); q.operation='MULTIPLY'; l.new(a,q.inputs[0]); l.new(b_,q.inputs[1]); return q.outputs[0]
        e=mul(gt(w.outputs[0],.72),mul(gt(x.outputs[2],.42),gt(x.outputs[1],.22))); k=n.new('ShaderNodeMath'); k.operation='MULTIPLY'; k.inputs[1].default_value=1.15; l.new(e,k.inputs[0]); l.new(k.outputs[0],b.inputs['Emission Strength']); b.inputs['Emission Color'].default_value=(*warm,1); return m
    T=[tower((1,.62,.3)),tower((.55,.75,1)),tower((1,.8,.6))]; N=[emit((1,.05,.35),14),emit((.05,.5,1),14),emit((.5,.1,1),14),emit((1,.35,.05),12),emit((0,1,.75),9)]
    for side in(-1,1):
        y=-6
        while y<420:
            d=random.uniform(14,28); hh=random.uniform(24,95); w=random.uniform(14,22); bpy.ops.mesh.primitive_cube_add(size=1,location=(side*(15+w/2),y+d/2,hh/2)); o=bpy.context.object; o.scale=(w,d-1.5,hh); o.data.materials.append(random.choice(T))
            for _ in range(3):
                z=random.uniform(4,17); a=random.random()<.5; bpy.ops.mesh.primitive_cube_add(size=1,location=(side*14.3,y+random.uniform(2,d-2),z)); o=bpy.context.object; o.scale=(.3 if a else 1.8,.35 if a else random.uniform(2,5),random.uniform(3,8) if a else random.uniform(.6,1.3)); o.data.materials.append(random.choice(N))
            y+=d
    red=emit((1,.02,.01),30); wh=emit((1,.86,.7),26); dark,_,_=mat('d'); dark.node_tree.nodes['Principled BSDF'].inputs['Base Color'].default_value=(.02,.02,.025,1); dark.node_tree.nodes['Principled BSDF'].inputs['Roughness'].default_value=.18; dark.node_tree.nodes['Principled BSDF'].inputs['Metallic'].default_value=.6
    def box(p,s,m,bev=.0):
        bpy.ops.mesh.primitive_cube_add(size=1,location=p); o=bpy.context.object; o.scale=s; bpy.ops.object.transform_apply(location=False,rotation=False,scale=True)
        if bev: q=o.modifiers.new('b','BEVEL'); q.width=bev; q.segments=4; o.data.shade_smooth() if hasattr(o.data,'shade_smooth') else None
        o.data.materials.append(m)
    def car(x,y,back):
        box((x,y,.62),(1.9,4.5,.62),dark,.22); box((x,y+(.1 if back else -.1),1.12),(1.62,2.3,.56),dark,.24); f=y-2.27 if back else y-2.27
        if back: box((x,f,.78),(1.66,.05,.07),red)
        else:
            for q in(-.68,.68): box((x+q,f,.68),(.36,.06,.14),wh)
    for x,y,b in((2.2,17,1),(5.4,36,1),(2.1,58,1),(5.6,88,1),(2.2,120,1),(-2.4,42,0),(-5.6,66,0),(-2.4,95,0),(-5.5,130,0),(-2.4,170,0)): car(x,y,b)
    haze(1400,130,.0030,(.75,.7,1),.5); cam((1.1,3.2,2.1),(1.4,60,7.5),26)
elif which=='forest':   # dunes of a red desert planet? no: misty hills at dawn
    def h(x,y): return noise.fractal(Vector((x*.0016,y*.0016,5)),1,2,7)*170*min(1,.15+y/1500)+ridged(x,y,.0022,7,1.2)*60*min(1,y/2200)-46+max(0,abs(x)-60)*.10
    o=terrain(420,360,-2400,2400,10,4200,h); rocky(o,(.05,.06,.035),(.055,.10,.03),-80,-60,.3)
    m,n,l=mat('tr'); b=n['Principled BSDF']; b.inputs['Base Color'].default_value=(.012,.03,.016,1); b.inputs['Roughness'].default_value=1
    vs=[];fs=[]
    random.seed(3)
    for i in range(9000):
        t=random.random()**1.6; y=40+t*2600; x=random.uniform(-1,1)*(60+y*.75)
        if noise.noise(Vector((x*.006,y*.006,8)))<-.05 or (abs(x)<14+y*.02): continue
        z=h(x,y); H=random.uniform(11,22)
        for k in range(4):
            zz=z+H*(.1+k*.2); R=H*.21*(1-k*.2); base=len(vs); a0=random.random()*6; vs+= [(x+R*math.cos(a0+q*1.047)*random.uniform(.7,1.2),y+R*math.sin(a0+q*1.047)*random.uniform(.7,1.2),zz-random.uniform(0,.06)*H) for q in range(6)]; vs.append((x,y,zz+H*.36)); fs+=[(base+q,base+(q+1)%6,base+6) for q in range(6)]
    me=bpy.data.meshes.new('f'); me.from_pydata(vs,[],fs); o=bpy.data.objects.new('f',me); sc.collection.objects.link(o); me.materials.append(m)
    water((.01,.03,.03),.05,.5,.3,-22,7000); world(0,.5,(5,14,2.4)); sun(9,166,11,(1,.60,.30),1.2); haze(8000,360,.00062,(1,.86,.74),.78); cam((0,-16,14),(0,700,38),32)
sc.view_settings.exposure={'city':.1,'forest':-1.75,'peak':-.75}[which]
bpy.ops.render.render(write_still=True)
