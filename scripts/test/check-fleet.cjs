// The download regression can be run with plain Node.js, without jsdom.
async function checkLogDownload(){
 const fs=require("node:fs"),path=require("node:path"),vm=require("node:vm"),assert=require("node:assert/strict");
 const js=fs.readFileSync(path.resolve(__dirname,"../../core/web/app.js"),"utf8");
 const start=js.indexOf("async function downloadDeviceLog("),end=js.indexOf("async function showDevLog(",start);
 assert(start>=0&&end>start,"log download implementation missing");
 let request,downloaded,clicked=0,revoked=0,reply,notices=[];
 const fakeLink={click(){clicked++},remove(){}};
 const context={KEY:"test-secret",AbortController,Blob,
   fetch:async(url,options)=>{request={url,options};return reply;},
   toast:msg=>notices.push(msg),document:{body:{append(){}},createElement:()=>fakeLink},
   URL:{createObjectURL(blob){downloaded=blob;return "blob:mock";},revokeObjectURL(){revoked++;}},
   setTimeout:fn=>{fn();},};
 vm.createContext(context);vm.runInContext(js.slice(start,end),context);
 const button={disabled:false};
 reply=new Response("sample log\n",{headers:{"Content-Type":"text/plain"}});
 await context.downloadDeviceLog("node/one","app",button);
 assert.equal(request.url,"/api/node/node%2Fone/local/logs?source=app&download=1");
 assert(!request.url.includes("test-secret"));assert.equal(request.options.headers.Authorization,"Bearer test-secret");
 assert.equal(request.options.redirect,"error");assert.equal(await downloaded.text(),"sample log\n");
 assert.equal(fakeLink.download,"swarm-app.log");assert.equal(clicked,1);assert.equal(revoked,1);assert(!button.disabled);
 reply=new Response("too big",{headers:{"Content-Length":String(32*1024*1024+1)}});
 await context.downloadDeviceLog("node","app",button);assert.match(notices.at(-1),/32 MiB/);assert.equal(clicked,1);
 let released=false;
 reply={ok:true,headers:new Headers(),body:{getReader:()=>({read:async()=>({done:false,value:{byteLength:32*1024*1024+1}}),releaseLock(){released=true;}})}};
 await context.downloadDeviceLog("node","app",button);assert(released);assert(request.options.signal.aborted);assert.equal(clicked,1);
 reply=new Response("denied",{status:403});await context.downloadDeviceLog("node","app",button);assert.match(notices.at(-1),/403/);assert(!button.disabled);
 console.log("OK authenticated log download, exact bytes, size limits, HTTP errors");
}
if(process.argv.includes("--log-only")){
 checkLogDownload().catch(e=>{console.error(e);process.exitCode=1;});return;
}
const {JSDOM,VirtualConsole}=require("jsdom"),fs=require("fs"),assert=require("node:assert/strict");
process.chdir(require("path").resolve(__dirname,"../.."));
const read=n=>fs.readFileSync("core/web/"+n,"utf8");
const time = new Date().toISOString();
const device = {id:"a", name:"Winda", platform:"windows", http:"127.0.0.1:7777"};
const job = {id:"one",kind:"tool",title:"Generowanie muzyki z wokalem",tool:"YuE2-Studio",
  status:"running",attempts:1,node:"a",created:time,progress:35};
const data = {
  self:"a",me:{role:"admin",name:"qa"},now:time,info:{leaderAlive:true,leaderId:"a",role:"leader"},
  state:{nodes:{a:device},settings:{clusterName:"Test"},jobs:{one:job},files:{},events:[]},
  reports:{a:{metrics:{},limits:{mode:"auto"},models:[],tools:[],platform:"windows",appVersion:"1.0",receivedAt:time}}
};

