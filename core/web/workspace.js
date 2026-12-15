"use strict";

// Reconcile live regions against their previous *source*, not translated DOM.
// Keep form state, selection, expanded details, loaded media and row identity.
const viewSources = new WeakMap();
function patchRegion(el, html) {
  if (!el || HTML_SRC.get(el) === html) return false;
  const next = el.cloneNode(false);
  next.innerHTML = html;
  const prev = HTML_SRC.has(el) && viewSources.get(el);
  if (!prev) el.replaceChildren(...[...next.childNodes].map(n => n.cloneNode(true)));
  else patchChildren(el, prev, next);
  viewSources.set(el, next);
  HTML_SRC.set(el, html);
  return true;
}
function patchChildren(host, before, after) {
  const identity = n => n.nodeType === 1 && (n.dataset.row || n.id);
  const old = [...before.childNodes].map((src,i) => ({src, node:host.childNodes[i]}));
  const keyed = new Map(old.filter(x=>identity(x.src)).map(x=>[identity(x.src), x]));
  let i=0;
  for (const src of after.childNodes) {
    const key = identity(src), prior = key ? keyed.get(key) : old[i];
    let node = prior?.node, ref = host.childNodes[i++];
    if (!node || node.nodeName !== src.nodeName || identity(prior.src)!==key ||
        node.nodeName!==prior.src.nodeName || (!key && node!==ref)) {
      host.insertBefore(src.cloneNode(true), ref || null);
      if (ref && !key && !identity(ref)) ref.remove();
      continue;
    }
    if (node!==ref) host.insertBefore(node,ref || null);
    if (prior.src.isEqualNode(src)) continue;
    if (node.nodeType===3) {
      if (src.data.startsWith(node.data)) node.appendData(src.data.slice(node.length));
      else node.data=src.data;
      continue;
    }
    if (node.nodeType!==1) continue;
    for(const a of prior.src.attributes) {
      if(!src.hasAttribute(a.name) && !(node.tagName==="DETAILS" && a.name==="open")) node.removeAttribute(a.name);
    }
    for(const a of src.attributes) {
      if(prior.src.getAttribute(a.name)!==a.value && !(node.tagName==="DETAILS" && a.name==="open")) node.setAttribute(a.name,a.value);
    }
    patchChildren(node, prior.src, src);
  }
  while(host.childNodes.length>i) host.lastChild.remove();
}

