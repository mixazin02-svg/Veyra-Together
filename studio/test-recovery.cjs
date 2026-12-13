const assert=require('node:assert/strict')
const {controller}=require('./player.cjs')
let next,ws,tries=0,frames=[],sent=[]
global.setInterval=()=>1
global.setTimeout=(f)=>{next=f;return 1}
global.clearTimeout=()=>{next=null}
global.WebSocket=class{
 constructor(){if(++tries<4)throw Error('offline');ws=this;this.readyState=1}
 send(s){sent.push(s)}
 close(){this.onclose()}
}
const pad=controller(1234,'key',s=>frames.push(s))
pad.start(false);assert.equal(tries,0)
pad.start(true);pad.inputReady()
for(let i=0;i<15;i++){if(ws)ws.onclose();assert(next);next()}
ws.onopen();assert.deepEqual(sent,['key','ready'])
const pkt=new ArrayBuffer(12);new Uint8Array(pkt)[1]=16
ws.onmessage({data:pkt});assert.equal(frames.at(-1).A,1)
ws.onclose();assert.equal(frames.at(-1).A,0)
pad.stop();assert.equal(next,null)
console.log('PASS recovery, input, release and stop')
