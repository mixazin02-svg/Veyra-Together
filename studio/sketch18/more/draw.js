// --- waves: many thin lines, added up like light
function lerp(a,b,t){return a+(b-a)*t}
function mix(stops,t){t=Math.max(0,Math.min(.9999,t))*(stops.length-1);const i=Math.floor(t),f=t-i,a=stops[i],b=stops[i+1];return `${a.map((v,k)=>Math.round(lerp(v,b[k],f))).join(',')}`}
const hex=h=>[1,3,5].map(i=>parseInt(h.slice(i,i+2),16));
function wave(c,o){const W=c.width=c.clientWidth*1.5,H=c.height=c.clientHeight*1.5,g=c.getContext('2d');g.scale(1.5,1.5);const w=W/1.5,h=H/1.5;g.globalCompositeOperation='lighter';const st=o.c.map(hex);
 for(let i=0;i<o.n;i++){const k=i/(o.n-1),gr=g.createLinearGradient(0,0,w,0);for(let q=0;q<=8;q++){const x=q/8;const e=o.fade?Math.pow(Math.sin(Math.PI*Math.min(1,Math.max(0,x*.94+.03))),.7):1;gr.addColorStop(x,`rgba(${mix(st,x*.75+k*.25)},${(o.a*(.25+.75*Math.pow(Math.sin(Math.PI*k),1.4))*e).toFixed(3)})`)}
  g.strokeStyle=gr;g.lineWidth=o.w||1;g.beginPath();for(let x=0;x<=w;x+=4){const u=x/w;const tw=Math.sin(u*Math.PI*o.f+o.p+k*o.t);const y=h*o.y+o.A*(tw*(.55+.45*Math.sin(u*4.1+o.p*1.7+k*1.3)))+(k-.5)*o.s*(.35+.65*Math.abs(Math.sin(u*Math.PI*o.f*.5+o.p*.6+k*.7)));x?g.lineTo(x,y):g.moveTo(x,y)}g.stroke()}}
document.querySelectorAll('canvas[data-w]').forEach(c=>wave(c,Object.assign({n:120,a:.2,f:1.6,p:0,t:1.5,y:.5,A:90,s:160,fade:0},JSON.parse(c.dataset.w))));
// --- dots
function dots(c,o){const D=2,w=c.clientWidth,h=c.clientHeight;c.width=w*D;c.height=h*D;const g=c.getContext('2d');g.scale(D,D);const s=o.s,nx=Math.floor(w/s),ny=Math.floor(h/s);let m=null;
 if(o.text||o.pad||o.img){const t=document.createElement('canvas'),k=8;t.width=nx*k;t.height=ny*k;const q=t.getContext('2d');q.fillStyle='#fff';if(o.text){q.font=`${o.wt||800} ${o.size/s*k}px ${o.font||'Rubik'}`;q.textBaseline='alphabetic';q.textAlign=o.al||'left';if(o.ls)q.letterSpacing=o.ls/s*k+'px';q.fillText(o.text,(o.al=='center'?nx/2:(o.x||0)/s)*k,(o.y/s)*k)}
  if(o.pad){q.save();q.scale(nx*k/300,ny*k/200);q.fill(new Path2D('M82 24C100 20 112 30 150 30S200 20 218 24C250 30 268 74 280 120C292 168 276 190 254 186C232 182 222 142 196 142H104C78 142 68 182 46 186C24 190 8 168 20 120C32 74 50 30 82 24Z'));q.restore()}
  const d=q.getImageData(0,0,t.width,t.height).data;m=(i,j)=>{let a=0;for(let y=0;y<k;y++)for(let x=0;x<k;x++)a+=d[((j*k+y)*t.width+i*k+x)*4+3];return a/(k*k*255)}}
 for(let j=0;j<ny;j++)for(let i=0;i<nx;i++){let v=m?m(i,j):0,r=0,col=o.bg||'#1d1d20';let base=o.base===undefined?.13:o.base;
  if(o.rip){const dx=i*s+s/2-o.rip[0],dy=j*s+s/2-o.rip[1],R=Math.hypot(dx,dy);const q=Math.pow(Math.max(0,Math.sin(R/o.rip[2]-1)),2)*Math.max(0,1-R/o.rip[3]);base+=q*.27;if(q>.08)col=o.rc?`rgba(${hex(o.rc)},${Math.min(1,.18+q*1.05)})`:col}
  r=s*base;if(v>.12){col=o.c||'#fff';r=s*(.16+.30*Math.min(1,v*1.15))}
  if(o.hot&&o.hot.some(([a,b,q])=>Math.hypot(i-a,j-b)<=q)){col=o.hc;r=s*.46}
  if(r<=0)continue;g.fillStyle=col;g.beginPath();g.arc(i*s+s/2,j*s+s/2,r,0,7);g.fill()}}
// a sign of a friend: fourfold, from a number
function sign(c,seed,col,dim){const D=2,w=c.clientWidth;c.width=c.height=w*D;const g=c.getContext('2d');g.scale(D,D);const n=11,s=w/n;let r=seed;const rnd=()=>(r=(r*16807)%2147483647)/2147483647;const a={};for(let i=0;i<6;i++)for(let j=0;j<=i;j++){const v=rnd();a[i+','+j]=v>.52?.46:v>.34?.24:.1}
 for(let j=0;j<n;j++)for(let i=0;i<n;i++){let x=Math.abs(i-5),y=Math.abs(j-5);if(x<y)[x,y]=[y,x];const q=a[x+','+y];if(Math.hypot(i-5,j-5)>5.9)continue;g.fillStyle=q<.12?'#26262b':col;g.globalAlpha=q<.12?1:(dim?.6:q<.3?.75:1);g.beginPath();g.arc(i*s+s/2,j*s+s/2,s*q,0,7);g.fill()}}
document.querySelectorAll('canvas[data-g]').forEach(c=>{const[a,b,d]=c.dataset.g.split(',');sign(c,+a,b,d)});
document.fonts.load('800 40px Rubik','Петя').then(()=>document.fonts.ready).then(()=>document.querySelectorAll('canvas[data-d]').forEach(c=>dots(c,JSON.parse(c.dataset.d))));
document.querySelectorAll('[data-n]').forEach(e=>{const[on,all,cols,s,c]=e.dataset.n.split(',');let h='';for(let i=0;i<+all;i++)h+=`<i style="left:${(i%cols)*s}px;top:${Math.floor(i/cols)*s}px;width:${s*.8}px;height:${s*.8}px;border-radius:50%;background:${i<+on?c:'#232327'}"></i>`;e.innerHTML=h});
