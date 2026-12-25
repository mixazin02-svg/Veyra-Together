const {chromium}=require('playwright');const D=__dirname;(async()=>{const b=await chromium.launch();const err=[];
const go=async(name,w,h,f)=>{const p=await b.newPage({viewport:{width:w,height:h},deviceScaleFactor:w<800?2:1.25});p.on('pageerror',e=>err.push(name+': '+e));p.on('requestfailed',r=>err.push(name+' '+r.url()));await p.goto('file://'+D+'/site/index.html');await p.waitForTimeout(900);await f(p);await p.waitForTimeout(1300);await p.screenshot({path:`${D}/P_${name}.png`});await p.close()};
const c=t=>p=>p.click(t);const j=[
 ['home',1440,810,async()=>{}],['calling',1440,810,async p=>{await p.click('[data-call="1"]');await p.waitForTimeout(300)}],
 ['game',1440,810,async p=>{await p.click('[data-call="1"]');await p.waitForTimeout(3600)}],['gameme',1440,810,async p=>{await p.click('[data-f=lena]');await p.click('[data-call="1"]');await p.waitForTimeout(3300);await p.click('[data-pass]')}],
 ['guest',1440,810,async p=>{await p.click('[data-f=sasha]');await p.click('[data-call="0"]');await p.waitForTimeout(3300)}],['off',1440,810,c('[data-f=kostya]')],['friends',1440,810,c('[data-go=friends]')],
 ['pad',1440,810,async p=>{await p.click('[data-go=pad]')}],...[0,1,2,3,4,5].map(i=>['set'+i,1440,810,async p=>{if(i%2)await p.click('[data-f=lena]');await p.click('[data-go=set]');await p.click(`[data-tab="${i}"]`)}]),
 ['phone',390,780,async()=>{}]];
const q=j.slice();await Promise.all([0,1,2,3,4].map(async()=>{for(let x;x=q.shift();)await go(...x).catch(e=>err.push(x[0]+' '+e))}));console.log(err.join('\n')||'ok');await b.close()})()
