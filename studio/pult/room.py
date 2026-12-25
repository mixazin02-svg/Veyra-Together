import sys,os; sys.path.insert(0,os.path.dirname(os.path.abspath(__file__)))
from kit import *
A=sys.argv[sys.argv.index('--')+1:]; OUT,W,H,SPP,WHO,ST=A[0],int(A[1]),int(A[2]),int(A[3]),A[4],A[5]
MODE='live' if ST=='live' else 'night'
FR=os.path.dirname(os.path.abspath(__file__))+'/../qml/Together/art/scenes/lake-tile.jpg'
s=reset(W,H,SPP,transparent=True); s.render.image_settings.color_mode='RGBA'; day=MODE=='day'; live=MODE=='live'
P=dict(a=dict(wall='#ee8a6c',wall2='#e2745a',floor='#8a5a3c',sofa='#2f7f86',rug='#f3d9b1',acc='#ffd166',led='#ff8a5c'),
       b=dict(wall='#7a78e0',wall2='#6562cf',floor='#6a5a86',sofa='#e79bb5',rug='#c9c4f4',acc='#7be0d0',led='#6f7bff'))
def room(ox,oy,p,lit,kind):
    c=P[p]; on=lit; R=4.0; T=.16; Hh=2.5
    bx=lambda x,y,z,sx,sy,sz,m,**k: box(ox+x,oy+y,z,sx,sy,sz,m,**k)
    wall=mat(c['wall'],.85); wall2=mat(c['wall2'],.85); wood=mat(c['floor'],.5); dark=mat('#1d1f2b',.45); white=mat('#f4efe6',.6); metal=mat('#c9ccd6',.3,metal=.9)
    base=mat('#2a2c44' if not day else '#f4efe6',.7)
    bx(-T,-0,-.34,R+T,R+T,.30,base,bev=.05)
    for i in range(8): bx(0,i*R/8,-.04,R,R/8-.012,.05,wood,bev=.006)          # boards
    bx(-T,0,0,T,R+T,Hh,wall2,bev=.03); bx(0,R,0,R,T,Hh,wall,bev=.03)
    sk=mat('#fbf4ea',.6); bx(0,0,0,.035,R,.13,sk,bev=.008); bx(0,R-.035,0,R,.035,.13,sk,bev=.008)
    # rug
    cyl(ox+2.15,oy+1.95,.012,1.18,.03,mat(c['rug'],.95),bev=.012); cyl(ox+2.15,oy+1.95,.02,.86,.03,mat(c['wall'],.95),bev=.01); cyl(ox+2.15,oy+1.95,.028,.6,.03,mat(c['rug'],.95),bev=.01)
    # tv on the wall y=R : seen by the camera
    sw,sh=1.9,1.07; tx,tz=1.05,1.0
    bx(tx-.05,R-.12,tz-.05,sw+.1,.09,sh+.1,dark,bev=.03)
    fr=pic(FR,3.2 if live else .0) if live else mat('#0c1020',.15,coat=1)
    if not live and lit: fr=mat('#0c1020',.15,em=1.4,ecol='#1c2f66')
    quad((ox+tx,oy+R-.125,tz),(sw,0,0),(0,0,sh),fr)
    if lit:
        led=mat(c['led'],.5,em=9); bx(tx-.02,R-.028,tz-.02,sw+.04,.012,sh+.04,led,bev=0)
    # stand with a plain box and speakers
    bx(.85,R-.52,.10,2.3,.42,.42,white,bev=.03); bx(.95,R-.535,.15,.68,.02,.32,wood,bev=.01); bx(1.66,R-.535,.15,.68,.02,.32,wood,bev=.01); bx(2.37,R-.535,.15,.68,.02,.32,wood,bev=.01)
    for lx in (.95,2.95): bx(lx,R-.45,0,.07,.3,.12,dark,bev=.01)
    bx(1.30,R-.44,.52,.56,.26,.09,dark,bev=.02)
    if lit: bx(1.38,R-.446,.555,.10,.012,.018,mat('#aef7c8',.4,em=14),bev=0)
    for lx in (1.00,2.80): bx(lx,R-.42,.52,.2,.2,.32,dark,bev=.03)
    # sofa: back to the camera corner side x=R? it stands along x, facing y=R
    so=mat(c['sofa'],.92); X=1.05; Y=.42
    bx(X,Y,.12,2.2,.92,.30,so,bev=.09,seg=5); bx(X,Y-.06,.12,2.2,.26,.72,so,bev=.11,seg=5)
    for ax in (X-.16,X+2.02): bx(ax,Y-.04,.12,.30,.96,.50,so,bev=.11,seg=5)
    for i in range(2): bx(X+.16+i*.95,Y+.18,.38,.92,.70,.17,so,bev=.07,seg=5)
    box(ox+X+.22,oy+Y+.18,.52,.42,.16,.40,mat(c['acc'],.9),bev=.075,rot=(math.radians(-18),0,.15),seg=5)
    for lx,ly in ((X,Y),(X+2.0,Y),(X,Y+.8),(X+2.0,Y+.8)): cyl(ox+lx+.08,oy+ly+.06,0,.035,.13,wood,bev=.005)
    # low table with a gamepad
    cyl(ox+2.15,oy+2.12,.30,.46,.05,white,bev=.02); 
    for k in range(3):
        a=k*2.094+.5; cyl(ox+2.15+.3*math.cos(a),oy+2.12+.3*math.sin(a),0.03,.022,.28,wood,bev=.004)
    pad(ox+2.10,oy+2.10,.36,c['acc'] if kind else '#f7f7f7',.55 if kind else -.35)
    cyl(ox+2.42,oy+2.34,.35,.055,.12,mat(c['wall2'],.4),bev=.01)
    # wall x=0: window, shelf, desk
    if kind==0:
        win(ox,oy,.95,1.0,1.25,1.15,day)
        bx(0.02,2.55,1.35,.24,1.05,.045,wood,bev=.01); bx(0.02,2.55,1.80,.24,1.05,.045,wood,bev=.01)
        random.seed(4); y=2.6
        for z in (1.395,1.845):
            y=2.6
            while y<3.35:
                t=random.uniform(.04,.085); h=random.uniform(.24,.36); bx(.05,y,z,.17,t,h,mat(random.choice(['#f3c969','#2f7f86','#f4efe6','#283a5e','#ef9a7a']),.7),bev=.008); y+=t+.004
                if random.random()<.12: y+=.1
        plant(ox+.42,oy+3.45,.36,1)
        lamp(ox+.48,oy+.42,lit,'#ffd9a0',day)
    else:
        bx(.04,.55,.74,.62,1.75,.05,white,bev=.015)
        for ly in (.62,2.2): bx(.1,ly,0,.5,.045,.74,metal,bev=.01)
        # monitor facing +x
        bx(.16,1.02,1.03,.05,.92,.54,dark,bev=.02); bx(.15,1.42,.79,.05,.12,.3,dark,bev=.01); bx(.1,1.28,.79,.24,.4,.02,dark,bev=.008)
        m=pic(FR,3.0) if live else (mat('#0c1020',.2,em=2.2,ecol='#3a3fd0') if lit else mat('#0c1020',.2))
        quad((ox+.215,oy+1.05,1.06),(0,.86,0),(0,0,.48),m)
        bx(.36,1.15,.79,.16,.5,.022,dark,bev=.008); bx(.30,.68,.79,.2,.2,.36,dark,bev=.03)
        chair(ox+.98,oy+1.45,c)
        # hexes of light on the wall
        for k,(yy,zz) in enumerate([(2.75,1.75),(3.10,1.55),(3.10,1.95),(2.75,1.35),(3.45,1.75)]):
            col=[c['acc'],c['led'],'#ff8fc7',c['led'],c['acc']][k]
            cyl(ox+.03,oy+yy,zz-.02,.19,.04,mat(col,.5,em=5 if lit else 0),bev=.008,rot=(0,math.pi/2,0),v=6)
        plant(ox+3.62,oy+3.55,.30,2)
        lamp(ox+3.55,oy+.50,lit,'#c9b8ff',day)
        bx(.35,2.75,0,.5,.9,.34,mat(c['acc'],.95),bev=.14,seg=6)
    # a picture on the back wall
    if kind==0:
        bx(3.22,R-.05,1.35,.5,.04,.66,white,bev=.01); quad((ox+3.26,oy+R-.055,1.39),(.42,0,0),(0,0,.58),mat(c['sofa'],.8))
        cyl(ox+3.47,oy+R-.058,1.60,.13,.012,mat(c['acc'],.8),bev=0,rot=(math.pi/2,0,0))
