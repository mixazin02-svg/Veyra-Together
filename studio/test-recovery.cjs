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
// 10.1: the bridge picks the console gamepad; the owner's own pad keeps gamepad 0
{
 let ws2,ctl=[],out=[]
 global.WebSocket=class{constructor(){ws2=this;this.readyState=1}send(){}close(){this.onclose?.()}}
 const p=controller(1,'k',s=>out.push(s),(i,on)=>ctl.push([i,on]))
 p.start(true);p.inputReady();ws2.onopen()
 ws2.onmessage({data:'slot 1'});assert.deepEqual(ctl,[[1,true]])
 const a=new ArrayBuffer(12);new Uint8Array(a)[1]=16
 ws2.onmessage({data:a});assert.equal(out.at(-1).GamepadIndex,1);assert.equal(out.at(-1).A,1)
 p.local({GamepadIndex:0,A:1});assert.equal(out.at(-1).GamepadIndex,0) // owner plays at the same time
 ws2.onmessage({data:'slot 0'});assert.equal(out.at(-1).GamepadIndex,1);assert.equal(out.at(-1).A,0) // old slot released
 assert.deepEqual(ctl.at(-1),[1,false])
 const before=out.length;p.local({GamepadIndex:0,A:1});assert.equal(out.length,before+1)
 ws2.onmessage({data:a});p.local({GamepadIndex:0,B:1});assert.equal(out.at(-1).GamepadIndex,0);assert.equal(out.at(-1).A,1) // slot 0: guest wins
 p.stop()
 console.log('PASS console gamepad slot')
}
// The bridge (Go embed) and the Qt plugin (resource) ship the same patched player.
{
 const fs=require('node:fs')
 assert(fs.readFileSync(__dirname+'/source/player.js').equals(fs.readFileSync(__dirname+'/plugin/player.js')),'source/player.js and plugin/player.js differ')
 assert(fs.readFileSync(__dirname+'/source/player.js','utf8').includes(require('./player.cjs').controller.toString()),'player.js does not carry the current adapter (player.cjs)')
 console.log('PASS player copies match the adapter')
}
// 16.1: a friend's press goes to the console when it arrives, not with the next
// 4 ms timer of the player; everything else keeps to the timer.
{
 let ws3,now=[]
 global.WebSocket=class{constructor(){ws3=this;this.readyState=1}send(){}close(){this.onclose?.()}}
 const p=controller(1,'k',(s,n)=>now.push([s.A,!!n]))
 p.start(true);p.inputReady();ws3.onopen()
 const a=new ArrayBuffer(12);new Uint8Array(a)[1]=16
 ws3.onmessage({data:a});assert.deepEqual(now.at(-1),[1,true])
 ws3.onclose();assert.deepEqual(now.at(-1),[0,false]) // the release of a lost bridge may wait
 p.local({A:1});assert.deepEqual(now.at(-1),[1,false])
 p.stop()
 // the player's own class: at most one packet in 2 ms, none without a channel
 const js=require('node:fs').readFileSync(__dirname+'/source/player.js','utf8')
 const body=/sendNow\(\)\{(.*?)\}mergeState\(/.exec(js)[1]
 let clock=100,sent=0
 const run=new Function('performance',body)
 const it={_inputInterval:0,_sendInput(){sent++;this._sentAt=clock}}
 const call=()=>run.call(it,{now:()=>clock})
 call();assert.equal(sent,0);it._inputInterval=7
 call();assert.equal(sent,1);clock+=1;call();assert.equal(sent,1);clock+=1;call();assert.equal(sent,2)
 console.log('PASS a press goes out at once')
}