const phone={id:"b",name:"Motorola",platform:"android",http:"192.168.10.2:7777"};
data.state.nodes.b=phone;
data.reports.b={...data.reports.a,platform:"android",metrics:{cores:6,cpuScope:"swarm",cpuPercent:26.3}};
const configWrites=[],events=[],errors=[],vc=new VirtualConsole();
vc.on("jsdomError",e=>errors.push(String(e.cause?.stack||e.stack).slice(0,540)));
const win=new JSDOM(read("index.html"),{url:"http://localhost/urzadzenia",pretendToBeVisual:true,runScripts:"dangerously",virtualConsole:vc}).window;
const doc=win.document,$=sel=>doc.querySelector(sel);
win.matchMedia=()=>({matches:false,addEventListener(){}});
win.HTMLElement.prototype.scrollIntoView=()=>{};
win.TextEncoder=TextEncoder;win.TextDecoder=TextDecoder;
win.fetch=async(path,o={})=>{
 events.push(path);let d={packages:[]};
 if(path.endsWith("/local/toolset"))d={tools:[{name:"zip-test",command:"python",args:["demo.py"],workDir:"C:/demo",params:[]}],os:"windows"};
 if(path==="/api/tool-package"){
   assert.equal(o.headers["X-Swarm-Package"],"1");
   const q=o.headers["Content-Type"]==="application/zip"?{}:JSON.parse(o.body);
   if(q.action==="export"){assert.equal(q.digest,"abcd");assert.equal(q.folder,"C:/Zapis");}
   if(q.action==="install"){assert.equal(q.digest,"abcd");assert.equal(q.name,"copy");assert.equal(q.upload,"id");}
   d={tool:{name:"zip-test",command:"python"},files:["demo.py"],size:123,digest:"abcd",upload:"id",path:"archive.zip"};
 }
 if(path==="/api/hello")d={setupDone:true,local:true,key:"test",langSetting:"pl"};
 if(path==="/api/state")d=data;
 if(process.argv.includes("--config")){
   if(path==="/api/timings")return Response.json([
    {key:"control",min:50,max:250,default:100,label:"Control",group:"Rój"},
    {key:"heartbeat",min:200,max:900,default:450,label:"Heartbeat",group:"Rój"},
    {key:"report",min:500,max:2000,default:1500,label:"Report",group:"Rój"}]);
   if(path.endsWith("/local/models/storage"))return Response.json({storage:{directory:"models",free:100,total:200,used:10}});
   if(path.startsWith("/api/cluster/plan"))return Response.json({ok:false,reason:"RAM"});
   if(o.method==="PATCH"){
     const q=JSON.parse(o.body);configWrites.push(q);
     if(path==="/api/settings")Object.assign(data.state.settings,q.changes);
     else Object.assign(device,q.changes);
     return Response.json({ok:true,version:"new"});
   }
   if(path==="/api/local/config"||path==="/api/node/a/local/config")
      return Response.json({version:"test",config:{name:device.name,nodeId:"a",keepScreenOn:!!device.keepScreenOn,limits:{},llama:{},dirs:{}},report:{id:"a"},metrics:{}});
 }
 if(path.startsWith("/api/node/")&&path.endsWith("config")){
   const id=path.split("/")[3];d={config:{name:data.state.nodes[id].name,nodeId:id,limits:{},llama:{},dirs:{}},report:{id},metrics:{}};
 }
 if(path.startsWith("/i18n/"))d=JSON.parse(read(path.slice(1)));
 if(path==="/api/local/config")d={config:{}};
 if(path==="/api/local/model-library")d={linked:[],directory:"dir"};
 if(path==="/api/local/model-library?progress=1")d={active:true,phase:"verify",name:"próba.bin",done:51,total:100};
 if(path==="/api/local/model-library"&&o.body){
  const q=JSON.parse(o.body);
  const items=[{name:"Base",path:"/Base.gguf",meta:{arch:"llama"}},{name:"Wrong",path:"/Wrong.gguf",meta:{arch:"qwen2"}},
   {name:"Tune",path:"/Tune.gguf",meta:{adapter:true}}];
  if(q.action==="lora")d={items,adapter:q.path?{arch:"llama",base:"Base"}:null};
  if(q.action==="scan"){
    if(process.argv.includes("--transfer"))d={items:[{id:"sample",name:"próba.bin",path:"/źródło/próba.bin",size:100}],skipped:0};
    else {assert(q.lora);d={items};}
  }
  if(q.action==="import"){
    assert.equal(q.id,"sample");await new Promise(r=>win.releaseImport=r);
    d={linked:[],directory:"dir",imported:"/模型/próba.bin"};
  }
 }
 if(path.startsWith("/api/hf/models?"))d=[{id:"example/Base",gguf:true,updated:time}];
 if(path.includes("/local/logs"))d={version:"test",sources:[{id:"app",size:5,title:"test"}],source:"app",lines:["ok"]};
 return Response.json(d);
};
const wait=()=>new Promise(r=>setTimeout(r,140));
for(const file of ["i18n.js","help.js","workspace.js","app.js"]){
 const script=doc.createElement("script");script.textContent=read(file);doc.body.append(script);
}
(async()=>{
 await checkLogDownload();
 if(process.argv.includes("--config")){
  data.settingsVersion="v1";
  Object.assign(data.state.settings,{defaultModel:"other",allowSharding:true,modelCluster:{enabled:true,model:"active",workers:[]}});
  await wait();await win.refresh();win.goTab("modele");await wait();
  assert($("#mcStop"));assert($("#mcForce"));
  const m=$("#mcModel");m.add(new win.Option("other","other"));m.value="other";m.onchange({target:m});await wait();
  assert($("#mcStop"));await $("#mcStop").onclick();await wait();
  assert.equal(configWrites[0].version,"v1");assert.deepEqual(Object.keys(configWrites[0].changes),["modelCluster"]);
  assert.equal(data.state.settings.defaultModel,"other");
  win.goTab("moc");await wait();assert($("#s_sh"));
  win.goTab("ustawienia");await wait();assert(!$("#s_sh"));
  assert.equal($("#time_report").value,"1.5");
  $("#time_control").value=250;$("#timingForm").oninput();assert($("#timeSave").disabled);
  $("#timeDefaults").click();assert.equal($("#time_control").value,"100");
  $("#time_report").value="0.75";$("#timingForm").oninput();assert(!$("#timeSave").disabled);
  await $("#timingForm").onsubmit({preventDefault(){}});await wait();
  assert.deepEqual(configWrites.at(-1).changes,{timings:{report:750}});
  $("#timeDefaults").click();await $("#timingForm").onsubmit({preventDefault(){}});await wait();
  assert.deepEqual(configWrites.at(-1).changes,{timings:{report:1500}});
  console.log("OK timing controls, units, validation, PATCH and reset");
  win.goTab("pulpit");await wait();$("#p_keepScreen").click();await wait();
  assert.deepEqual(configWrites.at(-1).changes,{keepScreenOn:true});
  win.goTab("urzadzenia");await wait();
  if(!$('#branch-urzadzenia [data-dev="a"]'))$('[aria-controls="branch-urzadzenia"]').click();
  $('#branch-urzadzenia [data-dev="a"]').click();await wait();
  assert($("#e_keepScreen").checked);$("#e_keepScreen").click();await wait();
  assert.deepEqual(configWrites.at(-1).changes,{keepScreenOn:false});
  win.goTab("pulpit");await wait();assert(!$("#p_keepScreen").checked);
  assert.deepEqual(errors,[]);console.log("OK cluster stop, unchanged default, sharing tab, shared keep-awake PATCH");return;
 }
 if(process.argv.includes("--transfer")){
  await wait();win.goTab("modele");await wait();
  $("#diskPath").value="/źródło";$("#diskScan").click();await wait();
  const button=[...doc.querySelectorAll("#diskFound button")].find(b=>/Importuj/.test(b.textContent));
  assert(button);button.click();
  for(let i=0;i<15&&!$("#diskStatus").textContent.includes("51%");i++)await wait();
  assert($("#diskStatus").textContent.includes("51%"));assert($("#diskScan").disabled);
  assert.equal($("#diskProgress").value,51);win.releaseImport();await wait();
  assert($("#diskStatus").textContent.includes("/模型/próba.bin"));assert(!$("#diskScan").disabled);
  assert($("#diskProgress").hidden);assert.deepEqual(errors,[]);
  console.log("OK import, verification progress, lockout, Unicode destination");return;
 }
 if(process.argv.includes("--tools")){
   await wait();win.goTab("narzedzia");await wait();
   assert(!$("#tnZip").disabled);
   $("#tnNode").value="b";$("#tnNode").dispatchEvent(new win.Event("change"));assert($("#tnZip").disabled);
   $("#tnNode").value="a";$("#tnNode").dispatchEvent(new win.Event("change"));await wait();
   const nativeClick=win.HTMLInputElement.prototype.click;
   win.HTMLInputElement.prototype.click=function(){
     if(this.type!=="file")return nativeClick.call(this);
     Object.defineProperty(this,"files",{value:[{size:38,name:"tool.zip",text:async()=>'\uFEFF{"name":"from-json","command":"ffmpeg"}'}]});
     this.onchange();
   };
   $("#tnJson").click();await wait();assert.equal($("#teName").value,"from-json");
   assert.equal($("#teCmd").value,"ffmpeg");assert($("#teWrite"));win.closeModal();
   assert.throws(()=>win.toolJSON('{"command":"ok","name":"x","minRamMb":"<script>"}'));
   $('#toolT [onclick^="toolExportZIP"]').click();
   assert($("#tpSave").disabled);$("#tpScan").click();await wait();assert(!$("#tpSave").disabled);
   assert($("#tpPreview").textContent.includes("demo.py"));$("#tpDest").value="C:/Zapis";$("#tpSave").click();await wait();
   assert(!$("#tpDest"));events.length=0;$("#tnZip").click();await wait();
   assert($("#tpInstall").disabled);$("#tpCancel").click();assert.equal(events.filter(x=>x==="/api/tool-package").length,2);
   $("#tnZip").click();await wait();$("#tpName").value="copy";$("#tpName").dispatchEvent(new win.Event("input"));
   assert(!$("#tpInstall").disabled);$("#tpInstall").click();await wait();
   assert(!$("#tpName"));assert.equal(events.filter(x=>x==="/api/tool-package").length,4);
   assert.deepEqual(errors,[]);console.log("OK JSON disk import, local-only ZIP, preview, export, cancel, rename, install");return;
 }
 await wait();assert($("#nav [data-t=urzadzenia]"),$("#main").textContent.slice(0,150));
 $('[aria-controls="branch-urzadzenia"]').click();
 for(const id of ["b","a","b"]){
   events.length=0;$('#branch-urzadzenia [data-dev="'+id+'"]').click();await wait();
   assert.deepEqual(events.filter(x=>x.startsWith("/api/node/")&&x.endsWith("config")),["/api/node/"+id+"/local/config"]);
   assert.equal($("#e_name").value,data.state.nodes[id].name);
 }
 assert.match($("#devCPU").textContent,/CPU SWARM · 26.3%/);
 data.reports.b.metrics={cores:6,cpuScope:"core",cpuPercent:0.1};await win.refresh();
 assert.match($("#devCPU").textContent,/CPU SWARM Core · 0.1%/);
 assert.equal($("#devCPU").textContent,$("#devList [data-row=b] [data-cpu]").textContent);
 console.log("OK sidebar A/B, one config request per selection, live CPU scope");
 $('[data-row=b] [data-action=logs]').click();await wait();
 assert($("#dlCreate"));$("#dlCreate").click();await wait();assert.equal($("#dl_pre").textContent,"ok");win.closeModal();
 delete data.reports.b;await win.refresh();$('[data-action=forget]').click();$("#removeCancel").click();await wait();
 assert(!events.includes("/api/nodes/b"));console.log("OK log and offline cancel");
 events.length=0;
 const removeJob=win.jobAct("one","delete");$("#removeCancel").click();await removeJob;assert(!events.includes("/api/jobs/one"));
 console.log("OK cancel job deletion");
 win.goTab("siec");await wait();assert($("#ntPing"));
 win.goTab("moc");$("#powerBench").click();assert($("#cpuThreads"));win.closeModal();
 win.goTab("modele");await wait();assert($("#diskScan"));assert.equal($("#diskDir").textContent,"dir");
 data.reports.a.downloads=[{id:"test",name:"Base.gguf",status:"pobieranie",done:5,total:10}];
 await win.refresh();
 assert.match($("#dlList").textContent,/50%/);
 win.goTab("pamiec");await wait();
 assert.match($("#dlList").textContent,/50%/);
 $("#lora_adapter").value="/Tune.gguf";$("#loraCheck").click();await wait();
 assert.equal($("#lora_model").value,"Base");assert($("#lora_model option[value=Wrong]").disabled);
 assert.equal($("#loraQuery").value,"Base");$("#loraSearch").click();await wait();
 assert.match($("#loraSearchResults").textContent,/example\/Base/);
 $("#diskPath").value="/";$("#diskScan").click();await wait();
 assert.equal($("#diskFound .diskModel:nth-of-type(2)").querySelectorAll("button").length,0);
 assert.equal($("#diskFound .diskModel:nth-of-type(3)").querySelectorAll("button").length,1);
 data.reports.a.downloads[0].done=8;await win.refresh();
 assert.match($("#dlList").textContent,/80%/);
 assert.equal($("#lora_adapter").value,"/Tune.gguf");
 console.log("OK LoRA metadata, incompatible model, search, scan, shared monitor");
 Object.assign(job,{rpc:["one","two"],rpcNodes:["a","b"],split:[.7,.3],runModel:"Base"});
 Object.assign(data.reports.a,{rpcUse:["one","two"],rpcSplit:[.6,.4],loadedModel:"Base",metrics:{cpuPercent:93}});
 for(let i=2;i<1000;i++){
   const id="id"+i;
   data.state.nodes[id]={...device,id,name:"Test "+i};
   data.reports[id]={...data.reports.a,metrics:{cpuPercent:i===2?-1:12,cpuScope:"swarm"},downloads:[]};
 }
 await win.refresh();win.goTab("moc");await wait();
 const cards=()=>doc.querySelectorAll("#powerClients article").length;
 assert.equal(cards(),24);assert.match($("#fleetCount").textContent,/1000/);
 assert.match($("#powerBalance").textContent,/60.0%/);assert.match($("#powerBalance").textContent,/40.0%/);
 $("#fleetNext").click();assert.match($("#fleetCount").textContent,/25–48/);
 for(const [filter,count] of [["offline",1],["high",1],["missing",1],["issues",3],["app",24]]){
   $("#fleetFilter").value=filter;$("#fleetFilter").onchange();assert.equal(cards(),count,filter);
 }
 $("#fleetQuery").value="Test 999";$("#fleetQuery").oninput();assert.equal(cards(),1);
 assert.match($("#powerClients").textContent,/CPU SWARM/);
 data.reports.a.loadedModel="Other";await win.refresh();assert.match($("#powerBalance").textContent,/70.0%/);
 assert.equal($("#fleetQuery").value,"Test 999");
 console.log("OK 1000 simulated nodes, filtering, loaded vs planned split");
 assert.deepEqual(errors,[]);console.log("OK full panel boot and navigation to network, compute, models");
})().catch(err=>{console.error(err.message,err.stack.slice(0,400),errors.slice(0,2));process.exitCode=1;}).finally(()=>win.close());