def win(ox,oy,y,z,w,h,day):
    f=mat('#fbf4ea',.5); box(ox-.02,oy+y-.06,z-.06,.09,w+.12,h+.12,f,bev=.02)
    quad((ox+.075,oy+y+w,z),(0,-w,0),(0,0,h),mat('#9fd8ff',.3,em=2.4) if day else mat('#16204a',.2,em=.9,ecol='#2b3f8f'))
    if not day:
        random.seed(8)
        for i in range(16):
            yy=y+random.uniform(.05,w-.08); zz=z+random.uniform(.04,h*.55); box(ox+.076,oy+yy,zz,.004,.035,.045,mat('#ffd27a',.5,em=7),bev=0)
        cyl(ox+.077,oy+y+w*.78,z+h*.80,.09,.004,mat('#fff3d6',.5,em=6),bev=0,rot=(0,math.pi/2,0))
    box(ox+.07,oy+y+w/2-.02,z,.03,.04,h,f,bev=.006); box(ox+.07,oy+y,z+h*.62,.03,w,.04,f,bev=.006)
def lamp(x,y,lit,col,day):
    d=mat('#2b2d3a',.4,metal=.4); cyl(x,y,0,.17,.03,d,bev=.01); cyl(x,y,.02,.014,1.5,d,bev=0)
    cyl(x,y,1.42,.23,.34,mat('#fff2dc',.8,em=(7 if lit and not day else .3),ecol=col),bev=.01,r2=.15)
    if lit and not day: point((x,y,1.30),46,col,.12); point((x,y,1.95),30,col,.1)
