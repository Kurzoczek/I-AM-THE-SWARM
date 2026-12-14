// Run with Node.js, playwright-core and SWARM_HEADLESS pointing to a Chromium executable.
// No model, cluster, personal profile or external connection is used.
const { chromium } = require("playwright-core");
const assert = require("node:assert/strict");
const path = require("node:path");
const root = path.resolve(__dirname, "../../core/web");
const time = new Date().toISOString();
const device = {id:"a", name:"Winda", platform:"windows", http:"127.0.0.1:7777"};
const job = {id:"one",kind:"tool",title:"Generowanie muzyki z wokalem",tool:"YuE2-Studio",
  status:"running",attempts:1,node:"a",created:time,progress:35};
const data = {
  self:"a",me:{role:"admin",name:"qa"},now:time,info:{leaderAlive:true,leaderId:"a",role:"leader"},
  state:{nodes:{a:device},settings:{clusterName:"Test"},jobs:{one:job},files:{},events:[]},
  reports:{a:{metrics:{},limits:{mode:"auto"},models:[],tools:[],platform:"windows",appVersion:"1.0",receivedAt:time}}
};
const requests=[];
async function serve(route) {
  const request=route.request(), name=new URL(request.url()).pathname.slice(1);
  if(name==="api/hello")return route.fulfill({json:{setupDone:true,local:true,key:"test",langSetting:"pl"}});
  if(name==="api/state")return route.fulfill({json:data});
  if(name==="api/local/config")return route.fulfill({json:{config:{}}});
  if(name==="v1/chat/completions"){
    requests.push({body:request.postDataJSON(),keep:request.headers()["x-swarm-continue"]});
    const chunk=content=>"data: "+JSON.stringify({choices:[{delta:{content}}]})+"\n\n";
    return route.fulfill({headers:{"X-Swarm-Job":"reply"},contentType:"text/event-stream",
      body:chunk("Test ")+chunk("odpowiedzi")+"data: [DONE]\n\n"});
  }
  if(name.startsWith("api/")||name.startsWith("v1/"))return route.fulfill({json:{}});
  if(/^(?:app\.js|workspace\.(js|css)|help\.js|i18n\.js|i18n\/[a-z]+\.json)$/.test(name))
    return route.fulfill({path:path.join(root,name)});
  return route.fulfill({path:path.join(root,"index.html"),contentType:"text/html"});
}

