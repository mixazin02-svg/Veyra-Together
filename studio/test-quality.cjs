const vm=require('node:vm'),assert=require('node:assert/strict')
const fields={}, $=id=>fields[id]??={checked:true,value:'auto',options:[]}
const mock={host:true,ready:true,ending:false,performance, $, show(){},stream:{getVideoTracks:()=>[{getSettings:()=>({height:1080})}]}}
const source=require('fs').readFileSync(__dirname+'/source/web/quality.js','utf8').replaceAll('\r','')
const q=vm.runInNewContext(source.replace('return {\n    connect,','return {set:(x,y,m)=>{info=x;remote=y;measured=m},sample,connect,')+'\nqualityLab',mock)
const both={av1:'efficient',h264:'efficient'}
q.set(both,both,55)
assert.equal(q.codec(),'av1')
assert.equal(q.capture('auto')[3],32)
$('priority').value='response'
assert.equal(q.codec(),'h264')
assert.equal(q.capture('auto')[3],18)
$('priority').value='detail'
q.set(both,{h264:'unknown'},6)
assert.equal(q.codec(),'h264')
assert.equal(q.capture('auto')[1],720)
q.set(both,both,120)
assert.equal(q.capture('auto')[3],60)
q.sample({ms:23,drop:9,loss:4})
for(let i=0;i<3;i++)q.adjust(20e6)
assert.equal(q.scale,1.5)
q.sample({ms:4,drop:0,loss:0})
for(let i=0;i<7;i++)q.adjust(20e6)
assert.equal(q.scale,1)
$('adaptive').checked=false
for(let i=0;i<5;i++)q.adjust(2e6)
assert.equal(q.scale,1)
console.log('PASS profile selection, overload, recovery, manual override')