def plant(x,y,z,seed):
    cyl(x,y,0,.17,.32,mat('#f4efe6',.6),bev=.02,r2=.21); random.seed(seed); g=[mat('#3f9e6a',.7),mat('#2c7f58',.7),mat('#62b97e',.7)]
    for i in range(15):
        a=random.uniform(0,6.28); t=random.uniform(.25,.9); L=random.uniform(.30,.52)
        o=ball(x+math.cos(a)*L*.45*math.sin(t),y+math.sin(a)*L*.45*math.sin(t),.36+L*.62*math.cos(t)*1.2,1,random.choice(g),sc=(.075,.018,L*.62)); o.rotation_euler=(0,t,a)
def chair(x,y,c):
    m=mat('#23243a',.6); a=mat(c['acc'],.7); cyl(x,y,.02,.26,.05,m,bev=.015); cyl(x,y,.05,.035,.40,m,bev=0)
    box(x-.26,y-.27,.42,.52,.54,.12,m,bev=.05,seg=5); box(x+.18,y-.26,.50,.11,.52,.84,m,bev=.05,rot=(0,math.radians(9),0),seg=5); box(x+.165,y-.07,.52,.12,.14,.82,a,bev=.05,rot=(0,math.radians(9),0),seg=5)
def pad(x,y,z,col,rot):
    m=mat(col,.35,coat=.4); d=mat('#22242f',.5); e=bpy.data.objects.new('e',None); bpy.context.collection.objects.link(e); parts=[]
    parts+= [box(-.15,-.075,0,.30,.13,.055,m,bev=.026,seg=5)]
    for k in (-1,1):
        parts+=[ball(k*.135,-.055,.022,.062,m,sc=(1,1.25,.62)), ball(k*.150,-.115,.016,.046,m,sc=(.95,1.3,.62))]
    parts+=[cyl(-.095,.012,.05,.026,.022,d,bev=.006),cyl(.045,-.035,.05,.026,.022,d,bev=.006),cyl(-.045,-.035,.048,.022,.012,d,bev=.004)]
    for dx,dy,cc in ((0,.026,'#ffd166'),(0,-.026,'#5fd38a'),(.026,0,'#ff6b6b'),(-.026,0,'#5aa9ff')): parts.append(cyl(.098+dx,.012+dy,.05,.011,.014,mat(cc,.4),bev=.003))
    for p in parts: p.parent=e
    e.location=(x,y,z); e.rotation_euler=(0,0,rot); e.scale=(1.5,1.5,1.5)

P['c']=dict(wall='#5fb39a',wall2='#4a9d86',floor='#7a5a44',sofa='#f0b35a',rug='#eaf4df',acc='#ff7d6b',led='#7dffc8')
P['d']=dict(wall='#e08bb0',wall2='#cf769d',floor='#6d5560',sofa='#5c64b8',rug='#fbe3ee',acc='#8fe0ff',led='#ff9ad0')
KIND=dict(a=0,b=1,c=0,d=1)
lit=ST!='off'
if WHO=='e':
    R=4.0;T=.16;Hh=2.5; w=mat('#4a4f74',.9); w2=mat('#40456a',.9)
    box(-T,0,-.34,R+T,R+T,.30,mat('#2a2c44',.7),bev=.05)
    for i in range(8): box(0,i*R/8,-.04,R,R/8-.012,.05,mat('#4b4766',.6),bev=.006)
    box(-T,0,0,T,R+T,Hh,w2,bev=.03); box(0,R,0,R,T,Hh,w,bev=.03)
    n=mat('#fff3d6',.5,em=10,ecol='#ffd9a0'); box(1.45,R-.05,1.33,1.1,.04,.14,n,bev=.03); box(1.93,R-.05,.85,.14,.04,1.1,n,bev=.03); point((2,R-.6,1.4),40,'#ffd9a0',.3)
    for x,y,z,a in ((1.0,2.5,.0,.7),(1.1,2.6,.72,.55),(2.6,1.0,.0,.8)): box(x,y,z+.02,a,a,a*.9,mat('#c79a63',.8),bev=.02)
else: room(0,0,WHO,lit,KIND[WHO])
OFF=4.75
world(hexc('#4a4f96'),.55 if lit else .42); area((10,-8,11),(2,2,0),7,1500 if lit else 900,'#a9b0ff'); area((-3,-5,9),(2,2,0),5,420 if lit else 60,'#ffc4a0')
if lit and WHO!='e': point((2.1,2.6,2.2),60,dict(a='#ffb27a',b='#8a86ff',c='#9affd0',d='#ffb0d8')[WHO],.3)
C=Vector((2,2,1.02)); d=Vector((1,-1,0)).normalized(); el=math.radians(31); L=30
Z=float(A[6]) if len(A)>6 else 6.1
if len(A)>7: C=Vector([float(v) for v in A[7].split(',')])
cam(C+d*L*math.cos(el)+Vector((0,0,L*math.sin(el))),C,ortho=Z)
out(OUT)
