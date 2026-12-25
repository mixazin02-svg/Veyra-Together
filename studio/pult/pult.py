import sys,os; sys.path.insert(0,os.path.dirname(os.path.abspath(__file__)))
from kit import *
A=sys.argv[sys.argv.index('--')+1:]; OUT,W,H,SPP,MODE=A[0],int(A[1]),int(A[2]),int(A[3]),A[4]
s=reset(W,H,SPP,look='AgX - Medium High Contrast'); dark=MODE.endswith('d'); scr=MODE.rstrip('d')
TILT=math.radians(20); k=math.cos(TILT)
X=lambda px:(px-720)/100
Y=lambda py:(405-py)/100/k
C=dict(body='#fbe6bd',well='#d8c79f',key='#fbf5e6',ink='#24262b',or_='#ff6a2b',gr='#2fae6e',gray='#b9b4a8') if not dark else dict(body='#40444f',well='#2c2f37',key='#666c7b',ink='#15161a',or_='#ff7434',gr='#2fae6e',gray='#7b8191')
body=mat(C['body'],.55); key=mat(C['key'],.5); inkm=mat(C['ink'],.45); glass=mat('#0a0d10',.12,coat=.6); org=mat(C['or_'],.42); grn=mat(C['gr'],.42); gray=mat(C['gray'],.5); metal=mat('#d6d8dc',.28,metal=1); yel=mat('#ffc531',.42); blu=mat('#3a7bff',.42)
DEEP=1.5
def shell(holes):
    """the body with windows in it; each: x,y,w,h in pixels, and the light inside"""
    xs=sorted({-12.0,12.0}|{v for x,y,w,h,_ in holes for v in (X(x),X(x+w))}); ys=sorted({-10.0,10.0}|{v for x,y,w,h,_ in holes for v in (Y(y),Y(y+h))})
    for i in range(len(xs)-1):
        for j in range(len(ys)-1):
            mx,my=(xs[i]+xs[i+1])/2,(ys[j]+ys[j+1])/2
            if any(X(x)<mx<X(x+w) and Y(y+h)<my<Y(y) for x,y,w,h,_ in holes): continue
            o=box(xs[i],ys[j],-DEEP,xs[i+1]-xs[i],ys[j+1]-ys[j],DEEP,body,bev=0)
            o.modifiers.clear()
            for p in o.data.polygons: p.use_smooth=False
    fl=mat('#141838',.8); box(-12,-10,-DEEP-.2,24,20,.2,fl,bev=0)
    for x,y,w,h,ls in holes:
        a,b,c,e=X(x),X(x+w),Y(y+h),Y(y); r=.10
        for q in ((a-r,c-r,b-a+2*r,r),(a-r,e,b-a+2*r,r),(a-r,c,r,e-c),(b,c,r,e-c)): box(q[0],q[1],-.02,q[2],q[3],.09,rimm,bev=.035)
        for fx,fy,col,p in ls: point((a+(b-a)*fx,c+(e-c)*fy,-.75),p,col,.25)
rimm=mat(C['ink'],.35)
def cut(x,y,w,h,m=None,d=.05,r=.12):
    """a well: a darker plate with a raised frame around it"""
    f=mat(C['well'],.6); box(X(x)-.045,Y(y+h)-.045/k,0,w/100+.09,h/100/k+.09/k,.035,body,bev=.03); return box(X(x),Y(y+h),.02,w/100,h/100/k,.03,m or f,bev=.012)
def button(x,y,w,h,m,z=.30,down=False):
    cut(x-9,y-9,w+18,h+18,inkm); o=box(X(x),Y(y+h),.0,w/100,h/100/k,.12 if down else z,m,bev=.11,seg=6); return o
def led(x,y,c,on=True): cyl(X(x),Y(y),.0,.07,.04,inkm,bev=.01); ball(X(x),Y(y),.03,.048,mat(c,.4,em=9) if on else mat('#5a5a5a',.4),sc=(1,1,.6))
def knob(x,y,r,a,ticks=11):
    cyl(X(x),Y(y),0,r/100*1.16,.04,inkm,bev=.02); cyl(X(x),Y(y),.03,r/100,.42,key,bev=.05,r2=r/100*.93); cyl(X(x),Y(y),.44,r/100*.78,.03,gray,bev=.02)
    an=math.radians(90-a); L=r/100*.42; o=box(-.028,-.20,0,.056,.40,.03,org,bev=.01); o.location=(X(x)+math.cos(an)*L,Y(y)+math.sin(an)*L,.485); o.rotation_euler=(0,0,an-math.pi/2)
    for i in range(ticks):
        q=math.radians(90-(-135+270*i/(ticks-1))); R=r/100*1.34; t=box(-.012,-.05,0,.024,.10,.008,inkm,bev=0); t.location=(X(x)+math.cos(q)*R,Y(y)+math.sin(q)*R,.004); t.rotation_euler=(0,0,q-math.pi/2)
