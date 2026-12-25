import sys,os
from PIL import Image
from concurrent.futures import ThreadPoolExecutor as P
def one(f):
    n=f[:-4]; im=Image.open('bk/'+f)
    if n.startswith(('bg-','tile-')): im.convert('RGB').save(f'site/i/{n}.jpg',quality=86,optimize=True)
    else: im.save(f'site/i/{n}.webp',quality=84,method=4)
list(P(8).map(one,sorted(os.listdir('bk'))))
for a,n in (('sands','petya'),('sea','lena'),('north','sasha'),('lake','kostya')):
    im=Image.open(a+'.png').convert('RGB').resize((1320,743),Image.LANCZOS)
    s=im.resize((300,169),Image.BILINEAR); 
    import io; q=io.BytesIO(); s.save(q,'JPEG',quality=26); s=Image.open(q).resize((1320,743),Image.BICUBIC); s.save(f'site/i/low-{n}.jpg',quality=70)