// Only this tab's scroll preferences belong in sessionStorage.
const sessionUI = {
  read(k,d){ try {return JSON.parse(sessionStorage.getItem("sw:"+k)) ?? d;} catch {return d;} },
  save(k,v){ try {sessionStorage.setItem("sw:"+k,JSON.stringify(v));} catch {} }
};
const chatNodes = new WeakMap(), scrollState = new WeakMap();
let logObserver;
function initLog() {
  const log=$("#chatlog"), key="scroll:"+Desk.current.id;
  const state={key,follow:true,top:0,width:0,height:0};
  scrollState.set(log,state);
  log.addEventListener("scroll",()=>{
    if(!log.isConnected || !log.clientHeight || state.width!==log.clientWidth || state.height!==log.clientHeight) return;
    state.follow=log.scrollHeight-log.scrollTop-log.clientHeight<8;
    state.top=log.scrollTop;
    chatNewBelow(!state.follow);
    sessionUI.save(key,{follow:state.follow,top:state.top});
  },{passive:true});
  $("#chatToBottom").onclick=()=>{state.follow=true; alignLog(log);};
  logObserver?.disconnect();
  logObserver=new ResizeObserver(()=>{if(log.isConnected)alignLog(log);});
  logObserver.observe(log);
  log.addEventListener("load",()=>{if(state.follow)alignLog(log);},true);
  log.addEventListener("toggle",e=>{
    if(!e.target.dataset.k || !e.target.isConnected)return;
    sessionUI.save(key+":"+e.target.dataset.k,e.target.open);
  },true);
}
function alignLog(log) {
  const st=scrollState.get(log);
  if(!st || !log.clientHeight)return;
  st.width=log.clientWidth;st.height=log.clientHeight;
  log.scrollTop=st.follow?log.scrollHeight:st.top;
  st.top=log.scrollTop;
  chatNewBelow(!st.follow && log.scrollHeight-st.top-st.height>8);
  sessionUI.save(st.key,{follow:st.follow,top:st.top});
}
function paintMessage(m) {
  let el=chatNodes.get(m);
  if(!el){el=document.createElement("div");el.className="chat-entry";chatNodes.set(m,el);}
  const save=Desk.project() && m.role==="assistant" && m.content && !m.pending && !m.err;
  const toEditor=Desk.current.kind==="dokumenty"&&m.role==="assistant"&&m.content&&!m.pending&&!m.err;
  const action=save?'<button class="b2 sourceBtn">Zapisz w projekcie</button>':"";
  const edit=toEditor?'<button class="b2 editorBtn">Zapisz odpowiedź</button>':"";
  if(patchRegion(el,chatMsgHTML(m)+action+edit)){
    if(save)el.querySelector(".sourceBtn").onclick=()=>Desk.note(splitThink(m)[0]);
    if(toEditor)el.querySelector(".editorBtn").onclick=()=>{
      const box=$("#workBody");if(!box)return;
      if(box.value.trim())$("#saveWork").click();
      box.value=splitThink(m)[0];box.dispatchEvent(new Event("input",{bubbles:true}));
      $("#saveWork").click();$(".workEditor").open=true;box.focus();
    };
  }
  return el;
}
function drawChat(force=false) {
  const log=$("#chatlog"); if(!log)return;
  const st=scrollState.get(log); if(!st)return;
  if(!st.started){Object.assign(st,sessionUI.read(st.key,{follow:true,top:0}));st.started=true;}
  else if(force)st.follow=true;
  else if(log.clientHeight && st.width===log.clientWidth && st.height===log.clientHeight && log.scrollTop!==st.top){
    st.top=log.scrollTop;
    st.follow=log.scrollHeight-log.scrollTop-log.clientHeight<8;
  }
  const list=[];
  for(let i=0;i<CHAT.length;){
    const first=CHAT[i];
    if(!first.compressed){list.push(paintMessage(first));i++;continue;}
    const start=i;
    while(i<CHAT.length && CHAT[i].compressed)i++;
    const key="sq-"+(first.at||start);
    let group=log.querySelector('details[data-k="'+key+'"]');
    if(!group){
      group=document.createElement("details");group.className="squeezed";group.dataset.k=key;
      group.open=sessionUI.read(st.key+":"+key,false);
      group.append(document.createElement("summary"));
    }
    const batch=CHAT.slice(start,i);
    setHTML(group.firstChild,`Skompresowane wiadomości (${batch.filter(m=>m.role!=="summary").length})`);
    orderChildren(group,[group.firstChild,...batch.map(paintMessage)]);
    list.push(group);
  }
  if(!list.length){
    const hint=document.createElement("p");hint.className="muted";hint.textContent="Napisz wiadomość…";list.push(hint);
  }
  orderChildren(log,list);
  for(const d of log.querySelectorAll("details[data-k]")) {
    if(!d.dataset.initialized){d.dataset.initialized="1";d.open=sessionUI.read(st.key+":"+d.dataset.k,d.open);}
  }
  alignLog(log);
}
function orderChildren(parent,children) {
  children.forEach((el,i)=>{if(parent.children[i]!==el)parent.insertBefore(el,parent.children[i]||null);});
  while(parent.children.length>children.length)parent.lastElementChild.remove();
}
const queuedPaint = new Set();
function streamPaint(message) {
  if(queuedPaint.has(message))return;
  queuedPaint.add(message);
  requestAnimationFrame(()=>{
    queuedPaint.delete(message);
    const log=$("#chatlog"), row=chatNodes.get(message);
    if(!log || !row || !log.contains(row))return;
    paintMessage(message);
    if(scrollState.get(log)?.follow)alignLog(log);else chatNewBelow(true);
  });
}
// Local workspaces use the existing chat database. A thread is written only on
// change; changing the active tab must not overwrite other conversations.
const Desk = {
  kinds:{czat:"chat",obrazy:"image",dokumenty:"text",muzyka:"music"},
  labels:{czat:"Czat",obrazy:"Obrazy",dokumenty:"Dokumenty",muzyka:"Muzyka"},
  creation:{czat:"Nowy czat",obrazy:"Nowy obraz",dokumenty:"Nowy dokument",muzyka:"Nowy utwór"},
  threads:[], projects:[], current:null, uploads:new Map(), expanded:new Set(),
  async load(){
    if(!can("user"))return;
    this.scope="work:"+JSON.stringify([S.self,S.me.name||""])+":";
    try{
      const db=await chatDB.open();
      const values=await new Promise((ok,no)=>{
        const req=db.transaction("kv").objectStore("kv").getAll(IDBKeyRange.bound(this.scope,this.scope+"\uffff"));
        req.onsuccess=()=>ok(req.result);req.onerror=()=>no(req.error);
      });
      for(const v of values)(v.messages?this.threads:this.projects).push(v);
      // The former single chat was shared by this browser. Import it only
      // once, keeping the legacy copy until the new transaction succeeds.
      if(!this.threads.length && !await chatDB.get("work-migrated")){
        const old=await chatDB.get("chat") || store.get("chat",[]);
        if(Array.isArray(old)&&old.length){
          const thread=this.create("czat","",old);
          await chatDB.set(this.scope+thread.id,thread);
          await chatDB.set("work-migrated",true);
        }
      }
    }catch{this.warn();}
    for(const w of this.threads){
      for(const m of w.messages)if(m.pending && !m.jobId){
        delete m.pending;m.meta="⚠ Przerwano połączenie";m.err=!m.content;
      }
    }
    this.expanded=new Set(sessionUI.read("expanded",[]));
  },
  warn(){if(!this.warned){this.warned=true;toast("Nie udało się zapisać historii lokalnie.",8000);}},
  put(obj){
    if(!obj || !this.scope)return;
    return chatDB.set(this.scope+obj.id,obj).catch(()=>this.warn());
  },
  create(kind,project="",messages=[]){
    const w={id:newId(),kind,project,messages,mode:this.kinds[kind],updated:Date.now(),draft:"",title:""};
    this.threads.unshift(w);return w;
  },
  title(w){return w.title||w.messages.find(m=>m.role==="user")?.content?.trim().slice(0,64)||w.body?.trim().slice(0,64)||t(this.creation[w.kind]);},
  project(w=this.current){return this.projects.find(p=>p.id===w?.project);},
  context(w){
    const p=this.project(w);if(!p)return "";
    return [p.rules,...p.sources.map(s=>s.title+"\n"+s.text)].filter(Boolean).join("\n\n").slice(0,24000);
  },
  sorted(kind){return this.threads.filter(w=>w.kind===kind).sort((a,b)=>Number(!!b.pin)-Number(!!a.pin)||b.updated-a.updated);},
  select(kind,id){
    if(!Object.hasOwn(this.kinds,kind))return;
    const chosen=this.threads.find(w=>w.kind===kind&&w.id===(id||sessionUI.read("current:"+kind,""))) || this.sorted(kind)[0] || this.create(kind);
    if(this.current){
      if(CHAT_FILES.length)this.uploads.set(this.current.id,CHAT_FILES);else this.uploads.delete(this.current.id);
    }
    this.current=chosen;CHAT=chosen.messages;
    CHAT_FILES=this.uploads.get(chosen.id)||[];
    sessionUI.save("current:"+kind,chosen.id);
    this.expanded.add(kind);
  },
  open(w){
    closeModal();sessionUI.save("current:"+w.kind,w.id);goTab(w.kind);
  },
  start(kind,pid=""){
    const w=this.create(kind,pid);this.put(w);this.open(w);$("#chatIn")?.focus({preventScroll:true});
  },
  save(w=this.current){
    if(!w)return;
    w.updated=Date.now();this.put(w);this.branch(w.kind);
    if(w===this.current && $("#workTitle"))$("#workTitle").textContent=this.title(w);
  },
  activeJob:null,
  recover(){
    for(const w of this.threads){
      const m=w.messages.at(-1);
      if(!m?.pending || !m.jobId || this.activeJob===m)continue;
      const j=S.state.jobs[m.jobId];
      if(!j){
        this.misses??=new WeakMap();
        const n=(this.misses.get(m)||0)+1;this.misses.set(m,n);
        if(n<10)continue;
        m.meta="⚠ Brak zadania w roju";m.err=!m.content;delete m.pending;
      }else{
        const done=j.status==="done",finished=done||["failed","cancelled"].includes(j.status);
        const body=(done?j.result:j.partial)||m.content;
        const meta=done?(j.runModel||j.model||"Gotowe"):finished?"⚠ "+(j.error||statusPL[j.status]):statusPL[j.status];
        if(!finished && m.content===body && m.meta===meta && m.think===j.thinking)continue;
        Object.assign(m,{content:body,think:j.thinking,meta,ctx:j.ctx,tokens:j.tokens});
        if(finished){delete m.pending;m.err=!done&&!body;}
      }
      if(!m.pending)this.save(w);
      if(w===this.current&&$("#chatlog")){streamPaint(m);this.controls();}
    }
  },
  controls(){
    if(!$("#sendBtn"))return;
    const pending=this.current.messages.at(-1)?.pending;
    const mine=chatBusy&&this.sending===this.current;
    $("#sendBtn").disabled=chatBusy||!!pending;
    $("#stopBtn").classList.toggle("hidden",!mine&&!pending);
    $("#chatAttachBtn").disabled=mine;
    $("#clearBtn").disabled=mine||!!pending;
    $("#squeezeBtn").disabled=chatBusy||!!pending;
  },
  stop(){
    const m=this.current.messages.at(-1);
    if(this.sending===this.current)chatAbort?.abort();
    if(m?.pending&&m.jobId)jobAct(m.jobId,"cancel");
  },
  toolbar(){
    const w=this.current, p=this.project();
    return `<div class="workbar"><div class="workname"><b id="workTitle" data-notr>${esc(this.title(w))}</b>
      <button class="projectLink" id="projectLink" data-notr>${p?esc(p.icon+" "+p.title):esc(t("Bez projektu"))}</button></div>
      <button class="b2" id="workOptions" aria-label="Opcje pracy">•••</button>
      <button class="b2" id="workHistory">Historia</button>
      <button class="b" id="workNew">+ ${this.creation[w.kind]}</button></div>`;
  },
  editor(w){
    if(w.kind==="czat")return;
    const label={obrazy:"Opis obrazu",dokumenty:"Treść dokumentu",muzyka:"Tekst piosenki"}[w.kind];
    const box=document.createElement("details");
    box.className="workEditor";
    box.innerHTML='<summary>'+t(label)+'</summary>'+
      (w.kind==="muzyka"?'<label>Styl i brzmienie<input id="workStyle" maxlength="500"></label>':"")+
      (w.kind==="obrazy"?'<label>Proporcje<select id="workRatio"><option>1:1</option><option>16:9</option><option>9:16</option><option>3:2</option><option>2:3</option></select></label>':"")+
      '<textarea id="workBody" rows="7"></textarea><div class="workbar">'+
      '<button class="b" id="attachWork">Dołącz do wiadomości</button>'+
      '<button class="b2" id="saveWork">Zapisz wersję</button>'+
      '<button class="b2" id="saveText">Pobierz TXT</button></div>'+
      '<div class="workbar"><label>Wersje<select id="pastWork"></select></label><button class="b2" id="restoreWork">Przywróć wersję</button></div>';
    $(".chatSettings").after(box);
    const body=$("#workBody"),style=$("#workStyle"),ratio=$("#workRatio"),past=$("#pastWork");
    body.setAttribute("aria-label",t(label));
    const fill=v=>{
      body.value=v.body||"";
      if(style)style.value=v.style||"";
      if(ratio)ratio.value=v.ratio||"1:1";
    };
    fill(w);
    const snapshot=()=>({body:body.value,style:style?.value,ratio:ratio?.value});
    const versions=()=>{
      past.replaceChildren();
      (w.versions||[]).forEach((v,i)=>past.add(new Option(fmtT(v.at),String(i))));
      $("#restoreWork").disabled=!past.length;
    };
    versions();
    box.oninput=e=>{
      if(e.target===past)return;
      Object.assign(w,snapshot());this.draft(w);
    };
    $("#saveWork").onclick=()=>{
      if(!body.value.trim())return body.focus();
      w.versions??=[];w.versions.unshift({...snapshot(),at:Date.now()});
      this.save(w);versions();
    };
    $("#restoreWork").onclick=()=>{
      const v=w.versions[Number(past.value)];
      if(!v||!confirm("Przywrócić wersję?"))return;
      fill(v);Object.assign(w,snapshot());this.save(w);
    };
    $("#saveText").onclick=()=>{
      const a=document.createElement("a");
      a.download=this.title(w).replace(/[\\/:*?"<>|]/g,"-")+".txt";
      a.href=URL.createObjectURL(new Blob([body.value],{type:"text/plain;charset=utf-8"}));
      a.click();setTimeout(()=>URL.revokeObjectURL(a.href),3000);
    };
    $("#attachWork").onclick=()=>{
      const input=$("#chatIn");
      input.value=[input.value,style?.value,ratio?.value,body.value].filter(Boolean).join("\n\n");
      input.dispatchEvent(new Event("input"));box.open=false;input.focus();
    };
  },
  timers:new WeakMap(),
  draft(w){
    clearTimeout(this.timers.get(w));
    this.timers.set(w,setTimeout(()=>{this.timers.delete(w);this.put(w);},250));
  },
  bind(){
    const w=this.current;
    $("#workNew").onclick=()=>this.start(w.kind,w.project);
    $("#workHistory").onclick=()=>this.history(w.kind);
    $("#workOptions").onclick=()=>this.editWork(w);
    $("#projectLink").onclick=()=>this.project()?this.hub(this.project(),w.kind):this.editWork(w);
    $("#chatIn").value=w.draft||"";
    $("#chatIn").oninput=e=>{
      w.draft=e.target.value;this.draft(w);
    };
    this.editor(w);this.controls();
  },
  branch(kind){
    const el=document.getElementById("branch-"+kind);if(!el)return;
    const open=this.expanded.has(kind);
    el.hidden=!open;el.previousElementSibling.querySelector("button").setAttribute("aria-expanded",String(open));
    if(!open)return;
    let html="";
    if(this.kinds[kind]){
      const recent=this.sorted(kind).slice(0,6);
      html=`<button data-do="new">＋ ${this.creation[kind]}</button>
        <div class="navLabel">Projekty</div><button data-do="add">＋ Nowy projekt</button>`+
        [...this.projects].sort((a,b)=>Number(!!b.pin)-Number(!!a.pin)).map(p=>`<button data-notr data-project="${p.id}" style="--ink:${p.color}">${p.pin?"★ ":""}${esc(p.icon+" "+p.title)}</button>`).join("")+
        `<div class="navLabel">Ostatnie</div>`+recent.map(w=>`<button data-notr data-thread="${w.id}" class="${w===this.current&&kind===TAB?"selected":""}">${w.pin?"★ ":""}${esc(this.title(w))}</button>`).join("")+
        '<button data-do="history">Cała historia</button>';
    }else if(kind==="urzadzenia"&&can("operator"))html=nodes().map(n=>`<button data-notr data-dev="${esc(n.id)}" class="${DEV_OPEN===n.id?"selected":""}">${esc(n.name)}</button>`).join("")+'<button data-do="device">＋ Dodaj urządzenie</button>';
    else if(kind==="uslugi")html='<button data-go="routBox">Rutyny AI</button><button data-do="routine">＋ Nowa rutyna</button>';
    else html='<button data-go="toolT">Narzędzia w roju</button><button data-go="tnNode">Dodaj narzędzia</button><button data-go="progBox">Programy</button>';
    setHTML(el,html);
  },
  nav(tabs,me){
    const group={pulpit:"Praca",modele:"Zasoby AI roju",uslugi:"Rój",urzadzenia:can("operator")?"":"Rój",pomoc:"Wsparcie"};
    const fold=[...Object.keys(this.kinds),"narzedzia","uslugi",...(can("operator")?["urzadzenia"]:[])];
    const list=$("#nav"), y=list.scrollTop;
    list.innerHTML=tabs.map(([k,label])=>(group[k]?`<div class="navLabel">${group[k]}</div>`:"")+
      `<div class="navRow"><a class="tab ${k===TAB?"on":""}" data-t="${k}" href="${tabURL(k)}">${label}</a>`+
      (fold.includes(k)?`<button aria-controls="branch-${k}" aria-label="${esc(t(label))}">›</button></div><div class="branch" id="branch-${k}" data-kind="${k}" hidden></div>`:"</div>")).join("");
    $("#profile").innerHTML=me+langPicker();
    list.querySelectorAll(".branch").forEach(el=>this.branch(el.dataset.kind));
    list.scrollTop=y;
    list.onclick=e=>{
      const b=e.target.closest("button");if(!b)return;
      if(b.hasAttribute("aria-controls")){
        const k=b.parentElement.nextElementSibling.dataset.kind;
        if(this.expanded.has(k))this.expanded.delete(k);else this.expanded.add(k);
        sessionUI.save("expanded",[...this.expanded]);this.branch(k);return;
      }
      const k=b.closest(".branch").dataset.kind, d=b.dataset;
      Rail.closeMobile();
      if(d.thread)this.open(this.threads.find(w=>w.id===d.thread));
      else if(d.project)this.hub(this.projects.find(p=>p.id===d.project),k);
      else if(d.do==="add")this.projectForm(k);
      else if(d.do==="new")this.start(k);
      else if(d.do==="history")this.history(k);
      else if(d.go)goTab(k,d.go);
      else {if(d.dev)DEV_OPEN=d.dev;goTab(k);if(d.do==="device")addDevice();if(d.do==="routine")routEdit("");}
    };
    Rail.init();
  },
  dialog(title,content){
    modal(`<div class="workbar"><h3 data-notr>${esc(title)}</h3><button class="b2" onclick="closeModal()" aria-label="Zamknij">×</button></div><div class="deskDialog">${content}</div>`);
  },
  history(kind,p=null,bring=false){
    const choices=this.threads.filter(w=>p?(bring?w.project!==p.id:w.project===p.id):kind===w.kind)
      .sort((a,b)=>Number(!!b.pin)-Number(!!a.pin)||b.updated-a.updated);
    const host=$("#workList");
    if(!host){
      this.dialog(t("Historia")+" · "+t(this.labels[kind]),'<div id="workList"></div>');
    }
    $("#workList").innerHTML=`<input type="search" id="workFind" placeholder="Szukaj w historii…"><div id="workResults"></div>`;
    const render=()=>{
      const term=$("#workFind").value.toLocaleLowerCase();
      $("#workResults").innerHTML=choices.map((w,i)=>{
        const tag=this.project(w)?.title||t("Bez projektu");
        if(term && ![this.title(w),tag,w.draft,w.body,w.style,...w.messages.map(m=>m.content)].some(x=>x?.toLocaleLowerCase().includes(term)))return "";
        return `<div class="workbar"><button class="workItem b2" data-i="${i}" data-notr>${w.pin?"★ ":""}${esc(this.title(w))}<small>${esc(t(this.labels[w.kind])+" · "+tag+" · "+fmtT(w.updated))}</small></button>
          <button class="b2" data-edit="${i}" aria-label="Opcje pracy">•••</button></div>`;
      }).join("")||'<p class="muted">Brak wyników</p>';
    };
    $("#workFind").oninput=render;render();
    $("#workResults").onclick=e=>{
      const b=e.target.closest("button");if(!b)return;
      if(b.dataset.edit!==undefined)return this.editWork(choices[b.dataset.edit]);
      const w=choices[b.dataset.i];
      if(bring){w.project=p.id;this.save(w);this.hub(p,kind);}
      else this.open(w);
    };
  },
  editWork(w){
    this.dialog(t("Opcje pracy"),`<form id="workForm"><label>Nazwa<input id="wt" maxlength="120" value="${esc(this.title(w))}" required></label>
      <label>Projekt<select id="wp"><option value="">Bez projektu</option>${this.projects.map(p=>`<option data-notr value="${p.id}" ${w.project===p.id?"selected":""}>${esc(p.title)}</option>`).join("")}</select></label>
      <label class="check"><input type="checkbox" id="wpin" ${w.pin?"checked":""}> Przypnij</label>
      <div class="workbar"><button class="b">Zapisz</button><button type="button" class="b2" id="wnew">Nowy projekt</button></div></form>`);
    $("#wnew").onclick=()=>this.projectForm(w.kind,null,w);
    $("#workForm").onsubmit=e=>{
      e.preventDefault();w.title=$("#wt").value.trim();w.project=$("#wp").value;w.pin=$("#wpin").checked;
      this.save(w);closeModal();if(w===this.current&&this.kinds[TAB])this.open(w);
    };
  },
  projectForm(kind,p=null,move=null){
    this.dialog(t(p?"Ustawienia projektu":"Nowy projekt"),`<form id="projectForm">
      <label>Nazwa<input required maxlength="80" id="pt" value="${esc(p?.title||"")}"></label>
      <div class="workbar"><label>Ikona<select id="pi">${["◇","♫","✎","◈","☀","★"].map(s=>`<option ${p?.icon===s?"selected":""}>${s}</option>`).join("")}</select></label>
      <label>Kolor<input type="color" id="pc" value="${p?.color||"#d19aff"}"></label></div>
      <label>Instrukcje projektu<textarea id="pr" maxlength="6000">${esc(p?.rules||"")}</textarea></label>
      <label class="check"><input id="piso" type="checkbox" ${p?.isolated===false?"":"checked"}> Tylko projekt (bez pamięci roju)</label>
      <label class="check"><input id="ppin" type="checkbox" ${p?.pin?"checked":""}> Przypnij</label>
      <button class="b">Zapisz</button></form>`);
    $("#projectForm").onsubmit=e=>{
      e.preventDefault();const title=$("#pt").value.trim();if(!title)return;
      if(!p){p={id:newId(),sources:[]};this.projects.push(p);}
      Object.assign(p,{title,icon:$("#pi").value,color:$("#pc").value,rules:$("#pr").value.trim(),isolated:$("#piso").checked,pin:$("#ppin").checked});
      this.put(p);if(move){move.project=p.id;this.save(move);}
      buildNav();if(this.kinds[TAB])render(true);this.hub(p,kind);
    };
  },
  note(text=""){
    const p=this.project();if(!p)return;
    const title=prompt(t("Nazwa"),text.slice(0,45));if(!title?.trim())return;
    if(!text)text=prompt(t("Notatka"));if(!text?.trim())return;
    this.source(p,title,text);this.hub(p,this.current.kind);
  },
  source(p,title,text){
    if(p.sources.reduce((n,x)=>n+x.text.length+x.title.length+2,0)+text.length+title.length>17500){
      toast("Limit tekstu źródeł projektu to 17 500 znaków.");return;
    }
    p.sources.push({title,text});this.put(p);
  },
  hub(p,kind){
    if(!p)return;
    this.dialog(p.icon+" "+p.title,`<div class="workbar"><button class="b2" id="editProject">Ustawienia projektu</button>
      <button class="b2 danger" id="removeProject">Usuń projekt</button></div>
      <p class="muted" data-notr>${esc(p.rules)}</p>
      <div class="workbar">${Object.keys(this.kinds).map(k=>`<button class="${k===kind?"b":"b2"}" data-start="${k}">${this.creation[k]}</button>`).join("")}</div>
      <h3>Źródła</h3><p class="small muted">Instrukcje i źródła tekstowe są dołączane do zapytań w projekcie.</p>
      ${p.sources.map((s,i)=>`<details><summary data-notr>${esc(s.title)}</summary><p data-notr style="white-space:pre-wrap">${esc(s.text)}</p><button class="b2" data-remove="${i}">Usuń</button></details>`).join("")}
      <div class="workbar"><button class="b2" id="newNote">Notatka</button><input id="projectFile" type="file" accept=".txt,.md,.csv,.json,.log"></div>
      <div class="workbar"><h3>Historia</h3><button class="b2" id="bringWork">Dodaj istniejącą pracę</button></div><div id="workList"></div>`);
    this.history(kind,p);
    $("#editProject").onclick=()=>this.projectForm(kind,p);
    $("#bringWork").onclick=()=>this.history(kind,p,true);
    $("#newNote").onclick=()=>{const title=prompt(t("Nazwa"));if(!title)return;const text=prompt(t("Notatka"));if(text){this.source(p,title,text);this.hub(p,kind);}};
    $("#projectFile").onchange=async e=>{
      const f=e.target.files[0];if(!f)return;
      if(!/\.(txt|md|csv|json|log)$/i.test(f.name)||f.size>70000)return toast("Wybierz mały plik tekstowy.");
      try{this.source(p,f.name,await f.text());this.hub(p,kind);}catch(err){toast(err.message);}
    };
    $("#removeProject").onclick=async()=>{
      if(!confirm("Usunąć projekt, instrukcje i źródła? Prace zostaną w historii."))return;
      try{
        const db=await chatDB.open(),changed=this.threads.filter(w=>w.project===p.id);
        await new Promise((ok,no)=>{
          const tx=db.transaction("kv","readwrite"),s=tx.objectStore("kv");
          for(const w of changed)s.put({...w,project:""},this.scope+w.id);
          s.delete(this.scope+p.id);tx.oncomplete=ok;tx.onabort=()=>no(tx.error);
        });
        changed.forEach(w=>w.project="");this.projects=this.projects.filter(x=>x!==p);
        closeModal();buildNav();if(this.kinds[TAB])render(true);
      }catch{this.warn();}
    };
    document.querySelectorAll("#modalRoot [data-start]").forEach(b=>b.onclick=()=>this.start(b.dataset.start,p.id));
    document.querySelectorAll("#modalRoot [data-remove]").forEach(b=>b.onclick=async()=>{
      const entry=p.sources[+b.dataset.remove];
      if(!entry)return;
      if(await confirmRemoval(entry.title,t("Usunąć źródło z projektu?"),t("Usuń"))){
        p.sources=p.sources.filter(s=>s!==entry);this.put(p);
      }
      if(!$("#modalRoot").children.length)this.hub(p,kind);
    });
  }
};
const Rail={
  init(){
    if(this.ready)return;this.ready=true;
    document.body.classList.add("has-rail");
    const nav=$("#nav"),grip=$("#railGrip"),mask=$("#railMask");
    let state,mode,drag,moved;
    const clamp=(n,min,max)=>Math.max(min,Math.min(max,n));
    const layout=()=>{
      const phone=innerWidth<=900;
      if(mode!==phone){
        mode=phone;
        state=store.get(mode?"phoneRail":"wideRail",{open:!phone,width:phone?280:245,y:.42});
        if(phone)state.open=false;
      }
      const max=Math.min(phone?380:440,innerWidth-(phone?42:620));
      const width=state.open?clamp(state.width,Math.min(max,196),max):0;
      const root=document.documentElement;
      root.style.setProperty("--rail",width+"px");
      root.style.setProperty("--inset",phone?"0px":width+"px");
      root.style.setProperty("--grip",clamp(state.y*innerHeight,100,innerHeight-60)+"px");
      nav.hidden=!state.open;mask.hidden=!phone||!state.open;grip.hidden=false;
      grip.setAttribute("aria-expanded",String(state.open));
      $("#main").inert=phone&&state.open;
    };
    const set=open=>{state.open=open;layout();store.set(mode?"phoneRail":"wideRail",state);};
    this.closeMobile=()=>{if(mode&&state.open)set(false);};
    grip.onclick=e=>{if(e.detail&&moved){moved=false;return;}set(!state.open);};
    mask.onclick=()=>set(false);
    document.addEventListener("keydown",e=>{if(e.key==="Escape")this.closeMobile();});
    grip.onpointerdown=e=>{
      if(!e.isPrimary||e.button)return;
      moved=false;grip.setPointerCapture(e.pointerId);
      drag={x:e.clientX,y:e.clientY,h:grip.offsetTop,w:nav.offsetWidth,old:{...state}};
    };
    grip.onpointermove=e=>{
      if(!drag||!e.isPrimary)return;
      const dx=e.clientX-drag.x,dy=e.clientY-drag.y;
      if(!moved&&Math.hypot(dx,dy)<6)return;
      moved=true;state.y=clamp((drag.h+dy)/innerHeight,0,1);
      if(Math.abs(dx)>8||drag.horizontal){
        drag.horizontal=true;
        const w=drag.w+dx;state.open=w>(drag.w?122:24);
        state.width=state.open?clamp(w,196,440):drag.old.width;
      }
      layout();
    };
    grip.onpointerup=()=>{if(drag){drag=null;set(state.open);}};
    grip.onpointercancel=()=>{if(drag){state=drag.old;drag=null;layout();}};
    let origin;
    nav.addEventListener("touchstart",e=>origin=e.touches[0],{passive:true});
    nav.addEventListener("touchend",e=>{
      const end=e.changedTouches[0];if(origin&&origin.clientX-end.clientX>60&&Math.abs(end.clientY-origin.clientY)<45)this.closeMobile();
      origin=null;
    },{passive:true});
    window.addEventListener("resize",layout);
    new ResizeObserver(()=>document.documentElement.style.setProperty("--head",$("header").offsetHeight+"px")).observe($("header"));
    layout();
  },
  closeMobile(){}
};


window.addEventListener("pagehide",()=>{
  for(const thread of Desk.threads)if(Desk.timers.has(thread))Desk.put(thread);
});
