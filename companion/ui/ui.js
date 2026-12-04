'use strict';
const by=id=>document.getElementById(id);
const demo={text:'Overlord, single contact. BRAA 090 for 15, angels 14, hot.',voice:'Overlord. Single contact. Bra. Zero niner zero, for fifteen. Angels fourteen, hot.',bearing:'090',distance:15,altitude:14,aspect:'hot',time:'DEMO'};
let enabled=true, lastID=0, stopped=false, showingDemo=false, changingRange=false, changingAudio=false;
const feedLabels={waiting:'Waiting for radar exporter',connected:'Connected · waiting for game data','waiting-flight':'Connected · not in flight',live:'Live · radar feed',unsupported:'Unsupported radar feed',demo:'Demo · no game'};
async function post(path,data){
 const r=await fetch(path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});
 if(!r.ok)throw Error('Request rejected');
}
function audioUI(){
 by('audio').setAttribute('aria-pressed',String(enabled));by('audio').textContent=enabled?'Mute audio':'Enable audio';
}
async function setAudio(next,test=false){
 changingAudio=true;
 try{await post('audio',{enabled:next,volume:Number(by('volume').value),test});enabled=next;audioUI();}
 catch{by('voice-help').textContent='Could not change audio settings.';}
 finally{changingAudio=false;}
}
function show(c,isDemo){
  by('kind').textContent=isDemo?'DEMO':'LIVE';by('callout').textContent=c.text;
  by('subtitle').textContent=isDemo?'Demo callout · no live radar track':c.time+' · from the local game radar feed';
  by('bearing').textContent=c.bearing+'°';by('distance').textContent=c.distance+' NM';by('altitude').textContent=c.altitude+' kft';by('aspect').textContent=c.aspect||'—';
  const n=by('needle');n.classList.add('active');n.style.transform='rotate('+Number(c.bearing)+'deg)';
}
by('audio').addEventListener('click',()=>setAudio(!enabled,!enabled));
by('demo').addEventListener('click',async()=>{
 showingDemo=true;show(demo,true);
 try{await post('audio',{enabled,volume:Number(by('volume').value)});await post('demo',{});}
 catch{by('voice-help').textContent='Could not play the demo.';}
});
by('volume').addEventListener('input',()=>{changingAudio=true;by('volume-out').textContent=by('volume').value+' %';});
by('volume').addEventListener('change',()=>setAudio(enabled));
by('range').addEventListener('input',()=>{changingRange=true;by('range-out').textContent=by('range').value+' NM';});
by('range').addEventListener('change',async()=>{
  try{const r=await fetch('settings',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({range:Number(by('range').value)})});if(!r.ok)throw Error();}catch{by('status').textContent='Could not save range';}finally{changingRange=false;}
});
by('stop').addEventListener('click',async()=>{
  try{const r=await fetch('stop',{method:'POST',headers:{'Content-Type':'application/json'},body:'{}'});if(!r.ok)throw Error();stopped=true;by('status').textContent='Companion stopped';by('status').dataset.feed='';by('stop').disabled=true;}catch{by('status').textContent='Companion unavailable';}
});
async function update(){
  if(stopped)return;
  try{
    const r=await fetch('state',{cache:'no-store'});if(!r.ok)throw Error();const v=await r.json();
    if(stopped)return;
    const status=by('status');status.textContent=feedLabels[v.feed]||v.feed;status.dataset.feed=v.feed;
    by('feed').textContent='This PC only · radar feed 127.0.0.1:'+v.radarPort;
    if(!changingRange){by('range').value=v.range;by('range-out').textContent=v.range+' NM';}
    if(!changingAudio){enabled=v.audioEnabled;audioUI();by('volume').value=v.volume;by('volume-out').textContent=v.volume+' %';}
    const a=v.audioStatus;
    by('voice-help').textContent=a==='speaking'?'Playing via Windows audio…':a==='ok'?'Windows speech completed.':(a==='idle'||a==='muted')?(enabled?'Live audio enabled.':'Live audio muted.'):a;
    const latest=v.calls[0];
    if(latest&&latest.id>lastID){
      show(latest,false);showingDemo=false;lastID=latest.id;
      const list=by('history');
      list.replaceChildren(...v.calls.map(c=>{const el=document.createElement('li'),time=document.createElement('time');time.textContent=c.time;el.append(time,document.createTextNode(c.text));return el;}));
    }else if(!latest&&!showingDemo)by('subtitle').textContent=v.feed==='live'?'Waiting for a detected aircraft.':'Enter a flight to receive tracks.';

  }catch{if(!stopped){by('status').textContent='Companion unavailable';by('status').dataset.feed='';}}
  setTimeout(update,850);
}
update();