def toggle(x,y,on):
    cut(x,y,92,46,inkm,r=.2); cyl(X(x+(68 if on else 24)),Y(y+23),.03,.19,.22,org if on else gray,bev=.04)
def slot(x,y): 
    cyl(X(x),Y(y),0,.075,.03,metal,bev=.01); box(X(x)-.055,Y(y)-.01,.03,.11,.02,.004,inkm,bev=0,rot=(0,0,.6))
def grille(x,y,nx,ny,st=15):
    for i in range(nx):
        for j in range(ny): cyl(X(x+i*st),Y(y+j*st),.001,.042,.004,inkm,bev=0,v=16)
for a,b in ((26,26),(1414,26),(26,784),(1414,784)): slot(a,b)
menu=[(64,132,'home'),(212,132,'friends'),(360,132,'pad'),(508,150,'set')]
on={'home':'home','live':'home','friends':'friends','set':'set'}[scr]
for x,w,n in menu: button(x,34,w,44,org if n==on else key,z=.10 if n==on else .22)
OR,BL,GR,PK='#ff9a5c','#7f7bff','#7dffc8','#ff9ad0'
vio=mat('#7f7bff' if not dark else '#6e69f5',.42)
def friends(sel,n):
    for i in range(5):
        x=64+i*176; button(x,694,158,62,[vio if i==sel else key,key,key,key,gray][i] if i==sel or i<4 else gray,z=.14 if i==sel else .26)
        if i<4: led(x+79,672,'#46ff8f',i<n)
if scr=='home':
    shell([(64,112,862,428,[(.25,.35,OR,60),(.75,.35,BL,60)])])
    button(99,574,360,76,org,z=.36); button(531,574,360,76,vio,z=.36)
    friends(0,2)
    cut(984,112,392,170,glass)
    knob(1072,404,70,0,3); knob(1288,404,70,60,11)
    toggle(1026,560,True); toggle(1242,560,True); toggle(1026,668,False); toggle(1242,668,True)
if scr=='live':
    shell([(64,112,862,428,[(.25,.35,OR,60),(.75,.35,BL,60)])])
    # the lever: whose gamepad it is
    cut(214,592,562,70,inkm,r=.3); box(X(222),Y(655),.03,5.46,.56/k,.02,gray,bev=.01)
    button(562,594,206,66,org,z=.52)
    for i,(c_,o) in enumerate((('#46ff8f',1),('#46ff8f',1),('#46ff8f',1),('#ffc531',1))): led(74+i*216,728,c_,o)
    cut(984,112,392,250,glass); button(984,412,392,84,key,z=.32)
    knob(1072,624,66,40,9); knob(1288,624,66,-70,9)
if scr=='friends':
    W_,G=304,32
    shell([(64+i*(W_+G),134,W_,306,[(.5,.35,[BL,GR,PK,'#ffd9a0'][i],[52,52,0,14][i])]) for i in range(4)])
    for i in range(4):
        x=64+i*(W_+G); button(x,498,W_,60,[vio,key,key,org][i],z=[.14,.28,.28,.34][i])
        if i<3: led(x+W_/2,470,'#46ff8f',i<2)
    cut(64,622,640,118,glass); button(744,622,298,118,org,z=.4); button(1078,622,298,118,key,z=.36)
if scr=='set':
    cut(64,112,250,628,glass)
    shell([(362,112,560,300,[(.3,.4,OR,70),(.8,.4,OR,30)])])
    knob(1060,250,92,60,11); knob(1292,250,60,-30,9)
    for i in range(3): toggle(1284,470+i*92,i!=1)
    for i in range(3): button(362+i*190,592,172,110,[key,org,key][i],z=[.30,.14,.30][i])
world(hexc('#e8ecf5' if not dark else '#8a93b8'),.55 if not dark else .28)
area((-9,8,9),(0,0,0),5,1750 if not dark else 1250,'#fff3e2'); area((9,2,7),(0,0,0),6,260 if not dark else 240,'#cfe0ff')
D=20; cam((0,-D*math.sin(TILT),D*math.cos(TILT)),(0,0,0),ortho=14.4)
out(OUT)