async function test(page){
  const errors=[];
  page.on("pageerror",err=>errors.push(err.message));
  page.setDefaultTimeout(7500);
  await page.route("**/*",serve);
  await page.addInitScript(()=>{
    if(sessionStorage.seeded)return;
    sessionStorage.seeded="1";
    localStorage.setItem("chat",JSON.stringify(Array.from({length:36},(_,i)=>({
      role:i%2?"assistant":"user",content:"Wiadomość "+i+" — fragment historii. ".repeat(8),compressed:i<14
    }))));
  });
  const go=async k=>{
    if(!await page.isVisible("#nav"))await page.click("#railGrip");
    await page.click('[data-t="'+k+'"]');
  };
  const top=()=>page.locator("#chatlog").evaluate(el=>el.scrollTop);
  await page.goto("http://localhost:7899/czat");
  await page.waitForSelector("#chatIn");
  assert.equal(await page.locator(".msg").count(),36);
  await page.click(".squeezed summary");
  await page.evaluate(()=>{
    const log=document.getElementById("chatlog");
    const initial=log.querySelector(".msg");
    log.scrollTop=log.scrollHeight;
    CHAT.push({role:"assistant",content:"…",pending:true,jobId:"existing"});
    drawChat();
    if(initial!==log.querySelector(".msg")||!log.querySelector(".squeezed").open||
      log.scrollHeight-log.scrollTop-log.clientHeight>2)throw Error("History was rebuilt or moved");
  });
  await page.evaluate(()=>document.querySelector("#chatlog").scrollTop=147);
  await page.waitForSelector("#chatToBottom:visible");
  await page.evaluate(async()=>{
    CHAT.at(-1).content+="fragment ".repeat(200);
    streamPaint(CHAT.at(-1));
    await Desk.put(Desk.current);
  });
  assert.equal(await top(),147);
  data.state.jobs.existing={...job,id:"existing",kind:"chat",partial:"Fragment ".repeat(200)};
  await page.reload();
  await page.waitForSelector("#stopBtn:visible");
  assert.equal(await top(),147);
  Object.assign(data.state.jobs.existing,{status:"done",result:"Odzyskano ".repeat(140)});
  await page.evaluate(()=>refresh());
  await page.waitForSelector("#stopBtn",{state:"hidden"});
  await page.getByText(/Odzyskano/).first().waitFor();
  assert.equal(await top(),147);
  assert.equal(requests.length,0);
  await page.click("#chatToBottom");
  assert(await top()>147);
  console.log("OK migration, expanded history, scroll restoration and recovery without resubmitting");
  await page.click("#branch-czat [data-do=add]");
  await page.fill("#pt","Test projektu");
  await page.fill("#pr","Reguła testowa");
  await page.click("#projectForm .b");
  await page.click("[data-start=dokumenty]");
  await page.fill("#chatIn","Wiadomość testowa");
  await page.click("#sendBtn");
  await page.click(".editorBtn");
  assert.equal(requests[0].keep,"1");
  assert(requests[0].body.messages.some(m=>m.content.includes("Reguła testowa")));
  assert.equal(await page.inputValue("#workBody"),"Test odpowiedzi");
  await page.fill("#workBody","Wersja 2");
  await page.click("#saveWork");
  assert.equal(await page.locator("#pastWork option").count(),2);
  await page.click("#projectLink");
  await page.click("[data-start=muzyka]");
  assert.equal(await page.evaluate(()=>Desk.current.mode),"music");
  await page.click(".workEditor summary");
  await page.fill("#workStyle","Blues");
  await page.fill("#workBody","Nocny tramwaj");
  await page.click("#attachWork");
  assert.match(await page.inputValue("#chatIn"),/Blues/);
  await go("obrazy");
  assert.equal(await page.evaluate(()=>Desk.current.mode),"image");
  await go("zadania");
  await page.setViewportSize({width:360,height:780});
  await page.waitForSelector("#nav",{state:"hidden"});
  const row=await page.locator("#jobsT tr[data-row=one]").elementHandle();
  assert(await row.evaluate(el=>el.cells[0].clientWidth>225&&document.documentElement.scrollWidth<=innerWidth));
  job.progress=72;
  await page.evaluate(()=>refresh());
  await page.waitForFunction(()=>document.querySelector("#jobsT").textContent.includes("72%"));
  assert(await row.evaluate(el=>el.isConnected&&el.textContent.includes("72%")));
  await go("czat");
  assert(!await page.isVisible("#nav"));
  await page.setViewportSize({width:1250,height:910});
  await page.waitForSelector("#nav");
  await go("dokumenty");
  await page.reload();
  await page.waitForSelector("#chatIn");
  assert.equal(await page.inputValue("#workBody"),"Wersja 2");
  await page.click("#projectLink");
  page.once("dialog",d=>d.accept());
  await page.click("#removeProject");
  await page.waitForFunction(()=>document.querySelector("#projectLink").textContent==="Bez projektu");
  assert.equal(await page.inputValue("#workBody"),"Wersja 2");
  console.log("OK projects, modes, documents, mobile layout and incremental task progress");
  for(const name of ["pulpit","zadania","pliki","uslugi","urzadzenia","zdarzenia","pamiec","siec","czat"])await go(name);
  await page.selectOption("#langSel","en");
  await page.waitForFunction(()=>document.documentElement.lang==="en" && document.querySelector("#workTitle"));
  assert.match(await page.innerText("#nav"),/projects/i);
  assert.match(await page.innerText("#workTitle"),/Wiadomość/);
  await page.click("#railGrip");
  assert(!await page.isVisible("#nav"));
  await page.click("#railGrip");
  assert(await page.isVisible("#nav"));
  assert.deepEqual(errors,[]);
  console.log("OK navigation, language, sidebar");
}
(async()=>{
  const browser=await chromium.launch({executablePath:process.env.SWARM_HEADLESS});
  try {await test(await browser.newPage({viewport:{width:1250,height:910},locale:"pl-PL"}));}
  finally {await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
