"use strict";
// ================= podstawy =================
const $ = s => document.querySelector(s);
if(window.SwarmApp) document.body.classList.add("inapp");
const esc = s => String(s ?? "").replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));
const store = {
  get(k, d){ try{ const v = localStorage.getItem(k); return v === null ? d : JSON.parse(v); }catch(e){ return d; } },
  set(k, v){ try{ localStorage.setItem(k, JSON.stringify(v)); }catch(e){} }
};
let KEY = store.get("swarmKey", "");
let HELLO = null, S = null, TAB = tabFromPath() || store.get("tab", "pulpit");
// każda zakładka ma własny adres (/czat, /modele…) – można ją otworzyć w osobnej karcie albo oknie przeglądarki
function tabFromPath(){ const p=location.pathname.replace(/^\/+|\/+$/g,""); return ["pulpit","czat","obrazy","dokumenty","muzyka","zadania","pliki","modele","pamiec","narzedzia","uslugi","urzadzenia","moc","siec","api","zdarzenia","ustawienia","pomoc","samouczki","informacje"].includes(p)?p:""; }
function tabURL(t){ return "/"+t; }
window.addEventListener("popstate",()=>{ const t=tabFromPath()||"pulpit"; if(t!==TAB){ TAB=t; buildNav(); render(true); } });
const fmtB = b => { if(!b && b!==0) return "—"; const u=["B","KB","MB","GB","TB"]; let i=0; b=Number(b); while(b>=1024&&i<4){b/=1024;i++} return b.toFixed(i?1:0)+" "+u[i]; };
const fmtT = t => { const d=new Date(t); return isNaN(d)||d.getFullYear()<2000 ? "—" : d.toLocaleString("pl-PL",{hour:"2-digit",minute:"2-digit",second:"2-digit",day:"2-digit",month:"2-digit"}); };
function toast(msg, ms=3500){ const d=document.createElement("div"); d.className="toast"; d.textContent=msg; document.body.appendChild(d); setTimeout(()=>d.remove(), ms); }

// ===== podpisywanie działań / action signing =====
// Ephemeral ECDSA P-256 key, generated in RAM (private non-extractable, never stored), bound to the
// session. Every state-changing request made as a logged-in user is signed; the private key dies with
// the tab. "This device"/cluster-key requests are exempt. Server verifies against the session's key.
const SIG = {
  priv:null, forKey:null, enrolling:null,
  b64(buf){ let s=""; const u=new Uint8Array(buf); for(let i=0;i<u.length;i++) s+=String.fromCharCode(u[i]); return btoa(s); },
  usable(){ return KEY && KEY.indexOf("sess-")===0 && typeof crypto!=="undefined" && crypto.subtle; },
  async ensure(){
    if(!this.usable()) return false;
    if(this.priv && this.forKey===KEY) return true;      // key already bound for this session
    if(this.enrolling) return this.enrolling;
    this.enrolling = (async ()=>{
      try{
        const kp = await crypto.subtle.generateKey({name:"ECDSA",namedCurve:"P-256"}, false, ["sign","verify"]); // private non-extractable
        const spki = await crypto.subtle.exportKey("spki", kp.publicKey);
        await api("/api/me/signkey",{json:{pub:this.b64(spki)}, _nosign:true});
        this.priv = kp.privateKey; this.forKey = KEY;
        return true;
      }catch(e){ this.priv=null; return false; } finally { this.enrolling=null; }
    })();
    return this.enrolling;
  },
  async headers(method, path, body){
    try{
      if(!(await this.ensure())) return {};
      const ts = Math.floor(Date.now()/1000).toString();
      const nb = new Uint8Array(12); crypto.getRandomValues(nb); const nonce=this.b64(nb.buffer);
      const bh = this.b64(await crypto.subtle.digest("SHA-256", new TextEncoder().encode(body||"")));
      const msg = new TextEncoder().encode(method+"\n"+path+"\n"+bh+"\n"+ts+"\n"+nonce);
      const sig = await crypto.subtle.sign({name:"ECDSA",hash:"SHA-256"}, this.priv, msg);
      return {"X-Swarm-Sig":this.b64(sig), "X-Swarm-Ts":ts, "X-Swarm-Nonce":nonce};
    }catch(e){ return {}; }
  }
};

async function api(path, opt={}){
  const o = Object.assign({headers:{}}, opt);
  if(KEY) o.headers["Authorization"] = "Bearer "+KEY;
  if(o.json !== undefined){ o.body = JSON.stringify(o.json); o.headers["Content-Type"]="application/json"; if(!o.method) o.method="POST"; }
  const _m = (o.method||"GET").toUpperCase();
  // sign small JSON actions only (uploads/raw bodies are exempt – server verifies JSON actions)
  if(!o._nosign && o.json!==undefined && KEY && KEY.indexOf("sess-")===0 && _m!=="GET" && _m!=="HEAD"){
    Object.assign(o.headers, await SIG.headers(_m, path.split("?")[0], o.body||""));
  }
  const r = await fetch(path, o);
  if(r.status === 401 && HELLO && HELLO.setupDone){ showLogin(); throw new Error("Brak klucza"); }
  const ct = r.headers.get("content-type")||"";
  const data = ct.includes("json") ? await r.json() : await r.text();
  if(!r.ok) throw new Error((data && data.error && data.error.message) || ("HTTP "+r.status));
  return data;
}

// ================= tło =================
function applyBg(){
  const img = store.get("bgImage", ""), dark = store.get("bgDark", 0.3);
  const bg = $("#bg");
  if(img){ bg.className=""; bg.style.backgroundImage = `url(${img})`; }
  else { bg.className="hive"; bg.style.backgroundImage=""; }
  $("#shade").style.background = `rgba(8,5,12,${dark})`;
}
applyBg();

// ================= start =================
async function boot(){
  await I18N.load("");
  try{ HELLO = await api("/api/hello"); }catch(e){ $("#main").innerHTML = `<div class="banner err"><div class="dot"></div>Brak połączenia z aplikacją: ${esc(e.message)}</div>`; return; }
  if(HELLO.key){ KEY = HELLO.key; store.set("swarmKey", KEY); }
  // język wybrany w ustawieniach tego urządzenia (gdy w tej przeglądarce nie wybrano innego)
  if(!I18N.saved() && HELLO.langSetting && HELLO.langSetting!==I18N.lang) await I18N.load(HELLO.langSetting);
  if(!HELLO.setupDone){
    if(!HELLO.local){ $("#main").innerHTML = `<div class="card"><h3>Urządzenie „${esc(HELLO.name)}” nie jest jeszcze skonfigurowane</h3><p class="muted">Kreator pierwszego uruchomienia otwórz na tym urządzeniu: <b>http://127.0.0.1:${location.port||7700}</b></p></div>`; return; }
    return setupWizard();
  }
  if(!KEY) return showLogin();
  if(HELLO.local){ try{ const g=await api("/api/local/gate"); if(g.gated) return showGate(g); }catch(e){} }
  SIG.ensure(); // enrol an ephemeral signing key for this session up front (no-op for "this device"/key)
  buildNav(); refresh(); setPanelClock();
}

// ---------- urządzenie uruchomione automatycznie czeka na zgodę ----------
function showGate(g){
  $("#nav").innerHTML="";
  const draw=g=>{ $("#main").innerHTML=`<div class="card" style="max-width:620px;margin:40px auto">
    <h3>📶 To urządzenie wróciło do sieci roju „${esc(g.cluster||"")}”</h3>
    <p>Aplikacja uruchomiła się automatycznie i czeka na zgodę na dołączenie. Zgodę możesz dać tutaj albo w panelu koordynatora (lub innego urządzenia roju).</p>
    <p class="muted small">${esc(g.message||"")}</p>
    <div style="display:flex;gap:8px;margin-top:10px"><button class="b" id="gJoin">Dołącz do roju</button><button class="b2" id="gNo">Nie teraz</button></div>
    <p class="muted small" style="margin-top:12px">Zmień zachowanie: Urządzenia → ustawienia urządzenia → „Po starcie lub połączeniu z Wi‑Fi”.</p></div>`;
    $("#gJoin").onclick=async()=>{ await api("/api/local/gate",{json:{action:"join"}}); toast("Dołączanie…"); };
    $("#gNo").onclick=async()=>{ await api("/api/local/gate",{json:{action:"decline"}}); toast("Urządzenie zostaje poza rojem"); };
  };
  draw(g);
  const t=setInterval(async()=>{ try{ const n=await api("/api/local/gate"); if(!n.gated){ clearInterval(t); location.reload(); return; } if(n.message!==g.message){ g=n; draw(g); } }catch(e){} },2000);
}

// ---------- dostępność nowej wersji aplikacji (Pulpit + kropka na zakładce Ustawienia) ----------
function updAvail(){
  if(!S||!S.state||!can("operator")) return {any:false};
  const u=S.state.update||{}, st=S.state.settings||{};
  const rel=st.updateChannel==="stable"?u.stable:u.beta;
  const outd=nodes().filter(n=>{const r=rep(n.id);return r&&alive(n.id)&&r.update&&r.update.available;});
  return {any:outd.length>0 && !(S.state.updateRun||{}).active, count:outd.length, tag:rel&&rel.tag, ch:st.updateChannel==="stable"?"stabilna":"beta"};
}
function updMsg(){ const a=updAvail(); return a.any?`Dostępna nowa wersja aplikacji${a.tag?` (${a.tag}, ${a.ch})`:` (${a.ch})`}`:""; }
// kropka + dymek przy zakładce „Ustawienia”, aktualizowane na żywo
function updNavDot(){
  const a=document.querySelector('#nav a.tab[data-t="ustawienia"]'); if(!a) return;
  const msg=updMsg(); let dot=a.querySelector(".updot");
  if(msg){ if(!dot){ dot=document.createElement("span"); dot.className="updot"; a.appendChild(dot); } a.title=msg; dot.title=msg; }
  else { if(dot) dot.remove(); if(a.title) a.removeAttribute("title"); }
}

// ---------- prośby o dołączenie (widoczne na każdym panelu) ----------
function drawWakeBar(){
  const box=$("#wakeBar"); if(!box||!S) return;
  // informacja o aktualizacji nie jest już globalnym banerem – jest na Pulpicie, jako kropka przy „Ustawieniach” i per‑urządzenie w „Urządzeniach”
  const noUsers = can("admin") && S.state.users && !Object.keys(S.state.users).length && !store.get("noUsersHidden",false);
  const reqs=can("operator")?Object.values(S.state.wakeRequests||{}).filter(w=>w.status==="pending"):[];
  setHTML(box, reqs.map(w=>`<div class="banner warn" style="margin:10px 16px 0"><div class="dot"></div><div style="flex:1">📶 <b>${esc(w.name||nodeName(w.id))}</b> (${platIcon(w.platform)}) wróciło do sieci i prosi o zgodę na dołączenie do roju.</div>
    <button class="b" onclick="wakeDo('${w.id}','approve')">Zgoda</button> <button class="b2" onclick="wakeDo('${w.id}','always')">Zawsze zezwalaj</button> <button class="b2" onclick="wakeDo('${w.id}','reject')">Odmowa</button></div>`).join("")
   +(noUsers?`<div class="banner warn" style="margin:10px 16px 0"><div class="dot"></div><div style="flex:1">🔐 Załóż konto administratora z hasłem – wtedy do panelu z innych urządzeń logujesz się kontem, a nie kluczem roju.</div><button class="b" onclick="TAB='ustawienia';buildNav();render(true)">Ustawienia → Konta</button> <button class="b2" onclick="store.set('noUsersHidden',true);drawWakeBar()">Później</button></div>`:""));
}
async function wakeDo(id,action){ try{ await api("/api/wake",{json:{id,action}}); toast({approve:"Zgoda wysłana",always:"To urządzenie będzie dołączać bez pytania",reject:"Odmówiono",forget:"Usunięto z „zawsze zezwalaj”"}[action]); refresh(); }catch(e){ toast(e.message); } }

function showLogin(){
  $("#nav").innerHTML=""; setHTML($("#wakeBar"),"");
  const insecure = location.protocol==="http:" && !HELLO.local;
  $("#main").innerHTML = `<div class="card" style="max-width:520px;margin:40px auto">
  <h3>Zaloguj się do roju „${esc(HELLO.clusterName||"")}”</h3>
  ${insecure?`<div class="banner warn" style="margin:8px 0"><div class="dot"></div><div class="small">Połączenie bez szyfrowania – hasło idzie przez sieć jawnie. <a href="https://${location.hostname}:${HELLO.tlsPort}/">Przejdź na HTTPS</a></div></div>`:""}
  <label>Użytkownik</label><input id="lgUser" autocomplete="username">
  <label>Hasło</label><input id="lgPass" type="password" autocomplete="current-password">
  <div style="margin-top:10px;display:flex;gap:8px"><button class="b" id="lgBtn">Zaloguj</button><button class="b2" id="lgKey">Mam klucz roju</button></div>
  <div id="keyBox" style="display:none;margin-top:12px"><label>Klucz roju (działa jak konto administratora)</label><input id="keyIn" placeholder="swarm-…"><div style="margin-top:8px"><button class="b2" id="keyBtn">Zaloguj kluczem</button></div></div></div>`;
  const go=async()=>{ try{ const r=await fetch("/api/login",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify({name:$("#lgUser").value.trim(),password:$("#lgPass").value})}); const d=await r.json(); if(!r.ok) throw new Error(d.error&&d.error.message||"Błąd logowania"); KEY=d.token; store.set("swarmKey",KEY); location.reload(); }catch(e){ toast(e.message); } };
  $("#lgBtn").onclick=go; $("#lgPass").onkeydown=e=>{ if(e.key==="Enter") go(); };
  $("#lgKey").onclick=()=>{ $("#keyBox").style.display="block"; };
  $("#keyBtn").onclick = async ()=>{ KEY=$("#keyIn").value.trim(); store.set("swarmKey",KEY); try{ await api("/api/state"); location.reload(); }catch(e){ toast("Zły klucz"); } };
}
async function logout(){ try{ await api("/api/logout",{json:{}}); }catch(e){} KEY=""; store.set("swarmKey",""); location.reload(); }
const ROLE_PL={admin:"administrator",operator:"operator",user:"użytkownik",viewer:"podgląd"};
const LVL={viewer:1,user:2,operator:3,admin:4};
const can = l => S && S.me && (LVL[S.me.role]||0) >= LVL[l];

const TABS = [["pulpit","Pulpit"],["czat","Czat"],["obrazy","Obrazy"],["dokumenty","Dokumenty"],["muzyka","Muzyka"],["zadania","Zadania"],["pliki","Pliki"],["modele","Modele"],["pamiec","Pamięć i uczenie"],["narzedzia","Narzędzia"],["uslugi","Usługi"],["urzadzenia","Urządzenia"],["moc","Moc obliczeniowa"],["siec","Sieć"],["api","API"],["zdarzenia","Zdarzenia"],["ustawienia","Ustawienia"],["pomoc","Pomoc"],["samouczki","Samouczki"],["informacje","Informacje"]];
const FORCE_WARN="⚠ Tryb „Wymuś”: rój bierze dokładnie ustawioną liczbę wątków (także więcej niż rdzeni; 0 – wszystkie rdzenie) i pełny limit RAM – również pamięć, której używają inne programy – i nie zmniejsza pracy przy obciążeniu, oszczędzaniu baterii ani chłodzeniu. Urządzenie może zwalniać, a w skrajnych przypadkach system operacyjny może siłowo zamknąć procesy (aplikację roju, silnik modeli albo inne programy). Gdy system siłowo zamknie proces roju, urządzenie samo przechodzi na lżejsze ustawienia (wątki −1, RAM −1 GB na krok) – aż do wartości trybu automatycznego. Ustawione progi baterii i temperatury nadal działają.";
const TAB_LVL={czat:"user",obrazy:"user",dokumenty:"user",muzyka:"user",narzedzia:"operator",uslugi:"operator",api:"admin"};
function goTab(t,anchor){ Rail.closeMobile(); TAB=t; store.set("tab",TAB); if(location.pathname!==tabURL(t)) history.pushState(null,"",tabURL(t)); buildNav(); render(true); if(anchor) setTimeout(()=>{ sectionize(); const el=document.getElementById(anchor); if(el){ if(el.classList.contains("closed")) sxGo(anchor); el.scrollIntoView({behavior:"smooth",block:"start"}); if(el.tagName==="DETAILS") el.open=true; } },120); }
// wybór języka panelu (w tej przeglądarce); „automatycznie” = język systemu / urządzenia
function langPicker(){
  const cur=I18N.saved();
  return `<select id="langSel" data-notr title="${esc(t("Język"))}${I18N.lang==="en"?"":" / Language"}" style="width:auto;margin:0 0 0 6px;padding:3px 6px;align-self:center" onchange="I18N.set(this.value)">
   <option value="" ${cur?"":"selected"}>🌐 ${esc(I18N.LANGS.find(x=>x[0]===I18N.lang)[1])} (auto)</option>
   ${I18N.LANGS.map(([c,n])=>`<option value="${c}" ${cur===c?"selected":""}>${esc(n)}</option>`).join("")}</select>`;
}
function buildNav(){
  const tabs=TABS.filter(([k])=>!TAB_LVL[k]||!S||can(TAB_LVL[k]));
  if(S && !tabs.some(([k])=>k===TAB)) TAB="pulpit";
  const me=S&&S.me&&S.me.name?`<span class="small muted" style="margin-left:auto;align-self:center;padding:0 8px">👤 ${esc(S.me.name)} · ${ROLE_PL[S.me.role]||""}${KEY&&KEY.startsWith("sess-")?` · <a href="#" onclick="logout();return false">wyloguj</a>`:""}</span>`:"";
  if(!S)return;
  Desk.select(TAB);
  Desk.nav(tabs,me);
  // zwykłe kliknięcie – bez przeładowania; Ctrl/środkowy przycisk/Shift – nowa karta lub okno przeglądarki
  $("#nav").querySelectorAll("a.tab").forEach(b=>b.onclick=e=>{ if(e.ctrlKey||e.metaKey||e.shiftKey||e.altKey||e.button!==0) return; e.preventDefault(); goTab(b.dataset.t); });
  if(S && location.pathname!==tabURL(TAB)) history.replaceState(null,"",tabURL(TAB)+location.hash);
  document.title="I am THE SWARM – "+((TABS.find(([k])=>k===TAB)||[])[1]||"");

}

let refreshing=false;
// ustawienia urządzenia, które serwuje panel (pamięć roju, wyszukiwanie, praca przy wyłączonym ekranie)
let DEVCFG=null, DEVCFG_AT=0;
const deviceVersions=new WeakMap();
async function loadDevCfg(force){
  if(!force&&DEVCFG&&Date.now()-DEVCFG_AT<timingMs("cache",30000)) return DEVCFG;
  try{ const d=await api("/api/local/config"); DEVCFG=d.config||{};deviceVersions.set(DEVCFG,d.version); DEVCFG_AT=Date.now(); }catch(e){}
  return DEVCFG;
}
async function patchDevice(id,d,changes){
  if(!isCoordinator())throw Error("Zmień ustawienia na urządzeniu koordynatora");
  const path="/api/node/"+encodeURIComponent(id)+"/local/config";
  const result=await api(path,{method:"PATCH",json:{version:d.version,changes}});
  if(!result.ok)throw Error("Nie potwierdzono zapisu");
  d.version=result.version;deviceVersions.set(d.config,d.version);
  for(const [k,v] of Object.entries(changes))d.config[k]=["limits","llama","dirs","web"].includes(k)?{...d.config[k],...v}:v;
  if(id===S.self){DEVCFG=d.config;DEVCFG_AT=Date.now();}
  return d.config;
}
function bindAwake(box,id,device){
  if(!box)return;
  box.disabled=!isCoordinator();
  box.onchange=async()=>{
    box.disabled=true;
    try{
      const d=device||await api("/api/local/config");
      await patchDevice(id,d,{keepScreenOn:box.checked});
      toast("Zapisano ustawienie");
    }catch(e){box.checked=!box.checked;toast(e.message);}
    finally{box.disabled=!isCoordinator();}
  };
}
async function patchDevCfg(fields,d){
  if(!d)d=await api("/api/local/config");
  const changes=changedFields(d.config,fields);
  return Object.keys(changes).length?patchDevice(S.self,d,changes):d.config;
}
async function refresh(){
  if(refreshing) return; refreshing=true;
  try{
    const first=!S;
    S=await api("/api/state"); settingsVersions.set(S.state.settings,S.settingsVersion);setPanelClock();
    loadDevCfg();
    if(first){ await Desk.load(); buildNav(); }
    else if(Desk.expanded.has("urzadzenia")) Desk.branch("urzadzenia");
    Desk.recover();
    render(false);
    refreshRPCStatus();
    drawWakeBar(); updNavDot();
    if(TAB==="ustawienia") drawUpdates();
    if(first) hashAction();
  }catch(e){ if(S)S._stale=true; refreshRPCStatus(); renderBannerOnly(e.message); }
  refreshing=false;
}

// ================= pomocnicze dane =================
// memoS – a list derived from the state, computed once per state snapshot (S is replaced on every
// refresh); callers get a copy, so sorting or filtering it does not touch the cache.
function memoS(fn){ let at=null, v=null; return ()=>{ if(!S) return fn(); if(at!==S){ at=S; v=fn(); } return v.slice(); }; }
// setHTML – writes markup only when it differs from what this function last wrote into the element
// (unchanged parts of the page are not rebuilt every 1.5 s: no re-layout, re-translation or lost focus).
const HTML_SRC=new WeakMap();
function setHTML(el,html){return patchRegion(el,html);}
const nodes = memoS(() => S ? Object.values(S.state.nodes||{}).sort((a,b)=>a.name.localeCompare(b.name)) : []);
const rep = id => (S && S.reports && S.reports[id]) || null;
const alive = id => { const r=rep(id); if(!r) return false; return (new Date(S.now)-new Date(r.receivedAt)) < 9000 || id===S.self; };
const nodeName = id => (S && S.state.nodes[id] && S.state.nodes[id].name) || (id? id.slice(0,6):"—");
const jobs = memoS(() => S ? Object.values(S.state.jobs||{}).sort((a,b)=>new Date(b.created)-new Date(a.created)) : []);
const allModels = () => { const m=new Map(); for(const n of nodes()){ const r=rep(n.id); if(r&&alive(n.id)) for(const x of (r.models||[])) if(!m.has(x.name)||x.loaded) m.set(x.name,x); } return [...m.values()].sort((a,b)=>a.name.localeCompare(b.name)); };
const allTools = () => { const m=new Map(); for(const n of nodes()){ const r=rep(n.id); if(r) for(const t of (r.tools||[])){ if(!m.has(t.name)) m.set(t.name,{...t,nodes:[],ready:[]}); const x=m.get(t.name); x.nodes.push(n.id); if(t.missing) x.missing=t.missing; else x.ready.push(n.id); } } return [...m.values()]; };
const PURPOSE_ICON={image:"🖼",video:"🎬",music:"🎵",speech:"🗣",transcription:"📝"};
const statusPL = {running:"liczy",queued:"w kolejce",paused:"czeka",done:"gotowe",failed:"błąd",cancelled:"anulowane"};
const platIcon = p => ({android:"📱 Android",windows:"🖥️ Windows",linux:"🐧 Linux",darwin:"🍎 macOS"}[p]||p);

function health(){
  if(!S) return ["err","Brak danych"];
  const info=S.info, st=S.state;
  if(!info.leaderAlive) return ["err","Brak koordynatora – trwa wybór nowego (to normalne przez kilka sekund)"];
  const off = nodes().filter(n=>!alive(n.id));
  const paused = jobs().filter(j=>j.status==="paused");
  const leader = nodeName(info.leaderId);
  if(off.length || paused.length){
    let t=`Klaster działa · koordynator: ${leader}`;
    if(off.length) t+=` · niedostępne: ${off.map(n=>n.name).join(", ")}`;
    if(paused.length) t+=` · czekające zadania: ${paused.length}`;
    return ["warn",t];
  }
  return ["ok",`Klaster sprawny · koordynator: ${leader} · ${nodes().length} urządz.`];
}
function bannerHTML(){ const [c,t]=health(); return `<div class="banner ${c}"><div class="dot"></div><div>${esc(t)}</div></div>`; }
function renderBannerOnly(err){
  const b = document.querySelector("#main > .banner");
  if(b){ b.className="banner err"; b.innerHTML=`<div class="dot"></div><div>Utracono połączenie z tym urządzeniem (${esc(err)}). Ponawiam…</div>`; bannerEl=null; HTML_SRC.delete($("#main")); }
}

// ================= spis sekcji i zwijane sekcje =================
// W zakładkach z kilkoma kartami: ramka po lewej z odnośnikami do sekcji (jak w Pomocy), a każdą kartę
// można zwinąć kliknięciem nagłówka. Stan zwinięcia jest zapamiętany w przeglądarce.
const SX_TABS=["zadania","pliki","modele","narzedzia","uslugi","urzadzenia","siec","api","zdarzenia","ustawienia"];
let sxSig="", sxBusy=false;
function sxKey(title){ return "sx:"+TAB+":"+title; }
function sxClosed(title){ try{ return localStorage.getItem(sxKey(title))==="1"; }catch(e){ return false; } }
function sxSetClosed(title,v){ try{ v?localStorage.setItem(sxKey(title),"1"):localStorage.removeItem(sxKey(title)); }catch(e){} }
function sxHeader(card){
  const f=card.firstElementChild; if(!f) return null;
  if(f.tagName==="H3") return f;
  if(f.querySelector&&f.firstElementChild&&f.querySelector(":scope > h3")) return f; // nagłówek w wierszu z przyciskami
  return null;
}
function sxSections(){
  const main=$("#main"); if(!main) return [];
  return [...main.querySelectorAll(".card")].filter(c=>!c.closest(".sxnav")&&!c.closest(".modal")&&!c.classList.contains("stat")&&sxHeader(c)&&!(c.parentElement&&c.parentElement.closest(".card.sect")));
}
function sxTitle(card){ const h=sxHeader(card), t=h.tagName==="H3"?h:h.querySelector(":scope > h3"); return I18N.tr((t.textContent||"").replace(/\s+/g," ").trim()).slice(0,60); }
function sectionize(){
  if(sxBusy) return; const main=$("#main"); if(!main||!SX_TABS.includes(TAB)) return;
  sxBusy=true;
  try{
    // układ: ramka ze spisem po lewej, treść po prawej (paski stanu zostają na górze)
    let wrap=main.querySelector(":scope > .sx");
    if(!wrap){
      wrap=document.createElement("div"); wrap.className="sx";
      wrap.innerHTML=`<div class="sxback" onclick="sxDrawer(false)"></div><div class="sxhandle" onclick="sxDrawer(true)">☰ Sekcje</div><div class="card sxnav"></div><div class="sxbody"></div>`;
      const body=wrap.lastElementChild;
      [...main.children].forEach(el=>{ if(!el.classList.contains("banner")) body.appendChild(el); });
      main.appendChild(wrap); sxSig=""; // nowa zakładka albo przerysowana – spis od nowa
    }
    const secs=sxSections();
    secs.forEach((c,i)=>{
      const h=sxHeader(c), title=sxTitle(c);
      if(!c.id) c.id="sx-"+i+"-"+title.toLowerCase().replace(/[^a-z0-9ąćęłńóśźż]+/g,"-").slice(0,30);
      c.classList.add("sect"); h.classList.add("sxh");
      c.classList.toggle("closed",sxClosed(title));
      if(!h.dataset.sx){ h.dataset.sx="1"; h.addEventListener("click",e=>{
        if(e.target.closest("button,a,input,select,label,textarea")) return;
        const t=sxTitle(c), v=!c.classList.contains("closed"); c.classList.toggle("closed",v); sxSetClosed(t,v); sectionize(); }); }
    });
    const nav=wrap.querySelector(".sxnav");
    const show=secs.length>=2;
    nav.style.display=show?"":"none"; wrap.classList.toggle("has",show);
    const sig=TAB+"|"+secs.map(c=>c.id+":"+sxTitle(c)+":"+c.classList.contains("closed")).join("|");
    if(show&&sig!==sxSig){
      sxSig=sig;
      nav.innerHTML=`<div class="sxt">Sekcje</div><div class="sxlist">${secs.map(c=>`<a href="#${c.id}" class="${c.classList.contains("closed")?"zw":""}" onclick="event.preventDefault();sxGo('${c.id}')">${c.classList.contains("closed")?"▸":"▾"} ${esc(sxTitle(c))}</a>`).join("")}</div>
        <div class="sxall"><button class="b2" style="padding:3px 8px;font-size:12px" onclick="sxAll(false)">Rozwiń wszystkie</button><button class="b2" style="padding:3px 8px;font-size:12px" onclick="sxAll(true)">Zwiń wszystkie</button></div>`;
    }
  } finally { sxBusy=false; }
}
function sxDrawer(open){ const w=document.querySelector("#main > .sx"); if(w) w.classList.toggle("open",!!open&&w.classList.contains("has")); }
function sxMobile(){ return window.matchMedia("(max-width:900px)").matches; }
// gest: przesunięcie palcem od lewej krawędzi otwiera spis, w lewo na spisie – zamyka
(()=>{ let x0=null,y0=0,fromEdge=false;
  document.addEventListener("touchstart",e=>{ const t=e.touches[0]; x0=t.clientX; y0=t.clientY; fromEdge=t.clientX<24; },{passive:true});
  document.addEventListener("touchend",e=>{ if(x0===null||!sxMobile()||document.body.classList.contains("has-rail")) return; const t=e.changedTouches[0], dx=t.clientX-x0, dy=Math.abs(t.clientY-y0);
    const w=document.querySelector("#main > .sx"); if(w&&dx>60&&dy<50&&fromEdge) sxDrawer(true); else if(w&&w.classList.contains("open")&&dx<-60&&dy<50) sxDrawer(false); x0=null; },{passive:true});
})();
function sxGo(id){ if(sxMobile()) sxDrawer(false); const c=document.getElementById(id); if(!c) return; if(c.classList.contains("closed")){ c.classList.remove("closed"); sxSetClosed(sxTitle(c),false); sectionize(); } c.scrollIntoView({behavior:"smooth",block:"start"}); }
function sxAll(close){ sxSections().forEach(c=>{ c.classList.toggle("closed",close); sxSetClosed(sxTitle(c),close); }); sectionize(); }
// karty rysowane później (np. listy z Hugging Face) – spis odświeża się sam
// Wywołanie od razu (przed narysowaniem klatki): karta przerysowana przez odświeżanie (lista urządzeń,
// aktualizacje, tryb pracy…) dostaje swój stan zwinięcia, zanim się pokaże – bez mignięcia i skakania.
new MutationObserver(muts=>{
  if(sxBusy||!SX_TABS.includes(TAB)) return;
  if(muts.every(m=>m.target.closest&&m.target.closest(".sxnav"))) return;
  sectionize();
}).observe(document.getElementById("main"),{childList:true,subtree:true});
// Rozwinięte elementy <details> (np. skompresowane wiadomości, odpowiedzi kilku modeli) zostają rozwinięte po przerysowaniu
const OPEN_DETAILS=new Set();
document.addEventListener("toggle",e=>{ const d=e.target; if(d.tagName==="DETAILS"&&d.dataset.k&&!d.closest("#chatlog")){ d.open?OPEN_DETAILS.add(d.dataset.k):OPEN_DETAILS.delete(d.dataset.k); } },true);
new MutationObserver(()=>{ if(!OPEN_DETAILS.size) return; document.querySelectorAll("details[data-k]:not([open])").forEach(d=>{ if(!d.closest("#chatlog")&&OPEN_DETAILS.has(d.dataset.k)) d.open=true; }); })
  .observe(document.body,{childList:true,subtree:true});

// ================= render =================
let lastTab=null;
function render(force){
  if(!S) return;
  const sub=`${S.state.settings.clusterName||"Rój"} · to urządzenie: ${nodeName(S.self)}${S.info.role==="leader"?" (koordynator)":""}`;
  if(HTML_SRC.get($("#hdrSub"))!==sub){ HTML_SRC.set($("#hdrSub"),sub); $("#hdrSub").textContent=sub; }
  const keep = [...Object.keys(Desk.kinds),"urzadzenia","moc","ustawienia","modele","pamiec","zadania","pliki","uslugi","api","siec","narzedzia","pomoc","samouczki","informacje","zdarzenia"];
  if(!force && lastTab===TAB && keep.includes(TAB)){ partialUpdate(); return; }
  // a new tab (or a forced redraw) always rebuilds #main; on refresh a view that uses setHTML on
  // #main (Pulpit) skips the rebuild when nothing changed
  if(force || lastTab!==TAB) HTML_SRC.delete($("#main"));
  lastTab=TAB;
  const f = {pulpit:vPulpit,czat:vCzat,obrazy:vCzat,dokumenty:vCzat,muzyka:vCzat,zadania:vZadania,pliki:vPliki,modele:vModele,pamiec:vPamiec,narzedzia:vNarzedzia,uslugi:vUslugi,urzadzenia:vUrzadzenia,moc:vMoc,siec:vSiec,api:vApi,zdarzenia:vZdarzenia,ustawienia:vUstawienia,
    pomoc:()=>vHelp("pomoc"),samouczki:()=>vHelp("samouczki"),informacje:()=>vHelp("informacje")}[TAB]||vPulpit;
  f();
  sectionize();
}
// updBanner – the health banner is replaced only when its text or colour changes.
let bannerEl=null, bannerSrc="";
function updBanner(){
  // the health banner is the one directly in #main (banners in #wakeBar or inside cards are other ones)
  const b=document.querySelector("#main > .banner"); if(!b) return;
  const h=bannerHTML(); if(b===bannerEl && h===bannerSrc) return;
  b.outerHTML=h; bannerEl=document.querySelector("#main > .banner"); bannerSrc=h;
}
function partialUpdate(){
  updBanner();
  refreshJobAllocation();
  if(TAB==="zadania") updJobsTable();
  if(TAB==="pliki") updFilesTable();
  if(TAB==="modele") updModels();
  if(TAB==="pamiec") updateDownloads();
  if(TAB==="urzadzenia") updDevList();
  if(TAB==="siec") updatePingTargets();
  if(TAB==="moc") updMoc();
  if(Desk.kinds[TAB]) updChatModels();
  if(TAB==="zdarzenia") updEvents();
  const mb=$("#modeBox"); if(mb && !mb.contains(document.activeElement)) setHTML(mb,modeBoxHTML());
}

// ---------- Pulpit ----------
// modelShares – ile wczytanego modelu trzyma każde urządzenie (model w całości albo podzielony między urządzenia)
function modelShares(){
  const out={}, push=(id,x)=>(out[id]||(out[id]=[])).push(x);
  const byRPC={}; for(const n of nodes()){ const r=rep(n.id); if(r&&r.rpc) byRPC[r.rpc]=n.id; }
  for(const n of nodes()){
    const r=rep(n.id); if(!r||!r.loadedModel||!alive(n.id)) continue;
    const use=r.rpcUse||[];
    if(!use.length){ push(n.id,{model:r.loadedModel,pct:100}); continue; }
    let selfIn=false;
    use.forEach((ep,i)=>{ const id=byRPC[ep]; if(id===n.id) selfIn=true;
      push(id||ep,{model:r.loadedModel,pct:r.rpcSplit&&r.rpcSplit[i]!=null?r.rpcSplit[i]*100:null,head:n.id,parts:use.length}); });
    if(!selfIn) push(n.id,{model:r.loadedModel,lead:true,parts:use.length});
  }
  return out;
}
function sharesHTML(list,id){
  if(!list||!list.length) return "—";
  return list.map(x=>{
    const who=x.head&&x.head!==id?` · dla ${esc(nodeName(x.head))}`:x.head===id?" · prowadzi":"";
    if(x.lead) return `${esc(x.model)} · prowadzi, części na ${x.parts} urządz.`;
    const pct=x.pct==null?"część (podział wg pamięci)":`${x.pct.toFixed(0)}% modelu`;
    return `${esc(x.model)} · <b>${pct}</b>${who}${x.pct!=null?`<div class="bar" style="margin-top:3px"><i style="width:${x.pct.toFixed(0)}%"></i></div>`:""}`;
  }).join("<br>");
}
function cpuLabel(m){return m?.cpuScope==="core"?"CPU SWARM Core":m?.cpuScope==="swarm"?"CPU SWARM":"CPU";}
function cpuValue(m){
  const v=m?.cpuPercent;
  return Number.isFinite(v)&&v>=0&&v<=100?v.toFixed(1)+"%":t("Brak pomiaru CPU");
}
function deviceCPU(id){
  if(!alive(id))return t("Offline");
  const m=rep(id)?.metrics;
  return cpuLabel(m)+" · "+cpuValue(m);
}
function taskAllocation(j){
  if(!j.node||["queued","paused"].includes(j.status))return {parts:[],source:"waiting"};
  const head=rep(j.node),rpc=j.rpc||[],live=j.status==="running"&&alive(j.node);
  const owners=rpc.length?rpc.map((ep,i)=>j.rpcNodes?.[i]||nodes().find(n=>rep(n.id)?.rpc===ep)?.id||""):j.rpcNodes||[];
  if(!owners.length)return {source:"single",parts:[{id:j.node,lead:true,pct:100}]};
  const attached=live&&rpc.length&&head?.loadedModel===(j.runModel||j.model)&&
    head.rpcUse?.length===rpc.length&&rpc.every((ep,i)=>head.rpcUse[i]===ep);
  const fractions=(attached?head.rpcSplit:j.split)||[];
  const valid=fractions.length===owners.length&&fractions.every(v=>Number.isFinite(v)&&v>=0);
  const total=valid?fractions.reduce((a,b)=>a+b,0):0;
  const parts=owners.map((id,i)=>({id,lead:id===j.node,ep:rpc[i],pct:total?fractions[i]*100/total:null}));
  if(!owners.includes(j.node))parts.unshift({id:j.node,lead:true,control:true,pct:null});
  return {parts,source:!total?"unknown":attached?"loaded":"plan"};
}
function allocationHTML(j,compact=false){
  const {parts,source}=taskAllocation(j);
  const live=j.status==="running";
  if(!parts.length)return `<span class="muted small">${esc(j.note||t("Oczekuje na przydział"))}</span>`;
  const key={unknown:"Podział według pamięci",single:"Jedno urządzenie",plan:"Plan podziału modelu",loaded:"Podział wczytanego modelu"}[source];
  const lines=parts.map(p=>{
    const value=p.pct==null?"":p.pct.toFixed(p.pct===100?0:1)+"%";
    const role=p.lead?t("Prowadzi"):t("Pomaga");
    const display=p.id?nodeName(p.id):p.ep;
    const cpu=live&&p.id?esc(deviceCPU(p.id)):"";
    if(compact)return `<div class="allocName"><span data-notr>${esc(display)}</span> ${value||role}</div>`;
    return `<div class="allocDevice">
        <div><b data-notr>${esc(display)}</b> · ${role} ${cpu?" · "+cpu:""}</div>
        <div class="allocScale">${p.control?"":p.pct==null?"—":`<div class="bar"><i style="width:${p.pct}%"></i></div><b>${value}</b>`}</div>
      </div>`;
  }).join("");
  if(compact)return lines;
  return `<div class="allocSource small muted">${t(key)}${live&&j.note?" · "+esc(j.note):""}</div>${lines}`;
}
function balanceHTML(list){
  const current=list.filter(j=>j.status==="running"),waiting=list.filter(j=>["queued","paused"].includes(j.status));
  const recent=list.filter(j=>j.status==="done"&&j.node&&!j.warmup).slice(0,3);
  const shown=current.length?current.slice(0,12):recent;
  return `<h3>Podział zadań na urządzenia</h3>
    <div class="allocSummary"><span>${t("W toku")} · ${current.length}</span><span>${t("W kolejce")} · ${waiting.length}</span>
    <span>${esc(computeModes[S.state.settings.compute?.mode||"auto"])}</span></div>
    <p class="small muted">Udział modelu pokazuje przydział danych. CPU pokazuje obciążenie urządzenia, a CPU SWARM tylko procesy roju.</p><p class="small muted">CPU SWARM Core obejmuje wyłącznie główny proces usługi.</p>
    ${!current.length&&recent.length?"<b>"+t("Ostatnio zakończone")+"</b>":""}
    ${shown.map(j=>`<article class="allocJob" data-row="${esc(j.id)}">
      <div class="powerTop"><b data-notr>${esc(j.title||j.runModel||j.model||j.tool)}</b>
      <button class="b2" data-job="${esc(j.id)}" onclick="jobDetails(this.dataset.job)">Szczegóły</button></div>
      ${allocationHTML(j)}</article>`).join("")}
    ${current.length>shown.length||waiting.length>4?`<button class="b2" onclick="goTab('zadania')">Wszystkie zadania</button>`:""}
    ${waiting.slice(0,4).map(j=>`<p class="small"><b data-notr>${esc(j.title||j.model||j.tool)}</b> · ${allocationHTML(j)}</p>`).join("")}
    ${!shown.length&&!waiting.length?'<p class="muted">Brak zadań</p>':""}`;
}
function refreshJobAllocation(){
  const el=$("#jobAllocation");if(!el)return;
  const j=S.state.jobs[el.dataset.job];
  setHTML(el,j?`<h3>${esc(statusPL[j.status]||j.status)} · ${t("Przydział")}</h3>${allocationHTML(j)}`:"—");
}
const rpcIssues={
  starting:"Uruchamianie RPC", paused:"RPC wstrzymane", missing:"Nie wykryto programu rpc-server",
  path:"Nieprawidłowa ścieżka programu RPC", busy:"Port RPC lub TLS jest zajęty",
  port:"Nie można otworzyć portu RPC", tls:"Błąd tunelu TLS",
  start:"Nie udało się uruchomić RPC", exit:"Proces RPC zakończył działanie",
  timeout:"Serwer RPC nie odpowiada"
};
function rpcLabel(r,enabled){
  if(r?.rpc) return t("RPC aktywne")+" · "+r.rpc+" · "+(r.rpcMemMb||0)+" MiB";
  if(!enabled) return t("RPC wyłączone");
  return t(rpcIssues[r?.rpcIssue]||"RPC niedostępne")+(r?.reason?" · "+r.reason:"");
}
function refreshRPCStatus(){
  const el=$("#rpcStatus");
  if(!el)return;
  const id=el.dataset.node,r=rep(id);
  const online=!S?._stale&&alive(id);
  el.textContent=online?rpcLabel(r,r?.rpcEnabled??(el.dataset.enabled==="true")):t("Brak aktualnego raportu RPC");
  el.className="badge "+(online&&r?.rpc?"ok":"warn");
}
function validRPCInput(el){
  if(!el)return true;
  const value=el.value.trim();
  const address=/^(?:\d{1,3}\.){3}\d{1,3}(:\d+)?$|^\[?[\da-f:]*:[\da-f:]+\]?$|^[a-z]+:\/\/|^localhost(:\d+)?$/i.test(value);
  el.setCustomValidity(address?t("Podaj ścieżkę do programu RPC, nie adres IP"):"");
  if(address)el.addEventListener("input",()=>el.setCustomValidity(""),{once:true});
  return el.reportValidity();
}
function nodeCard(n,shares){
  const r=rep(n.id), on=alive(n.id), m=r?.metrics||{};
  const info=S.info, st=S.state;
  const badges=[];
  if(n.id===info.leaderId && info.leaderAlive) badges.push(`<span class="badge lead">👑 koordynator</span>`);
  else if((st.voters||[]).includes(n.id)) badges.push(`<span class="badge vote">rada</span>`);
  badges.push(on ? (r.accepting?`<span class="badge ok">dostępne</span>`:`<span class="badge warn">pauza: ${esc(r.reason)}</span>`) : `<span class="badge err">rozłączone</span>`);
  if(r && r.reason && r.accepting) badges.push(`<span class="badge warn">${esc(r.reason)}</span>`);
  if(on && (r?.rpc||r?.rpcEnabled)) badges.push(`<span class="badge ${r.rpc?"ok":"warn"}">${esc(rpcLabel(r,true))}</span>`);
  if(r && r.limits && r.limits.mode==="manual") badges.push(`<span class="badge">tryb ręczny</span>`);
  if(r && r.limits && r.limits.mode==="force") badges.push(`<span class="badge warn" title="${esc(FORCE_WARN)}"><span>⚠ wymuszone limity</span>${r.forceStep?` · <span>${forceStepText(r.forceStep)}</span>`:""}</span>`);
  const running = jobs().filter(j=>j.status==="running"&&j.node===n.id);
  if(running.length) badges.push(`<span class="badge" style="border-color:var(--acc)">⚙ ${running.length} zad.</span>`);
  const used = m.ramTotal ? (m.ramTotal-m.ramAvail) : 0, pct = m.ramTotal? used/m.ramTotal*100 : 0;
  return `<div class="card node ${on?"":"off"}">
   <div class="top"><div><div class="nm">${esc(n.name)}</div><div class="pl">${platIcon(n.platform)} · ${esc(n.arch)} · ${esc(n.http)}</div></div>
   <div class="small muted" style="text-align:right">${r&&r.bench?("wynik "+Math.round(r.bench.score)):"bez testu"}</div></div>
   <div class="badges">${badges.join("")}</div>
   ${r?`<div class="small">RAM ${fmtB(used)} / ${fmtB(m.ramTotal)} · dla klastra do ${fmtB(r.ramBudget)}${ramWhy(r)}${m.swapTotal?` · swap ${fmtB(m.swapFree)} wolne z ${fmtB(m.swapTotal)}${r.swapBudget?"":" (wyłączony dla roju)"}`:""}</div><div class="bar"><i style="width:${pct.toFixed(0)}%"></i></div>
   <div class="kv">
     <span>${cpuLabel(m)}</span><span>${on?esc(cpuValue(m)):t("Offline")} · ${m.cores||"—"} rdz. · wątki dla klastra: ${r.threads}${threadsWhy(r,m)}</span>
     <span>Zasilanie</span><span>${m.battery<0?"sieciowe":(m.battery+"% "+(m.charging?"⚡ ładuje":"🔋 bateria"))}</span>
     <span>Temp.</span><span>${m.tempC>0?m.tempC.toFixed(0)+"°C":"—"}</span>
     <span>Wi‑Fi</span><span>${m.wifiSignal>=0?m.wifiSignal+"%":"—"}${m.wifiLinkMbps?(" · "+m.wifiLinkMbps+" Mb/s"):""}</span>
     <span>Model</span><span>${r.loadingModel?`⏳ wczytuje ${esc(r.loadingModel)}${r.loadingPct?` – ${r.loadingPct}%`:""} (${r.loadingSec} s)${r.loadingPct?`<div class="bar" style="margin-top:3px"><i style="width:${r.loadingPct}%"></i></div>`:""}`:sharesHTML((shares||modelShares())[n.id],n.id)}</span>
     <span>Zadania</span><span>${running.map(j=>esc(j.title)).join(", ")||"—"}</span>
   </div>
   ${on&&can("operator")?(()=>{ const L=r.limits||{}; if(MODE_PENDING[n.id]===L.mode) delete MODE_PENDING[n.id]; const cur=MODE_PENDING[n.id]||L.mode||"auto";
     return `<div class="modebar" onclick="event.stopPropagation()"><span class="small muted">Tryb:</span>${[["auto","Auto"],["manual","Ręczny"],["force","⚠ Wymuś"]].map(([k,l])=>`<button class="${k===cur?(k==="force"?"b warnb":"b"):"b2"}" title="${k==="force"?esc(FORCE_WARN):""}" onclick="event.stopPropagation();setDevMode('${n.id}','${k}')">${l}</button>`).join("")}</div>`; })():""}`:`<div class="muted small">Brak raportu z urządzenia</div>`}
  </div>`;
}
// dlaczego rój ma mniej, niż ustawiono w urządzeniu
function ramWhy(r){
  const L=r.limits||{};
  if(r.ramLimit&&r.ramBudget<r.ramLimit*0.97) return ` <span class="muted" title="W trybie automatycznym rój bierze tylko pamięć, której nie używają inne programy. W trybach Ręczny i Wymuś (ustawienia urządzenia) – pełny limit.">(ustawiono ${L.maxRamPercent}% = ${fmtB(r.ramLimit)} – reszta zajęta przez inne programy)</span>`;
  return "";
}
function threadsWhy(r,m){
  const L=r.limits||{}, set=L.maxThreads||0;
  if(set>0&&r.threads<set) return ` <span class="muted">(ustawiono ${set}${set>m.cores?` – urządzenie ma ${m.cores} rdz.`:r.reason?" – "+esc(r.reason):r.accepting?"":" – wstrzymane"})</span>`;
  if(!set) return ` <span class="muted">(automatycznie)</span>`;
  return "";
}
function vPulpit(){
  const ns=nodes(), on=ns.filter(n=>alive(n.id));
  let ram=0, bud=0, available=0;
  for(const n of on){
    const r=rep(n.id);
    ram+=r.metrics.ramTotal||0;
    bud+=r.ramBudget||0;
    available+=r.metrics.ramAvail||0;
  }
  const shares=modelShares();
  const js=jobs();
  setHTML($("#main"), bannerHTML() + (updMsg()?`<div class="banner ok" style="margin-bottom:14px"><div class="dot"></div><div style="flex:1">⬆ ${esc(updMsg())}</div><a class="b2" href="${tabURL("ustawienia")}" onclick="event.preventDefault();goTab('ustawienia')">Ustawienia → Aktualizacje</a></div>`:"") + `
  <div class="card" style="margin-bottom:14px"><label class="check"><input type="checkbox" id="p_keepScreen" ${(DEVCFG&&DEVCFG.keepScreenOn)?"checked":""}> Pracuj przy wyłączonym ekranie</label></div>
  <div class="stats">
   <div class="card stat"><div class="v">${on.length} / ${ns.length}</div><div class="l">urządzeń dostępnych</div></div>
   <div class="card stat"><div class="v">${fmtB(available)}</div><div class="l">Dostępny RAM urządzeń z ${fmtB(ram)} · budżet roju ${fmtB(bud)}</div></div>
   <div class="card stat"><div class="v">${js.filter(j=>j.status==="running").length}</div><div class="l">zadań w toku</div></div>
   <div class="card stat"><div class="v">${js.filter(j=>j.status==="queued"||j.status==="paused").length}</div><div class="l">w kolejce / czeka</div></div>
   <div class="card stat"><div class="v">${allModels().length}</div><div class="l">modeli w roju</div></div>
   <div class="card stat"><div class="v">${poolText()}</div><div class="l">pula mocy (RAM udostępniany innym · łączne GFLOPS)</div></div>
  </div>
  <div class="card balanceBox">${balanceHTML(js)}</div>
  ${ns.length>24?`<button class="b2" onclick="goTab('moc')">${t("Wszystkie urządzenia")} (${ns.length})</button>`:""}
  <div class="grid">${ns.slice(0,24).map(n=>nodeCard(n,shares)).join("")}</div>
  <div class="card" style="margin-top:14px"><h3>Ostatnie zdarzenia</h3><div class="evscroll" style="max-height:260px">${eventsHTML(30)}</div></div>`);
  setTimeout(()=>bindAwake($("#p_keepScreen"),S.self),0);
}

// ---------- Zdarzenia ----------
function eventsHTML(limit){
  const ev=(S.state.events||[]).slice().reverse().slice(0,limit||400);
  return ev.length? ev.map(e=>`<div class="ev ${e.level}"><time>${fmtT(e.t)}</time><div>${esc(e.text)}</div></div>`).join("") : `<div class="muted">Brak zdarzeń</div>`;
}
function vZdarzenia(){
  const n=(S.state.events||[]).length;
  $("#main").innerHTML = bannerHTML()+`<div class="card"><div class="row" style="align-items:center"><h3 style="flex:3;margin:0">🕒 Oś czasu klastra</h3>
    <div style="flex:0 0 auto;display:flex;gap:6px;flex-wrap:wrap"><button class="b2" onclick="eventsSave()">💾 Zapisz do pliku</button>${can("admin")?`<button class="b2" onclick="eventsClear()">🗑 Wyczyść historię</button>`:""}</div></div>
    <p class="small muted" id="evCount">${n} zdarzeń (rój trzyma ostatnie 400; pełna historia każdego urządzenia jest w jego dzienniku: Urządzenia → Zarządzaj → 📜 Dziennik).</p>
    <div class="evscroll" id="evList">${eventsHTML()}</div></div>`;
}
function updEvents(){ const b=$("#evList"); if(!b) return; const top=b.scrollTop; if(setHTML(b,eventsHTML())) b.scrollTop=top; const c=$("#evCount"); if(c) c.firstChild.textContent=(S.state.events||[]).length+" zdarzeń (rój trzyma ostatnie 400; pełna historia każdego urządzenia jest w jego dzienniku: Urządzenia → Zarządzaj → 📜 Dziennik)."; }
function eventsSave(){
  const lv={info:"",ok:"",warn:"[uwaga] ",error:"[BŁĄD] ",err:"[BŁĄD] "};
  const txt=(S.state.events||[]).map(e=>`${new Date(e.t).toLocaleString("pl-PL")}\t${lv[e.level]||""}${e.text}`).join("\n")+"\n";
  const a=document.createElement("a"); a.href=URL.createObjectURL(new Blob([txt],{type:"text/plain;charset=utf-8"}));
  a.download=`zdarzenia-${(S.state.settings.clusterName||"roj").replace(/[^\w.-]+/g,"_")}-${new Date().toISOString().slice(0,16).replace(/[:T]/g,"-")}.txt`;
  document.body.appendChild(a); a.click(); setTimeout(()=>{ URL.revokeObjectURL(a.href); a.remove(); },1000);
}
async function eventsClear(){
  if(!confirm("Wyczyścić historię zdarzeń całego roju? Zostanie jeden wpis o wyczyszczeniu. Dzienniki urządzeń (📜 Dziennik) zostają bez zmian.")) return;
  try{ await api("/api/events",{method:"DELETE"}); toast("Historia zdarzeń wyczyszczona"); refresh(); }catch(e){ toast(e.message); }
}

// ---------- Sieć ----------
function vSiec(){
  setTimeout(drawNetTools,0);
  const ns=nodes();
  const cell = (a,b)=>{ if(a===b) return `<td class="muted">—</td>`; const r=rep(a); const v=r&&r.rtt?r.rtt[b]:undefined; if(v===undefined) return `<td class="muted">brak</td>`;
    const c = v<15?"var(--ok)":v<60?"var(--warn)":"var(--err)"; return `<td style="color:${c}">${v.toFixed(0)} ms</td>`; };
  $("#main").innerHTML = bannerHTML()+`<div class="card"><h3>Opóźnienia między urządzeniami (Wi‑Fi)</h3>
  <p class="muted small">Czas odpowiedzi zmierzony przez urządzenie w wierszu do urządzenia w kolumnie. Zielone &lt; 15 ms, żółte &lt; 60 ms. Wysokie wartości telefonów zwykle oznaczają oszczędzanie energii Wi‑Fi.</p>
  <div style="overflow:auto"><table class="matrix"><tr><th>od \\ do</th>${ns.map(n=>`<th>${esc(n.name)}</th>`).join("")}</tr>
  ${ns.map(a=>`<tr><td><b>${esc(a.name)}</b></td>${ns.map(b=>cell(a.id,b.id)).join("")}</tr>`).join("")}</table></div></div>
  <div class="card" style="margin-top:14px"><h3>Sygnał Wi‑Fi</h3><table><tr><th>Urządzenie</th><th>Sygnał</th><th>Łącze</th><th>Adres</th></tr>
  ${ns.map(n=>{const r=rep(n.id),m=r?r.metrics:{}; return `<tr><td>${esc(n.name)}</td><td>${m.wifiSignal>=0?m.wifiSignal+"%":"—"}</td><td>${m.wifiLinkMbps?m.wifiLinkMbps+" Mb/s":"—"}</td><td class="muted">${esc(n.http)}</td></tr>`}).join("")}</table></div>
  <div class="card" style="margin-top:14px" id="netTools"></div>`;
}

// ---------- Pamięć i uczenie ----------
function compareLoRA(a,m){
  const b=m.meta||{};
  if(b.adapter)return "adapter";
  if(!a)return "unknown";
  if(["arch","layers","width"].some(k=>a[k]&&b[k]&&a[k]!==b[k]))return "conflict";
  const norm=s=>String(s||"").toLowerCase().replace(/[-_.\\/ ]+/g,"");
  const base=norm(a.base);
  if(base&&[b.name,m.name].some(n=>norm(n)===base||norm(n).startsWith(base+"q")))return "base";
  return a.arch&&b.arch===a.arch?"arch":"unknown";
}
const matchLabels={base:"Nazwa zgodna z metadanymi",arch:"Zgodna architektura",unknown:"Do sprawdzenia",conflict:"Niezgodne wymiary lub architektura",adapter:"Nakładka LoRA"};
function initLoRA(c,save){
  const field=$("#lora_adapter"),select=$("#lora_model"),hint=$("#loraHint"),query=$("#loraQuery"),result=$("#loraSearchResults"),check=$("#loraCheck"),apply=$("#lora_save");
  const ui={adapter:null,models:[],version:0};
  let saved=c.loraModel||"",suggested="";
  function info(){
    const m=ui.models.find(x=>x.name===select.value),a=ui.adapter;
    const label=m?matchLabels[compareLoRA(a,m)]:"Wybierz model";
    $("#loraMatch").textContent=[t(label),m?.meta?.arch,m?.meta?.width,m?.meta?.layers].filter(Boolean).join(" · ");
  }
  async function inspect(prefer){
    const seq=++ui.version,prev=prefer||select.value||saved;
    check.disabled=true;apply.disabled=true;
    const path=field.value.trim();
    let data;
    try{data=await api("/api/local/model-library",{json:{action:"lora",path}});}
    catch(e){data={items:(rep(S.self)?.models||[]).filter(m=>m.source==="local"),warning:e.message};}
    if(!field.isConnected||seq!==ui.version)return;
    const a=ui.adapter=data.adapter;
    ui.checkedPath=path;ui.warning=data.warning;
    hint.textContent=data.warning||[a?.base,a?.arch,a?.width,a?.layers].filter(Boolean).join(" · ")||t("Brak wskazania modelu bazowego");
    const items=data.items||[];
    $("#loraAdapters").replaceChildren(...items.filter(m=>m.meta?.adapter).map(m=>new Option(m.name,m.path)));
    const rank=["base","arch","unknown","conflict"];
    ui.models=items.filter(m=>!m.meta?.adapter).sort((x,y)=>rank.indexOf(compareLoRA(a,x))-rank.indexOf(compareLoRA(a,y))||x.name.localeCompare(y.name));
    const options=ui.models.map(m=>{
      const match=compareLoRA(a,m),o=new Option(m.name+" · "+t(matchLabels[match]),m.name);
      o.disabled=match==="conflict";return o;
    });
    select.replaceChildren(new Option(t("Wybierz model"),""),...options);
    const matches=ui.models.filter(m=>compareLoRA(a,m)==="base");
    if(options.some(o=>o.value===prev&&!o.disabled))select.value=prev;
    else if(matches.length===1)select.value=matches[0].name;
    if(!query.value||query.value===suggested)query.value=suggested=a?.base||select.value||"";
    check.disabled=false;apply.disabled=false;info();
    $("#diskModels")?.repaint?.();
  }
  field.oninput=()=>{ui.checkedPath=null;ui.adapter=null;hint.textContent=t("Sprawdź metadane");};
  field.onchange=()=>inspect();check.onclick=()=>inspect();select.onchange=info;
  apply.onclick=async()=>{
    const enabled=$("#lora_on").checked;
    if(enabled&&ui.checkedPath!==field.value.trim())await inspect();
    if(enabled&&(!select.value||!field.value.trim()||!ui.adapter)){toast(ui.warning||t("Wybierz model i nakładkę LoRA"));return;}
    const m=ui.models.find(x=>x.name===select.value);
    if(enabled&&m&&compareLoRA(ui.adapter,m)!=="base"&&!confirm(t("Nie potwierdzono nazwy modelu bazowego. Zapisać mimo to?")))return;
    saved=select.value;
    await save({loraEnabled:enabled,loraExact:true,loraModel:saved,loraAdapter:field.value.trim()},"Zapisano ustawienia nakładki");
  };
  $("#loraSearch").onclick=async()=>{
    if(!query.value.trim()){query.focus();return;}
    const btn=$("#loraSearch");btn.disabled=true;result.textContent=t("Szukam na Hugging Face…");
    try{
      const data=await api("/api/hf/models?"+new URLSearchParams({search:query.value.trim(),sort:"downloads",limit:"40",library:"gguf"}));
      if(result.isConnected)result.innerHTML=data.length?hfTable(data,{tid:"loraHF"}):t("Nie znaleziono modeli");
    }catch(e){result.textContent=e.message;}finally{btn.disabled=false;}
  };
  query.onkeydown=e=>{if(e.key==="Enter")$("#loraSearch").click();};
  ui.inspect=inspect;
  ui.pick=m=>{field.value=m.path;inspect();$("#loraLocal").open=false;field.focus();};
  if(can("admin"))drawDiskModels(ui);else $("#loraLocal").hidden=true;
  const lastDownload=store.get("downloadNode",S.self);
  if(nodes().some(n=>n.id===lastDownload))$("#dlNode").value=lastDownload;
  $("#dlNode").onchange=()=>{store.set("downloadNode",$("#dlNode").value);updateDownloads();};
  $("#dlList").onComplete=()=>inspect();
  updateDownloads();inspect();
}
async function vPamiec(){
  $("#main").innerHTML=bannerHTML()+`<div class="card"><span class="small muted">Wczytywanie ustawień…</span></div>`;
  const c=await loadDevCfg(true)||{};
  if(TAB!=="pamiec") return;
  $("#main").innerHTML=bannerHTML()+`<div class="grid">
    <div class="card"><h3>Pamięć roju (RAG)</h3>
      <p class="small muted">Po każdej odpowiedzi czatu pytanie i odpowiedź trafiają do pamięci (po wycięciu haseł, kluczy, numerów kart i kont, PESEL, e-maili, telefonów i adresów IP). Przed odpowiedzią model dostaje pasujące fragmenty z pamięci.</p>
      <label class="check"><input type="checkbox" id="rag_on" ${c.ragEnabled?"checked":""}> Włącz pamięć roju</label>
      <label class="check"><input type="checkbox" id="rag_private" ${c.ragPrivate?"checked":""}> Tryb prywatny – nie zapisuj nowych rozmów w pamięci</label>
      <div class="row" style="margin-top:10px"><button class="b" id="rag_save">Zapisz</button><button class="b2 danger" id="rag_clear">Usuń całą pamięć</button></div>
      <div id="rag_entries" class="small muted" style="margin-top:10px">Wczytywanie wpisów…</div>
    </div>
    <div class="card"><h3>Douczanie (LoRA)</h3>
      <p class="small muted">Silnik llama.cpp wbudowany w aplikację nie ma jeszcze trenera nakładek LoRA. Rój przygotowuje dane do douczania z pamięci roju (plik JSONL do wytrenowania nakładki np. w PEFT/Unsloth na mocnym komputerze) i wczytuje gotową nakładkę .gguf do wskazanego modelu.</p>
      <label class="check"><input type="checkbox" id="lora_on" ${c.loraEnabled?"checked":""}> Używaj nakładki LoRA</label>
      <label for="lora_adapter">Plik nakładki LoRA (.gguf)</label>
      <input id="lora_adapter" value="${esc(c.loraAdapter||"")}" placeholder="pełna ścieżka na tym urządzeniu" list="loraAdapters">
      <datalist id="loraAdapters"></datalist>
      <button class="b2" id="loraCheck">Sprawdź metadane</button>
      <p class="small" role="status" id="loraHint"></p>
      <label for="lora_model">Model bazowy na tym urządzeniu</label>
      <select id="lora_model"></select>
      <p class="small muted" id="loraMatch"></p>
      <p class="small muted">Porównanie metadanych jest wskazówką. Wersję bazową sprawdź w opisie nakładki.</p>
      <div class="row" style="margin-top:10px"><button class="b" id="lora_save">Zapisz</button><button class="b2" id="lora_prepare">Przygotuj dane do douczania</button></div>
      <div id="lora_status" class="small muted"></div>
      <details class="loraPanel" id="loraLocal"><summary>Znajdź na dysku</summary><div id="diskModels"></div></details>
      <details class="loraPanel" id="loraOnline"><summary>Szukaj modeli GGUF na Hugging Face</summary>
       <div class="row"><input id="loraQuery" placeholder="Nazwa modelu lub autora"><button class="b" id="loraSearch">Szukaj</button></div>
       <div id="loraSearchResults"></div></details>
      <div class="loraPanel"><b>Monitor pobierania</b>
      <select id="dlNode" aria-label="Urządzenie">${nodes().map(n=>`<option value="${esc(n.id)}" ${n.id===S.self?"selected":""}>${esc(n.name)}</option>`).join("")}</select>
      <div id="dlList"></div></div>
    </div>
    <div class="card"><h3>Wyszukiwanie w internecie</h3>
      <label class="check"><input type="checkbox" id="web_on" ${c.webSearchEnabled?"checked":""}> Włącz wyszukiwanie w internecie</label>
      <label>Źródło</label><select id="web_provider"><option value="duckduckgo" ${(!c.webSearchProvider||c.webSearchProvider==="duckduckgo")?"selected":""}>DuckDuckGo</option><option value="searxng" ${c.webSearchProvider==="searxng"?"selected":""}>SearXNG</option><option value="brave" ${c.webSearchProvider==="brave"?"selected":""}>Brave</option></select>
      <label>Adres SearXNG (opcjonalnie)</label><input id="web_searx" value="${esc(c.searxUrl||"")}" placeholder="https://searxng.example/search">
      <div class="small muted">Brave wymaga zmiennej środowiskowej BRAVE_SEARCH_API_KEY na urządzeniu. Klucz nie jest zapisywany w panelu ani konfiguracji.</div>
      <div class="row" style="margin-top:10px"><button class="b" id="web_save">Zapisz</button></div>
    </div>
  </div>`;
  const drawEntries=async()=>{
    try{
      const d=await api("/api/local/rag"), list=(d.entries||[]).slice().sort((a,b)=>b.created-a.created);
      $("#rag_entries").innerHTML=list.length?`<div style="margin-bottom:6px">${list.length} wpisów</div>`+list.slice(0,100).map(x=>`<div style="border-top:1px solid var(--line);padding:6px 0;display:flex;gap:8px;align-items:flex-start"><div style="flex:1;white-space:pre-wrap" data-notr>${esc(x.text.length>400?x.text.slice(0,400)+"…":x.text)}</div><div class="small muted" style="flex:0 0 auto">${fmtT(x.created*1000)}</div><button class="b2" style="padding:2px 8px;flex:0 0 auto" data-del="${esc(x.id)}">🗑</button></div>`).join(""):"Brak wpisów";
      $("#rag_entries").querySelectorAll("[data-del]").forEach(b=>b.onclick=async()=>{
        const entry=list.find(x=>x.id===b.dataset.del);
        if(!entry||!await confirmRemoval(entry.text.slice(0,160),t("Usunąć wpis pamięci roju?"),t("Usuń wpis")))return;
        try{ await api("/api/local/rag/"+encodeURIComponent(b.dataset.del),{method:"DELETE"}); drawEntries(); }catch(e){ toast(e.message); } });
    }catch(e){ $("#rag_entries").textContent="Pamięć niedostępna: "+e.message; }
  };
  drawEntries();
  const save=async(fields,msg)=>{ try{ await patchDevCfg(fields,{config:c,version:deviceVersions.get(c)}); toast(msg); }catch(e){ toast(e.message); } };
  $("#rag_save").onclick=()=>save({ragEnabled:$("#rag_on").checked,ragPrivate:$("#rag_private").checked},"Zapisano ustawienia pamięci");
  $("#rag_clear").onclick=async()=>{ if(!confirm("Usunąć wszystkie wpisy pamięci roju?"))return; try{await api("/api/local/rag",{method:"DELETE"}); drawEntries();}catch(e){toast(e.message);} };
  initLoRA(c,save);
  $("#lora_prepare").onclick=async()=>{ try{const d=await api("/api/local/lora",{json:{model:$("#lora_model").value.trim()}}); $("#lora_status").textContent=`Dane gotowe: ${d.entries} wpisów → ${d.dataset}`;}catch(e){$("#lora_status").textContent=e.message;} };
  $("#web_save").onclick=()=>save({webSearchEnabled:$("#web_on").checked,webSearchProvider:$("#web_provider").value,searxUrl:$("#web_searx").value.trim()},"Zapisano ustawienia wyszukiwania");
}

// ---------- Czat ----------
let CHAT = [];
let CHAT_FILES = [];
let chatBusy = false, chatAbort = null;
let chatDragDepth = 0;
const CHAT_FILE_MAX = 64 * 1024 * 1024;        // audio/wideo dla trybów twórczych bywa większe
const CHAT_FILES_TOTAL_MAX = 128 * 1024 * 1024;
const CHAT_TEXT_EXTS = new Set(["txt","md","csv","json","xml","yaml","yml","log","py","js","ts","tsx","jsx","html","css","go","java","kt","rs","c","h","cpp","sh","sql","toml","ini","cfg","conf","diff","patch"]);
// Cała rozmowa w IndexedDB przeglądarki (localStorage mieści tylko kilka MB – dawniej zapisywane było 80 ostatnich wiadomości).
const chatDB={
  open(){ return this.p||(this.p=new Promise((res,rej)=>{ const r=indexedDB.open("iamtheswarm",1); r.onupgradeneeded=()=>r.result.createObjectStore("kv"); r.onsuccess=()=>res(r.result); r.onerror=()=>rej(r.error); })); },
  async get(k){ const db=await this.open(); return new Promise((res,rej)=>{ const q=db.transaction("kv").objectStore("kv").get(k); q.onsuccess=()=>res(q.result); q.onerror=()=>rej(q.error); }); },
  async set(k,v){ const db=await this.open(); return new Promise((res,rej)=>{ const t=db.transaction("kv","readwrite"); t.objectStore("kv").put(v,k); t.oncomplete=()=>res(); t.onerror=()=>rej(t.error); t.onabort=()=>rej(t.error); }); }
};
function saveChat(){ Desk.save(); }
function chatFileKind(file){
  const ext=file.name.split(".").pop().toLowerCase();
  if(["image/png","image/jpeg","image/webp","image/gif"].includes(file.type)) return "image";
  if(file.type.startsWith("text/")||["application/json","application/xml","application/yaml"].includes(file.type)||CHAT_TEXT_EXTS.has(ext)) return "text";
  if(file.type.startsWith("audio/")||file.type.startsWith("video/")) return "media"; // dla trybów muzyka / wideo
  return "";
}
function vCzat(){
  $("#main").innerHTML = bannerHTML()+`<div class="card" id="chatCard" style="position:relative">
  ${Desk.toolbar()}
  <div id="chatDropOverlay" class="chat-drop-overlay hidden" aria-live="polite"><div><strong>Upuść pliki, aby dodać je do wiadomości</strong><span>Obrazy, pliki tekstowe i kodu, audio i wideo · możesz też wkleić ze schowka (Ctrl+V)</span></div></div>
  <details class="chatSettings"><summary>Model · ${esc(t(CHAT_MODES.find(m=>m.id===Desk.current.mode)?.name||"Czat"))} · ${esc(t("Ustawienia"))}</summary>
  <div class="row" style="margin-bottom:8px">
    <div style="flex:2"><label>Model</label><select id="chatModel"></select></div>
    <div style="flex:2"><label>Pliki z narzędzi zapisuj na</label><select id="chatSave"></select></div>
    <div style="flex:1;align-self:flex-end;display:flex;gap:6px"><button class="b2" id="toolBtn">🔧 Narzędzie</button><button class="b2" id="squeezeBtn" title="Zastąp starszą część rozmowy streszczeniem – oryginał zostaje do odczytu">🗜 Kompresuj</button><button class="b2" id="clearBtn">Wyczyść</button></div>
  </div>
  <label class="check" style="margin-top:0"><input type="checkbox" id="chatStrict" ${store.get("chatStrict",false)?"checked":""}> Tylko pełny model (nie schodź do mniejszego, czekaj na mocniejsze urządzenia)</label>
  <label class="check" style="margin-top:0"><input type="checkbox" id="chatThink" ${store.get("chatThink",true)?"checked":""}> Pokazuj przebieg pracy i myślenie modelu (wczytywanie, urządzenia, rozumowanie)</label>
  <label class="check" style="margin-top:0"><input type="checkbox" id="chatShowDesc" ${store.get("chatShowDesc",false)?"checked":""}> Pokazuj opisy i transkrypcje załączników w rozmowie (model tekstowy dostaje je zawsze)</label>
  <label class="check" style="margin-top:0"><input type="checkbox" id="chatMulti" ${store.get("chatMulti",false)?"checked":""}> Zapytaj kilka modeli naraz i połącz odpowiedzi <a href="#" onclick="multiDialog();return false" class="small">(wybierz modele: <span id="multiList">${esc((store.get("multiModels",["swarm-chat","swarm-code"])).join(", "))}</span>)</a></label>
  <label class="check" style="margin-top:0"><input type="checkbox" id="chatWeb" ${store.get("chatWeb",false)?"checked":""}> Wyszukaj w internecie i dołącz źródła do odpowiedzi</label>

  <div id="chatModes" style="display:flex;flex-wrap:wrap;gap:6px;margin-top:10px"></div>
  <div id="chatModeHint" class="small muted" style="margin-top:4px"></div>
  </details>
  <div class="chatlog-wrap" style="position:relative"><div id="chatlog" tabindex="0" aria-label="Czat"></div><button id="chatToBottom" class="chat-tobottom hidden" aria-label="Przewiń do najnowszej wiadomości">⬇ Najnowsze</button></div>
  <div id="chatAttachments" class="small" style="margin:8px 0"></div>
  <input type="file" id="chatFileInput" class="hidden" multiple accept="image/png,image/jpeg,image/webp,image/gif,audio/*,video/*,text/*,.txt,.md,.csv,.json,.xml,.yaml,.yml,.log,.py,.js,.ts,.tsx,.jsx,.html,.css,.go,.java,.kt,.rs,.c,.h,.cpp,.sh,.sql,.toml,.ini,.cfg,.conf,.diff,.patch">
  <div class="row" style="margin-top:8px;align-items:flex-end">
    <textarea id="chatIn" style="flex:6;min-height:56px" placeholder="Napisz wiadomość… (Enter – wyślij, Shift+Enter – nowa linia)"></textarea>
    <div style="flex:1;display:flex;flex-direction:column;gap:6px"><button class="b2" id="chatAttachBtn" aria-label="Załącz pliki">📎 Załącz</button><button class="b" id="sendBtn">Wyślij</button><button class="b2 hidden" id="stopBtn">Zatrzymaj</button></div>
  </div></div>`;
  initLog(); Desk.bind();
  updChatModels(true);
  $("#chatSave").innerHTML = saveOptions(store.get("chatSave",""));
  $("#chatSave").onchange = e=>store.set("chatSave", e.target.value);
  $("#chatModel").onchange = e=>store.set("chatModel", e.target.value);
  $("#chatStrict").onchange = e=>store.set("chatStrict", e.target.checked);
  $("#chatThink").onchange = e=>{ store.set("chatThink", e.target.checked); drawChat(); };
  $("#chatShowDesc").onchange = e=>{ store.set("chatShowDesc", e.target.checked); drawChat(); };
  $("#chatMulti").onchange = e=>store.set("chatMulti", e.target.checked);
  $("#chatWeb").onchange = e=>store.set("chatWeb", e.target.checked);
  $("#sendBtn").onclick = sendChat;
  $("#chatAttachBtn").onclick=()=>$("#chatFileInput").click();
  $("#chatFileInput").onchange=e=>{ addChatFiles(e.target.files); e.target.value=""; };
  chatDragDepth=0;
  const card=$("#chatCard"), overlay=$("#chatDropOverlay");
  const hasDraggedFiles=e=>e.dataTransfer&&Array.from(e.dataTransfer.types||[]).includes("Files");
  card.addEventListener("dragenter",e=>{
    if(!hasDraggedFiles(e))return;
    e.preventDefault(); chatDragDepth++;
    overlay.classList.remove("hidden");
  });
  card.addEventListener("dragover",e=>{
    if(!hasDraggedFiles(e))return;
    e.preventDefault();
    e.dataTransfer.dropEffect="copy";
  });
  card.addEventListener("dragleave",e=>{
    if(!hasDraggedFiles(e))return;
    chatDragDepth=Math.max(0,chatDragDepth-1);
    if(chatDragDepth===0)overlay.classList.add("hidden");
  });
  card.addEventListener("drop",e=>{
    if(!hasDraggedFiles(e))return;
    e.preventDefault(); chatDragDepth=0; overlay.classList.add("hidden");
    if(chatBusy){toast("Poczekaj na zakończenie wysyłania bieżącej wiadomości");return;}
    addChatFiles(e.dataTransfer.files);
  });
  $("#stopBtn").onclick = ()=>Desk.stop();
  $("#clearBtn").onclick = ()=>{ if(!confirm("Wyczyścić tę rozmowę?"))return; CHAT.length=0; CHAT_FILES=[]; saveChat(); drawChat(); drawChatAttachments(); };
  $("#squeezeBtn").onclick = squeezeNow;
  $("#toolBtn").onclick = ()=>toolDialog(true);
  $("#chatIn").onkeydown = e=>{ if(e.key==="Enter"&&!e.shiftKey&&!e.isComposing){ e.preventDefault(); sendChat(); } };
  drawChat();
  drawChatAttachments();
  drawChatModes();
  // wklejanie ze schowka: obrazy i pliki trafiają do załączników, tekst wkleja się normalnie
  $("#chatIn").addEventListener("paste",e=>{
    const cd=e.clipboardData; if(!cd) return;
    const files=[...(cd.files||[])];
    if(!files.length) for(const it of cd.items||[]) if(it.kind==="file"){ const f=it.getAsFile(); if(f) files.push(f); }
    if(!files.length) return;
    const named=files.map((f,i)=>f.name&&f.name!=="image.png"?f:new File([f],`schowek-${new Date().toISOString().slice(11,19).replace(/:/g,"")}-${i+1}.${(f.type.split("/")[1]||"png").replace("jpeg","jpg")}`,{type:f.type}));
    if(!cd.getData("text/plain")) e.preventDefault();
    addChatFiles(named); toast(named.length===1?"Wklejono plik ze schowka":"Wklejono pliki ze schowka: "+named.length);
  });
}
const CHAT_MODES=[
 {id:"chat",icon:"💬",name:"Czat",hint:"Rozmowa i analiza – model językowy"},
 {id:"text",icon:"✍️",name:"Teksty",hint:"Pisanie, redakcja, tłumaczenie, streszczanie"},
 {id:"multimodal",icon:"🧩",name:"Multimodalny",hint:"Tekst + obrazy (i inne media) – model multimodalny"},
 {id:"image",icon:"🖼",name:"Obraz",hint:"Tworzenie i edycja obrazów – opis w polu, opcjonalnie obraz w załączniku"},
 {id:"video",icon:"🎬",name:"Wideo",hint:"Tworzenie i edycja wideo – opis w polu, opcjonalnie obraz/klip w załączniku"},
 {id:"music",icon:"🎵",name:"Muzyka",hint:"Tworzenie i edycja muzyki (ACE-Step, YuE2 Studio…) – opis/tekst w polu"}
];
function multiDialog(){
  const cur=store.get("multiModels",["swarm-chat","swarm-code"]);
  const opts=[["swarm-chat","najlepszy do rozmowy"],["swarm-code","najlepszy do kodu"],["swarm-vision","multimodalny"]].concat(allModels().map(m=>[m.name,fmtB(m.size||0)]));
  modal(`<h3>Kilka modeli naraz</h3><p class="small muted">To samo pytanie trafi do każdego zaznaczonego modelu – rój rozłoży je na różne urządzenia. Potem jeden model połączy odpowiedzi w najlepszą.</p>
   <div style="max-height:40vh;overflow:auto">${opts.map(([v,n])=>`<label class="check"><input type="checkbox" class="mmsel" value="${esc(v)}" ${cur.includes(v)?"checked":""}> ${esc(v)} <span class="muted small">${esc(n)}</span></label>`).join("")}</div>
   <label>Odpowiedzi łączy</label><select id="mmComb">${[["swarm-chat","najlepszy model do rozmowy"],["","nie łącz – pokaż osobno"]].concat(allModels().map(m=>[m.name,m.name])).map(([v,n])=>`<option value="${esc(v)}" ${store.get("multiCombine","swarm-chat")===v?"selected":""}>${esc(n)}</option>`).join("")}</select>
   <div style="display:flex;gap:8px;margin-top:12px"><button class="b" onclick="const v=[...document.querySelectorAll('.mmsel:checked')].map(x=>x.value).slice(0,6);if(v.length<2){toast('Zaznacz co najmniej 2 modele');return;}store.set('multiModels',v);store.set('multiCombine',$('#mmComb').value);store.set('chatMulti',true);closeModal();vCzat()">Zapisz</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
}
function drawChatModes(){
  const box=$("#chatModes"); if(!box) return;
  const cur=Desk.current.mode;
  const tools=allTools();
  $("#chatCard summary").textContent=t("Model")+" · "+t(CHAT_MODES.find(m=>m.id===cur)?.name||"Czat")+" · "+t("Ustawienia");
  box.innerHTML=CHAT_MODES.map(m=>{ const needTool=["image","video","music"].includes(m.id); const ok=!needTool||tools.some(t=>t.purpose===m.id&&t.ready.length);
    return `<button class="${m.id===cur?"b":"b2"}" style="padding:5px 11px" title="${esc(m.hint)}${ok?"":" – brak narzędzia w roju"}" onclick="Desk.current.mode='${m.id}';Desk.put(Desk.current);drawChatModes()">${m.icon} ${esc(m.name)}${ok?"":" ⚠"}</button>`; }).join("");
  const m=CHAT_MODES.find(x=>x.id===cur)||CHAT_MODES[0];
  const needTool=["image","video","music"].includes(m.id), ok=!needTool||tools.some(t=>t.purpose===m.id);
  const miss=ok&&needTool&&!tools.some(t=>t.purpose===m.id&&t.ready.length)?tools.find(t=>t.purpose===m.id&&t.missing):null;
  $("#chatModeHint").innerHTML=esc(m.hint)+(ok?"":` · <span style="color:var(--warn)">żadne urządzenie nie ma narzędzia do tego trybu – dodaj je w zakładce <a href="#" onclick="goTab('narzedzia');return false">Narzędzia</a></span>`)
    +(miss?` · <span style="color:var(--warn)">narzędzie „${esc(miss.title||miss.name)}” jest dodane, ale brakuje programu – zainstaluj ${esc(miss.missing)} w <a href="#" onclick="goTab('narzedzia');return false">Narzędzia → Programy</a></span>`:"");
  const ta=$("#chatIn"); if(ta) ta.placeholder={image:"Opisz obraz do stworzenia albo zmianę w załączonym obrazie…",video:"Opisz film do stworzenia…",music:"Opisz utwór (styl, nastrój) albo wpisz tekst piosenki…",text:"Co napisać, poprawić albo przetłumaczyć?"}[m.id]||"Napisz wiadomość… (Enter – wyślij, Shift+Enter – nowa linia)";
}
function addChatFiles(files){
  if(chatBusy){toast("Poczekaj na zakończenie wysyłania bieżącej wiadomości");return;}
  for(const file of files){
    const kind=chatFileKind(file);
    if(!kind){toast(`Nieobsługiwany typ pliku: ${file.name}`);continue;}
    if(file.size>(kind==="media"?CHAT_FILE_MAX:8*1024*1024)){toast(`${file.name}: maksymalny rozmiar to ${kind==="media"?"64":"8"} MB`);continue;}
    const total=CHAT_FILES.reduce((n,x)=>n+x.file.size,0);
    if(total+file.size>CHAT_FILES_TOTAL_MAX){toast("Łączny rozmiar załączników może wynosić maksymalnie 128 MB");break;}
    CHAT_FILES.push({file,kind});
  }
  drawChatAttachments();
}
function drawChatAttachments(){
  const box=$("#chatAttachments"); if(!box)return;
  box.innerHTML=CHAT_FILES.length?`<div class="muted" style="margin-bottom:4px">Załączniki · obrazy oraz pliki tekstowe/kodu</div>`+
    CHAT_FILES.map((x,i)=>`<span class="badge" style="display:inline-flex;align-items:center;gap:6px;margin:2px">${x.kind==="image"?"🖼":x.kind==="media"?"🎞":"📄"} ${esc(x.file.name)} · ${fmtB(x.file.size)} <button class="b2" style="padding:0 5px" aria-label="Usuń ${esc(x.file.name)}" onclick="removeChatFile(${i})">×</button></span>`).join(""):"";
}
function removeChatFile(index){ CHAT_FILES.splice(index,1); drawChatAttachments(); }
function saveOptions(sel){
  const opts=[["","wg ustawień klastra"],["origin","to urządzenie (z którego zlecam)"],["worker","urządzenie, które liczyło"]];
  for(const n of nodes()) opts.push([n.id,"urządzenie: "+n.name]);
  return opts.map(([v,l])=>`<option value="${esc(v)}" ${v===sel?"selected":""}>${esc(l)}</option>`).join("");
}
function updChatModels(force){
  const sel=$("#chatModel"); if(!sel) return;
  if(!force && document.activeElement===sel) return;
  const cur = store.get("chatModel","auto");
  const ms = allModels();
  const html = `<option value="auto">auto – najlepszy dostępny</option><option value="swarm-auto" ${cur==="swarm-auto"?"selected":""}>🧠 rój dobiera model(e) do zadania</option>`+ms.map(m=>`<option value="${esc(m.name)}" ${m.name===cur?"selected":""}>${esc(m.name)}${m.size?" ("+fmtB(m.size)+")":""}${m.loaded?" ●":""}</option>`).join("");
  if(sel.dataset.h!==html){ sel.innerHTML=html; sel.dataset.h=html; sel.value = ms.some(m=>m.name===cur)||cur==="swarm-auto"?cur:"auto"; }
  // karty zadań narzędzi w czacie
  let changed=false;
  for(const m of CHAT){ if(m.toolJob){ const j=S.state.jobs[m.toolJob]; if(j && m.status!==j.status+":"+(j.files||[]).length+":"+Math.round(j.progress||0)){ m.status=j.status+":"+(j.files||[]).length+":"+Math.round(j.progress||0); changed=true;
    // wynik albo błąd zapisany w rozmowie – zadania znikają ze stanu roju, a model ma o nich wiedzieć
    if(["done","failed","cancelled"].includes(j.status)){ m.job={title:j.title,status:j.status,error:j.error||"",files:(j.files||[]).length}; } } } }
  if(changed){ drawChat(); saveChat(); }
}
function fileButtons(fid){
  const f=S&&S.state.files[fid]; if(!f) return "";
  const isAudio=/\.(wav|mp3|flac|ogg|m4a|opus)$/i.test(f.name), isImg=/\.(png|jpe?g|webp|gif)$/i.test(f.name), isVid=/\.(mp4|webm|mkv)$/i.test(f.name);
  const url = `/api/files/${f.id}/view?key=${encodeURIComponent(KEY)}`;
  return `<div style="margin:6px 0"><b>${esc(f.name)}</b> <span class="muted small">${fmtB(f.size)} · na: ${(f.replicas||[]).map(nodeName).join(", ")}${(f.targets||[]).filter(t=>!(f.replicas||[]).includes(t)).length?" · kopiowanie…":""}</span><br>
   ${isAudio?`<audio controls preload="none" src="${url}" style="width:100%;max-width:420px"></audio><br>`:""}
   ${isImg?`<img src="${url}" style="max-width:320px;border-radius:8px"><br>`:""}
   ${isVid?`<video controls preload="none" src="${url}" style="max-width:420px"></video><br>`:""}
   <a class="b2" style="display:inline-block;text-decoration:none;color:var(--text);padding:5px 10px;border-radius:8px;border:1px solid var(--line)" href="/api/files/${f.id}/download?key=${encodeURIComponent(KEY)}">⬇ Pobierz</a>
   <button class="b2" onclick="saveFileTo('${f.id}')">💾 Zapisz na urządzeniu…</button></div>`;
}
// chatNewBelow – pokaż/ukryj pływający przycisk „⬇ Najnowsze"
function chatNewBelow(show){ const b=$("#chatToBottom"); if(b) b.classList.toggle("hidden", !show); }
// kroki pracy nad odpowiedzią (wczytywanie modelu, urządzenia, przeniesienia) – kolejne stany procentowe
// tego samego wczytywania zastępują poprzedni wpis zamiast mnożyć listę
function chatStep(m,s){
  m.steps=m.steps||[]; const last=m.steps[m.steps.length-1];
  const k=x=>x.replace(/\d+%.*$/,"");
  if(last&&/^wczytuję model/.test(s)&&k(last.s)===k(s)) last.s=s; else m.steps.push({t:Date.now(),s});
}
// odpowiedź modelu może zawierać myślenie w znacznikach <think>…</think> – wydzielamy je
function splitThink(m){
  let c=m.content||"", th=m.think||"";
  c=c.replace(/<think>([\s\S]*?)(<\/think>|$)/g,(_,x)=>{ th+=(th?"\n":"")+x; return ""; }).replace(/^\s+/,"");
  return [c,th];
}
function thinkHTML(m,th){
  if(!store.get("chatThink",true)||m.role!=="assistant") return "";
  const steps=m.steps||[];
  if(!steps.length&&!th) return "";
  const live=m.pending&&!(m.content||"").replace(/<think>[\s\S]*$/,"").trim();
  return `<details class="think" data-k="think-${m.at||CHAT.indexOf(m)}"${live?" open":""}><summary class="small">💭 Przebieg${th?" i myślenie modelu":""}${live?" (na żywo)":""}</summary>${steps.length?`<div class="small muted" style="margin:4px 0">${steps.map(x=>`<div>${new Date(x.t).toLocaleTimeString("pl-PL")} · ${esc(x.s)}</div>`).join("")}</div>`:""}${th?`<div class="thinktext" data-notr>${esc(th)}</div>`:""}</details>`;
}
function chatMsgHTML(m){
    if(m.role==="summary") return `<div class="msg summary">🗜 <b>Streszczenie wcześniejszej części rozmowy</b> <span class="small muted">· ${m.count} wiadomości · ${fmtT(m.at)}${m.model?" · "+esc(m.model):""}</span>\n<span data-notr>${esc(m.content)}</span></div>`;
    if(m.toolJob){
      const j=S&&S.state.jobs[m.toolJob];
      if(!j) return `<div class="msg assistant">Zadanie narzędzia (usunięte z listy)</div>`;
      const tp=allTools().find(t=>t.name===j.tool);
      return `<div class="msg assistant"><b>${PURPOSE_ICON[tp&&tp.purpose]||"🔧"} ${esc(j.title)}</b> <span class="pill st-${j.status}">${statusPL[j.status]||j.status}</span>
       ${j.status==="running"?`<div class="bar"><i style="width:${(j.progress||0).toFixed(0)}%"></i></div><div class="small muted">${esc(nodeName(j.node))} · ${(j.progress||0).toFixed(0)}%</div>`:""}
       ${j.note?`<div class="small muted">${esc(j.note)}</div>`:""}
       ${j.error?`<div class="small" style="color:var(--err)">${esc(j.error)}</div>`:""}
       ${(j.files||[]).map(fileButtons).join("")}</div>`;
    }
    const showDesc=store.get("chatShowDesc",false);
    const files=(m.files||[]).map(f=>`<div class="small" style="margin-top:5px"><a href="/api/files/${encodeURIComponent(f.id)}/view?key=${encodeURIComponent(KEY)}" target="_blank" rel="noopener" title="Otwórz załącznik">📎 ${esc(f.name)} · ${fmtB(f.size)}</a>${f.missing?' <span class="muted">(niedostępny)</span>':''}${showDesc&&f.desc?`<div class="small muted" data-notr style="margin-top:3px;white-space:pre-wrap;border-left:2px solid var(--line);padding-left:8px">${esc(f.desc)}</div>`:""}</div>`).join("");
    const multi=(m.multi||[]).length?`<details data-k="multi-${CHAT.indexOf(m)}" style="margin-top:8px"><summary class="small">Odpowiedzi poszczególnych modeli (${m.multi.length})</summary>${m.multi.map(x=>`<div style="border-top:1px solid var(--line);margin-top:6px;padding-top:6px"><div class="small"><b>${esc(x.model)}</b>${x.node?" · "+esc(x.node):""} · ${(x.seconds||0).toFixed(1)} s</div><div style="white-space:pre-wrap">${x.error?`<span style="color:var(--err)">${esc(x.error)}</span>`:`<span data-notr>${esc(x.text)}</span>`}</div></div>`).join("")}</details>`:"";
    const [content,th]=m.role==="assistant"?splitThink(m):[m.content,""];
    const web=(m.web&&m.web.results||[]).length?`<details style="margin-top:8px"><summary class="small">Źródła z internetu (${m.web.results.length})</summary>${m.web.results.map(x=>`<div style="border-top:1px solid var(--line);margin-top:6px;padding-top:6px"><a href="${esc(x.url)}" target="_blank" rel="noopener noreferrer">${esc(x.title||x.url)}</a>${x.snippet?`<div class="small muted">${esc(x.snippet)}</div>`:""}<div class="small muted">${esc(x.source||m.web.provider||"")}</div></div>`).join("")}</details>`:"";
    return `<div class="msg ${m.role}">${thinkHTML(m,th)}<span data-notr>${esc(content)}</span>${files}${multi}${web}${m.meta?`<div class="meta">${esc(m.meta)}</div>`:""}</div>`;
}
async function uploadChatFile(item,signal){
  if(item.uploaded)return item.uploaded;
  const r=await fetch("/api/upload?name="+encodeURIComponent(item.file.name),{method:"POST",signal,headers:{"Authorization":"Bearer "+KEY},body:item.file});
  const data=await r.json().catch(()=>({}));
  if(!r.ok) throw new Error(data.error&&data.error.message||`Nie udało się wysłać ${item.file.name} (HTTP ${r.status})`);
  item.uploaded={id:data.id,name:data.name,size:data.size,kind:item.kind,mime:item.file.type||""};
  if(item.file.size<=16*1024*1024) ATT_CACHE.set(data.id,item.file); // ten plik mamy już w przeglądarce
  return item.uploaded;
}
const ATT_CACHE=new Map(); // id → Blob (załączniki tej sesji – bez ponownego pobierania przy każdej wiadomości)
async function chatFileBlob(id,signal){
  if(ATT_CACHE.has(id)) return ATT_CACHE.get(id);
  let last="";
  for(let i=0;i<3;i++){ // wpis pliku może jeszcze wędrować do tego urządzenia – krótko ponawiamy
    const r=await fetch(`/api/files/${encodeURIComponent(id)}/view?key=${encodeURIComponent(KEY)}`,{signal});
    if(r.ok){ const b=await r.blob(); if(b.size<=16*1024*1024) ATT_CACHE.set(id,b); return b; }
    const j=await r.json().catch(()=>null);
    last=(j&&j.error&&j.error.message)||(r.status===503?"żadne urządzenie z kopią pliku nie jest teraz dostępne":`HTTP ${r.status}`);
    if(r.status!==404&&r.status!==503) break;
    await new Promise(ok=>setTimeout(ok,1000));
  }
  throw new Error(last);
}
function base64Of(buffer){
  const bytes=new Uint8Array(buffer); let binary="";
  for(let i=0;i<bytes.length;i+=0x8000) binary+=String.fromCharCode(...bytes.subarray(i,i+0x8000));
  return btoa(binary);
}
// chatModelVision – czy wybrany model rozumie obrazy (model multimodalny / swarm-vision).
function chatModelVision(model){
  if(model==="swarm-vision") return true;
  if(["auto","swarm-chat","swarm-code","swarm-embedding","swarm-auto"].includes(model)) return false;
  const m=allModels().find(x=>x.name===model); return !!(m&&m.vision);
}
// ensureFileDesc – leniwie tworzy i zapamiętuje w rozmowie opis/transkrypcję załącznika, którego
// model tekstowy nie przetworzy (obraz → model wizyjny, audio/wideo → transkrypcja whisper).
// Dzięki temu rozmowa zachowuje ciągłość po przełączeniu na model tekstowy, a obraz zostaje w historii.
async function ensureFileDesc(f,signal){
  if(f.desc) return f.desc;
  f.descErr="";
  try{
    const blob=await chatFileBlob(f.id,signal);
    if(f.kind==="image"){
      const url=`data:${f.mime||blob.type||"image/png"};base64,${base64Of(await blob.arrayBuffer())}`;
      const r=await fetch("/v1/chat/completions",{method:"POST",signal,headers:{"Content-Type":"application/json","Authorization":"Bearer "+KEY},body:JSON.stringify({model:"swarm-vision",stream:false,messages:[
        {role:"system",content:"Describe the image in full detail for someone who cannot see it: what it shows, every piece of visible text (transcribe it exactly), numbers, charts, layout and details that could matter later. Only the description. Write in "+LANG_NAME()+"."},
        {role:"user",content:[{type:"text",text:"Opisz ten obraz."},{type:"image_url",image_url:{url}}]}
      ]})});
      const d=await r.json(); if(!r.ok) throw new Error((d.error&&d.error.message)||("HTTP "+r.status));
      f.desc=((d.choices&&d.choices[0]&&d.choices[0].message&&d.choices[0].message.content)||"").trim();
    }else if(f.kind==="media"){
      const fd=new FormData(); fd.append("file",blob,f.name||"audio"); if(I18N.lang) fd.append("language",I18N.lang);
      const r=await fetch("/v1/audio/transcriptions",{method:"POST",signal,headers:{"Authorization":"Bearer "+KEY},body:fd});
      const d=await r.json(); if(!r.ok) throw new Error((d.error&&d.error.message)||("HTTP "+r.status));
      f.desc=(d.text||"").trim();
    }
    if(f.desc) saveChat();
    return f.desc;
  }catch(e){ if(e.name==="AbortError") throw e; f.descErr=e.message; return ""; }
}
async function chatRequestMessages(signal,model,thread){
  const CHAT=thread.messages, out=[];
  const project=Desk.context(thread);
  if(project)out.push({role:"system",content:project});
  const vis=chatModelVision(model);
  let lastUser=-1; CHAT.forEach((m,i)=>{ if(m.role==="user") lastUser=i; });
  const sum=[...CHAT].reverse().find(m=>m.role==="summary"&&!m.compressed);
  if(sum) out.push({role:"system",content:"Summary of the earlier part of this conversation (older messages were compressed):\n"+sum.content});
  for(const [i,m] of CHAT.entries()){
    if(m.compressed||m.pending||!["user","assistant"].includes(m.role))continue;
    if(m.toolJob){ // zadanie narzędzia (obraz, muzyka…) – model wie, co się stało, także o błędach
      const j=m.job||(S&&S.state.jobs[m.toolJob]&&{title:S.state.jobs[m.toolJob].title,status:S.state.jobs[m.toolJob].status,error:S.state.jobs[m.toolJob].error||"",files:(S.state.jobs[m.toolJob].files||[]).length});
      if(j&&["done","failed","cancelled"].includes(j.status)) out.push({role:"assistant",content:j.status==="done"?`[Tool job “${j.title}”: done, files: ${j.files}]`:j.status==="cancelled"?`[Tool job “${j.title}”: cancelled]`:`[Tool job “${j.title}” failed: ${j.error}]`});
      continue;
    }
    const failure=m.role==="assistant"&&(m.meta||"").startsWith("⚠ ")?m.meta.slice(2):"";
    if(m.err){ out.push({role:"assistant",content:`[Model error – no answer was produced: ${failure||"unknown error"}]`}); continue; }
    let text=m.role==="assistant"?splitThink(m)[0]:(m.content||""); const images=[]; // myślenie nie wraca do modelu
    if(failure) text+=`\n\n[Answer interrupted: ${failure}]`;
    for(const f of m.files||[]){
      if(f.kind==="media"){
        // audio/wideo: żaden model czatu nie przetworzy pliku wprost – wstaw transkrypcję (z pamięci rozmowy)
        const d=await ensureFileDesc(f,signal);
        text += d ? `\n\n[Transcript of attachment “${f.name}”:\n${d}\n]`
                  : `\n\n[Attachment “${f.name}” (audio/video, ${fmtB(f.size)}) could not be processed${f.descErr?": "+f.descErr:""}]`;
        continue;
      }
      if(f.kind==="image" && !vis){
        // model tekstowy: zamiast obrazu wstaw jego opis (zapamiętany w rozmowie); obraz zostaje w historii
        const d=await ensureFileDesc(f,signal);
        text += d ? `\n\n[Description of image “${f.name}”:\n${d}\n]`
                  : `\n\n[Image “${f.name}” could not be described${f.descErr?": "+f.descErr:""}]`;
        continue;
      }
      let blob;
      try{ blob=await chatFileBlob(f.id,signal); }
      catch(e){
        if(e.name==="AbortError") throw e;
        // brakujący załącznik nie blokuje rozmowy – pomijamy go i mówimy o tym
        f.missing=true; text+=`\n\n[Attachment “${f.name}” is unavailable]`;
        if(i===lastUser) toast(`Pominięto załącznik „${f.name}”: ${e.message}`,8000);
        continue;
      }
      if(f.kind==="image"){
        images.push({type:"image_url",image_url:{url:`data:${f.mime||blob.type||"image/png"};base64,${base64Of(await blob.arrayBuffer())}`}});
      }else{
        text+=`\n\n--- Attachment: ${f.name} ---\n${await blob.text()}\n--- End of attachment ---`;
      }
    }
    out.push({role:m.role,content:images.length?[{type:"text",text},...images]:text});
  }
  return out;
}
// ---------- kompresja rozmowy: starsza część zastąpiona streszczeniem, oryginał zostaje do odczytu ----------
const SQUEEZE_KEEP=4; // tyle ostatnich wiadomości zostaje zawsze w całości
// prompts for models are in English (every model understands it best); the answer language is the user's
const LANG_NAME=()=>({pl:"Polish",en:"English",zh:"Chinese (Simplified)",hi:"Hindi",es:"Spanish",fr:"French",uk:"Ukrainian"})[I18N.lang]||"English";
const SQUEEZE_PROMPT=()=>`You are compressing the earlier part of a conversation between a user and an AI assistant so the assistant can continue it with limited memory. Write a concise bullet-point summary in the language of the conversation (if unclear: ${LANG_NAME()}). Keep: facts about the user (name, preferences, hardware, plans), agreements and decisions, requests and their status (done / open), important numbers, names, file paths and key code fragments, errors of the model and tools and their causes. Skip greetings and repetitions. Do not add anything of your own. If you are given an existing summary, merge it with the new part into one summary.`;
function chatCtx(CHAT){ const a=[...CHAT].reverse().find(m=>m.ctx); return a?{ctx:a.ctx,tokens:a.tokens||0}:null; }
function chatNeedsSqueeze(CHAT){
  const c=chatCtx(CHAT); if(!c) return false;
  const after=CHAT.slice(CHAT.lastIndexOf([...CHAT].reverse().find(m=>m.ctx))+1).filter(m=>!m.compressed);
  const extra=after.reduce((n,m)=>n+(m.content||"").length,0)/3; // tokeny dopisane od ostatniego pomiaru (szacunek)
  return c.tokens+extra > c.ctx*0.7;
}
function squeezeLine(m){
  if(m.toolJob){ const j=m.job; return j?`[Tool job “${j.title}”: ${j.status==="done"?"done, files: "+j.files:j.status==="cancelled"?"cancelled":"error: "+j.error}]`:""; }
  const failure=m.role==="assistant"&&(m.meta||"").startsWith("⚠ ")?m.meta.slice(2):"";
  if(m.err) return `[Model error – no answer was produced: ${failure||"unknown error"}]`;
  const files=(m.files||[]).map(f=>` [attachment: ${f.name}]`).join("");
  return (m.role==="user"?"User: ":"Assistant: ")+(m.content||"")+files+(failure?` [answer interrupted: ${failure}]`:"");
}
async function squeezeChat(model,signal,upto,force,thread=Desk.current){
  const CHAT=thread.messages;
  const end=upto?CHAT.indexOf(upto):CHAT.length;
  const live=CHAT.slice(0,end<0?CHAT.length:end).filter(m=>!m.compressed&&!m.pending&&["user","assistant"].includes(m.role));
  const keep=force?Math.min(2,SQUEEZE_KEEP):SQUEEZE_KEEP;
  let cand=live.slice(0,Math.max(0,live.length-keep));
  if(!cand.length) return false;
  const known=(upto&&upto._ctx)||(chatCtx(CHAT)||{}).ctx||4096;
  let limit=Math.max(1200,known*1.6); // znaki na jedną porcję do streszczenia (≈ połowa kontekstu)
  let prev=[...CHAT].reverse().find(m=>m.role==="summary"&&!m.compressed);
  while(cand.length){
    const batch=[]; let size=0;
    while(cand.length && (batch.length===0 || size+squeezeLine(cand[0]).length<=limit)){ const m=cand.shift(); batch.push(m); size+=squeezeLine(m).length; }
    const text=batch.map(squeezeLine).filter(Boolean).join("\n\n").slice(0,limit*1.2);
    const r=await fetch("/v1/chat/completions",{method:"POST",signal,headers:{"Content-Type":"application/json","Authorization":"Bearer "+KEY},
      body:JSON.stringify({model,stream:false,messages:[{role:"system",content:SQUEEZE_PROMPT()},{role:"user",content:(prev?"Existing summary:\n"+prev.content+"\n\n":"")+"Next part of the conversation:\n"+text}]})});
    const d=await r.json().catch(()=>({}));
    if(!r.ok){
      const msg=(d.error&&d.error.message)||("HTTP "+r.status);
      if(/za długa/.test(msg)&&limit>1200){ cand.unshift(...batch); limit=Math.max(1200,limit/2); continue; } // mniejsza porcja
      throw new Error(msg);
    }
    const sum=((d.choices&&d.choices[0]&&d.choices[0].message&&d.choices[0].message.content)||"").replace(/<think>[\s\S]*?<\/think>/g,"").trim();
    if(!sum) throw new Error("model zwrócił puste streszczenie");
    batch.forEach(m=>m.compressed=true);
    const count=batch.length+(prev?prev.count:0);
    if(prev) prev.compressed=true;
    const entry={role:"summary",content:sum,count,at:Date.now(),model:d.model||model};
    CHAT.splice(CHAT.indexOf(batch[batch.length-1])+1,0,entry);
    prev=entry; Desk.save(thread); if(thread===Desk.current)drawChat();
  }
  return true;
}
async function squeezeNow(){
  if(chatBusy) return;
  Desk.sending=Desk.current;
  chatBusy=true; chatAbort=new AbortController(); $("#sendBtn").disabled=true; $("#stopBtn").classList.remove("hidden");
  try{
    if(!(await squeezeChat($("#chatModel").value||"auto",chatAbort.signal,null,false))) toast(`Za mało wiadomości – ${SQUEEZE_KEEP} ostatnie zostają zawsze w całości`);
    else toast("Starsza część rozmowy skompresowana – oryginał jest pod „🗜 Skompresowane wiadomości”");
  }catch(e){ toast(e.name==="AbortError"?"Kompresję przerwano":"Kompresja nie powiodła się: "+e.message,7000); }
  chatBusy=false; chatAbort=null; Desk.sending=null; Desk.controls();
}
async function sendChat(){
  const thread=Desk.current, CHAT=thread.messages;
  if(chatBusy||CHAT.at(-1)?.pending)return;
  const input=$("#chatIn"),txt=input.value.trim(),files=CHAT_FILES;
  if(!txt&&!files.length)return;
  const mode=thread.mode, target=$("#chatSave").value, strict=$("#chatStrict").checked;
  const selectedModel=$("#chatModel").value||"auto";
  const isolated=Desk.project(thread)?.isolated;
  const paint=force=>{if(Desk.current===thread)drawChat(force);};
  Desk.sending=thread;
  chatBusy=true; Desk.controls(); $("#sendBtn").disabled=true; $("#stopBtn").classList.remove("hidden");
  chatAbort = new AbortController();
  $("#chatAttachBtn").disabled=true;
  let ans=null, userMessage=null;
  try{
    const attachments=[];
    for(const item of files) attachments.push(await uploadChatFile(item,chatAbort.signal));
    userMessage={role:"user",content:txt||"Przeanalizuj załączone pliki.",files:attachments};
    files.length=0;
    if(thread.draft.trim()===txt){thread.draft="";if(thread===Desk.current&&$("#chatIn"))$("#chatIn").value="";}
    if(thread===Desk.current)drawChatAttachments();
    userMessage.at=Date.now();
    CHAT.push(userMessage); Desk.save(thread); paint(true);
    if(!["image","video","music"].includes(mode) && attachments.some(a=>a.kind==="image") && /przer[oó]b|edytuj|zmie[nń]|popraw|retusz|usu[nń] z|dorysuj|przemaluj|w stylu/i.test(txt))
      toast("Model językowy opisze i przeanalizuje obraz, ale go nie przerobi. Do zmiany obrazu wybierz tryb „🖼 Obraz” (potrzebne narzędzie: zakładka Narzędzia).",9000);
    if(["image","video","music"].includes(mode)){
      // tryby twórcze: zadanie dla narzędzia roju o tym przeznaczeniu
      const params={prompt:[Desk.context(thread),txt].filter(Boolean).join("\n\n")};
      const img=attachments.find(a=>a.kind==="image")||attachments[0];
      if(img){ params.file=img.id; params.image=img.id; }
      const job=await api("/v1/swarm/tasks",{json:{purpose:mode,params,save_to:target,swarm:{strict}}});
      CHAT.push({role:"assistant",toolJob:job.id}); paint();
    } else if(store.get("chatMulti",false) && ["chat","text"].includes(mode)){
      // to samo pytanie do kilku modeli (różne urządzenia), potem jedna połączona odpowiedź
      const models=store.get("multiModels",["swarm-chat","swarm-code"]);
      const msgs=await chatRequestMessages(chatAbort.signal, models.every(chatModelVision)?"swarm-vision":"swarm-chat",thread);
      let webSearch=null;
      if(store.get("chatWeb",false)){
        webSearch=await api("/api/local/web-search?q="+encodeURIComponent(txt)).catch(()=>null);
        if(webSearch&&webSearch.results&&webSearch.results.length){
          msgs.unshift({role:"system",content:"Internet search results:\n"+webSearch.results.map((x,i)=>`${i+1}. ${x.title}\n${x.url}\n${x.snippet||""}`).join("\n\n")+"\nUse only relevant, cited sources."});
        }
      }
      ans={role:"assistant",content:"",meta:`pytam ${models.length} modele naraz…`}; CHAT.push(ans); paint();
      const t0=Date.now();
      const res=await fetch("/v1/swarm/multi",{method:"POST",signal:chatAbort.signal,headers:{"Content-Type":"application/json","Authorization":"Bearer "+KEY},body:JSON.stringify({models,messages:msgs,combine:store.get("multiCombine","swarm-chat"),swarm:{lang:I18N.lang}})});
      const d=await res.json(); if(!res.ok) throw new Error(d.error&&d.error.message||("HTTP "+res.status));
      ans.content=d.combined?d.combined.text:(d.answers.find(x=>!x.error)||{}).text||"";
      ans.web=webSearch;
      ans.multi=d.answers; ans.meta=`${d.combined?"połączone przez "+d.combined.model+" · ":""}${d.answers.length} modele · ${((Date.now()-t0)/1000).toFixed(1)} s`;
    } else {
    const hasImage=CHAT.some(m=>m.role==="user"&&!m.compressed&&(m.files||[]).some(f=>f.kind==="image"));
    let model=selectedModel;
    if(model==="auto"&&(hasImage||mode==="multimodal")) model="swarm-vision";
    const t0=Date.now();
    let nodesSeen=new Set(), runModel="";
    ans={role:"assistant",content:"",meta:"wysyłanie do roju…",pending:true}; CHAT.push(ans); paint();
    if(chatNeedsSqueeze(CHAT)){ // rozmowa zbliża się do granicy kontekstu – starsza część zastąpiona streszczeniem
      ans.meta="kompresuję starszą część rozmowy…"; paint();
      try{ await squeezeChat(model,chatAbort.signal,userMessage,false,thread); }
      catch(e){ if(e.name==="AbortError") throw e; toast("Nie udało się skompresować rozmowy: "+e.message,6000); }
      ans.meta="wysyłanie do roju…"; paint();
    }
    for(let attempt=0;;attempt++){
      const msgs=await chatRequestMessages(chatAbort.signal, model,thread);
      if(!isolated&&DEVCFG&&DEVCFG.ragEnabled&&userMessage){
        const rag=await api("/api/local/rag/search?q="+encodeURIComponent(userMessage.content||txt)).catch(()=>null);
        if(rag&&rag.entries&&rag.entries.length){
          const sp="Relevant information from the user's local swarm memory:\n"+rag.entries.map(x=>x.text).join("\n\n");
          msgs.unshift({role:"system",content:sp});
        }
      }
      if(store.get("chatWeb",false)){
        const webSearch=await api("/api/local/web-search?q="+encodeURIComponent(txt)).catch(()=>null);
        if(webSearch&&webSearch.results&&webSearch.results.length){
          ans.web=webSearch;
          msgs.unshift({role:"system",content:"Internet search results:\n"+webSearch.results.map((x,i)=>`${i+1}. ${x.title}\n${x.url}\n${x.snippet||""}`).join("\n\n")+"\nUse only relevant, cited sources."});
        }
      }
      if(mode==="text"){ const sp=`You are an editor and writer. You write, correct, shorten, translate and summarise texts. Keep the user's language (if unclear: ${LANG_NAME()}), take care of correctness and style. Return the finished text without unnecessary comments.`;
        if(msgs[0]&&msgs[0].role==="system") msgs[0].content=sp+"\n\n"+msgs[0].content; else msgs.unshift({role:"system",content:sp}); }
      const payload={model,messages:msgs,stream:true,swarm:{strict,lang:I18N.lang}};
      const body=JSON.stringify(payload);
      if(new TextEncoder().encode(body).length>30*1024*1024) throw new Error("Załączniki w tej rozmowie przekraczają limit 30 MB. Wyczyść rozmowę i spróbuj ponownie.");
      try{
        const r = await fetch("/v1/chat/completions",{method:"POST",signal:chatAbort.signal,headers:{"Content-Type":"application/json","Authorization":"Bearer "+KEY,"X-Swarm-Continue":"1"},body});
        if(!r.ok){ const e=await r.json().catch(()=>({})); throw new Error((e.error&&e.error.message)||("HTTP "+r.status)); }
        ans.jobId=r.headers.get("X-Swarm-Job");
        Desk.activeJob=ans;
        Desk.put(thread);
        const rd=r.body.getReader(), dec=new TextDecoder(); let buf="", finished=false;
        while(true){
          const {done,value}=await rd.read(); if(done) break;
          buf+=dec.decode(value,{stream:true});
          let i; while((i=buf.indexOf("\n\n"))>=0){
            const ev=buf.slice(0,i); buf=buf.slice(i+2);
            const line=ev.split("\n").find(l=>l.startsWith("data:")); if(!line) continue;
            const d=line.slice(5).trim(); if(d==="[DONE]"){finished=true; continue;}
            let o; try{o=JSON.parse(d)}catch(e){continue}
            if(o.error) throw new Error(o.error.message);
            const c=o.choices&&o.choices[0]; if(c&&c.delta&&c.delta.content) ans.content+=c.delta.content;
            if(c&&c.delta&&c.delta.reasoning_content) ans.think=(ans.think||"")+c.delta.reasoning_content;
            if(o.swarm&&o.swarm.node&&!nodesSeen.has(o.swarm.node)) chatStep(ans,"liczy na: "+o.swarm.node);
            if(o.swarm&&o.swarm.node) nodesSeen.add(o.swarm.node);
            if(o.swarm&&o.swarm.status&&o.swarm.status!==ans.status){ ans.status=o.swarm.status; chatStep(ans,o.swarm.status); }
            if(o.swarm&&o.swarm.ctx){ ans.ctx=o.swarm.ctx; ans.tokens=o.swarm.tokens||0; }
            if(o.swarm&&o.swarm.speed) ans.speed=o.swarm.speed;
            if(o.model) runModel=o.model;
            ans.meta=`${!ans.content&&ans.status?"⏳ "+ans.status+" · ":""}liczy: ${[...nodesSeen].join(" → ")||"…"}${runModel?" · "+runModel:""}`;
            if(thread===Desk.current)streamPaint(ans);
          }
        }
        if(!finished && ans.jobId)throw new TypeError("Stream interrupted");
        break;
      }catch(e){
        // A dropped stream can be followed via the existing job snapshot.
        if(e instanceof TypeError && ans.jobId && !chatAbort.signal.aborted){
          Desk.activeJob=null;Desk.sending=null;chatBusy=false;chatAbort=null;
          Desk.save(thread);Desk.controls();refresh();return;
        }
        // rozmowa nie mieści się w kontekście modelu – kompresujemy i próbujemy jeszcze raz
        if(e.name!=="AbortError" && attempt<2 && !ans.content && /za długa/.test(e.message)){
          const k=/kontekst: (\d+)/.exec(e.message); if(k) userMessage._ctx=+k[1];
          ans.meta="rozmowa nie mieści się w kontekście – kompresuję starszą część…"; paint();
          if(await squeezeChat(model,chatAbort.signal,userMessage,true,thread)){ ans.meta="wysyłanie do roju…"; paint(); continue; }
        }
        throw e;
      }
    }
    // pamięć roju: pytanie i odpowiedź (rdzeń wycina dane wrażliwe przed zapisem)
    if(!isolated&&DEVCFG&&DEVCFG.ragEnabled&&!DEVCFG.ragPrivate&&userMessage&&ans.content&&!ans.err){
      const q=(userMessage.content||txt||"").trim(), a=splitThink(ans)[0].trim();
      if(q&&a) api("/api/local/rag",{json:{text:"Pytanie: "+q.slice(0,4000)+"\nOdpowiedź: "+a.slice(0,8000),source:"czat · "+(runModel||model)}}).catch(()=>{});
    }
    const used=ans.ctx?` · kontekst ${Math.round(100*ans.tokens/ans.ctx)}% z ${ans.ctx}`:"";
    ans.meta=`${[...nodesSeen].join(" → ")||"rój"} · ${runModel||model} · ${((Date.now()-t0)/1000).toFixed(1)} s${speedText(ans.speed)}${nodesSeen.size>1?" · przeniesione w trakcie, dokończone":""}${used}`;
    }
  }catch(e){
    if(ans){ ans.meta="⚠ "+(e.name==="AbortError"?"zatrzymano":e.message); if(!ans.content) ans.err=true; }
    else if(userMessage){ CHAT.push({role:"assistant",content:"",meta:"⚠ "+e.message,err:true}); }
    else toast(e.name==="AbortError"?"Wysyłanie zatrzymano":e.message);
  }
  if(ans)delete ans.pending;
  Desk.activeJob=null;Desk.sending=null;
  chatBusy=false;chatAbort=null;
  Desk.save(thread);paint();Desk.controls();
}

// ---------- okno narzędzia (ACE-Step itp.) ----------
function toolDialog(fromChat){
  const tools=allTools();
  if(!tools.length){ toast("Żadne urządzenie nie ma narzędzi – dodaj je w zakładce Narzędzia."); goTab("narzedzia"); return; }
  modal(`<h3>Uruchom narzędzie w roju</h3>
   <label>Narzędzie</label><select id="tdTool">${tools.map(t=>`<option value="${esc(t.name)}">${t.ready.length?"":"⚠ "}${esc(t.title||t.name)} (${(t.ready.length?t.ready:t.nodes).map(nodeName).join(", ")})</option>`).join("")}</select>
   <div id="tdMiss"></div><div id="tdParams"></div>
   <label>Wyniki zapisz na</label><select id="tdSave">${saveOptions(store.get("chatSave",""))}</select>
   <div class="row" style="margin-top:14px"><button class="b" id="tdGo">Uruchom</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  const draw=()=>{ const t=tools.find(x=>x.name===$("#tdTool").value);
    $("#tdMiss").innerHTML=t.ready.length?"":`<div class="small" style="color:var(--warn);margin-top:6px">Na ${t.nodes.map(nodeName).join(", ")} brakuje programu tego narzędzia – zainstaluj ${esc(t.missing||"go")}: <a href="#" onclick="event.preventDefault();closeModal();goTab('narzedzia')">Narzędzia → Programy</a>. Zadanie poczeka, aż program będzie.</div>`;
    $("#tdParams").innerHTML=(t.params||[]).map(p=>{
      const id="tp_"+p.name;
      if(p.type==="textarea") return `<label>${esc(p.label||p.name)}</label><textarea id="${id}">${esc(p.default)}</textarea>`;
      if(p.type==="select") return `<label>${esc(p.label||p.name)}</label><select id="${id}">${(p.options||"").split("|").map(o=>`<option ${o===p.default?"selected":""}>${esc(o)}</option>`).join("")}</select>`;
      if(p.type==="file") return `<label>${esc(p.label||p.name)} (plik)</label><input type="file" id="${id}">`;
      if(p.type==="model") return `<label>${esc(p.label||p.name)} (model – zostanie dociągnięty, jeśli urządzenie go nie ma)</label><select id="${id}">${allModelFiles().map(m=>`<option ${m.name===p.default?"selected":""}>${esc(m.name)}</option>`).join("")}</select>`;
      return `<label>${esc(p.label||p.name)}</label><input id="${id}" type="${p.type==="number"?"number":"text"}" value="${esc(p.default)}">`;
    }).join(""); };
  $("#tdTool").onchange=draw; draw();
  $("#tdGo").onclick=async()=>{
    const t=tools.find(x=>x.name===$("#tdTool").value); const params={};
    $("#tdGo").disabled=true;
    try{
      for(const p of (t.params||[])){
        const el=$("#tp_"+p.name);
        if(p.type==="file"){ const f=el.files[0]; if(f){ toast("Wysyłanie pliku…"); const up=await fetch("/api/upload?name="+encodeURIComponent(f.name),{method:"POST",headers:{"Authorization":"Bearer "+KEY},body:f}); const u=await up.json(); if(!up.ok) throw new Error(u.error&&u.error.message); params[p.name]=u.id; } }
        else params[p.name]=el.value;
      }
      const first = Object.values(params).find(v=>v&&v.length>3)||"";
      const job=await api("/api/jobs",{json:{kind:"tool",tool:t.name,title:(t.title||t.name)+(first?": "+first.slice(0,40):""),params,origin:S.self,saveTo:$("#tdSave").value}});
      closeModal(); toast("Zlecono: "+job.title);
      if(fromChat && Desk.kinds[TAB]){ CHAT.push({role:"assistant",toolJob:job.id}); saveChat(); drawChat(); }
    }catch(e){ toast("Błąd: "+e.message); $("#tdGo").disabled=false; }
  };
}
function confirmRemoval(name,detail,label){
  return new Promise(resolve=>{
    modal(`<div role="alertdialog" aria-modal="true" aria-labelledby="removeTitle" aria-describedby="removeDetail">
      <h3 id="removeTitle">Potwierdź usunięcie</h3><b data-notr style="overflow-wrap:anywhere">${esc(name)}</b>
      <p id="removeDetail" style="white-space:pre-line">${esc(detail)}</p>
      <div class="row"><button id="removeCancel" class="b2">Anuluj</button>
      <button id="removeConfirm" class="b2 danger">${esc(label)}</button></div></div>`);
    const escape=e=>{if(e.key==="Escape")closeModal();};
    document.addEventListener("keydown",escape);
    cancelModalWork=()=>{document.removeEventListener("keydown",escape);resolve(false);};
    $("#removeCancel").onclick=closeModal;
    $("#removeConfirm").onclick=()=>{resolve(true);closeModal();};
    $("#removeCancel").focus();
  });
}
let cancelModalWork;
function modal(html){ closeModal(); $("#modalRoot").innerHTML=`<div class="modal" onclick="if(event.target===this)closeModal()"><div class="card">${html}</div></div>`; }
function closeModal(){ cancelModalWork?.(); cancelModalWork=null; $("#modalRoot").innerHTML=""; }
async function saveFileTo(fid){
  const f=S.state.files[fid];
  modal(`<h3>Zapisz „${esc(f.name)}” na urządzeniu</h3><p class="muted small">Plik zostanie skopiowany przez Wi‑Fi do folderu wyników (lub „Pobrane”) wybranego urządzenia – tak jak ustawiono w jego konfiguracji.</p>
  <select id="sfNode">${nodes().map(n=>`<option value="${n.id}">${esc(n.name)}${(f.replicas||[]).includes(n.id)?" (już ma)":""}</option>`).join("")}</select>
  <div class="row" style="margin-top:12px"><button class="b" id="sfGo">Zapisz</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  $("#sfGo").onclick=async()=>{ try{ await api(`/api/files/${fid}/save`,{json:{node:$("#sfNode").value}}); closeModal(); toast("Kopiowanie rozpoczęte"); }catch(e){ toast(e.message); } };
}

// ---------- Zadania ----------
function vZadania(){
  $("#main").innerHTML = bannerHTML()+`
  <div class="card"><div class="row"><h3 style="flex:3;margin:0">Zadania w roju</h3>
   <div style="flex:0 0 auto"><button class="b" onclick="toolDialog(false)">+ Nowe zadanie narzędzia</button></div></div>
   <div style="overflow:auto;margin-top:10px"><table id="jobsT"></table></div></div>`;
  updJobsTable();

}
function updJobsTable(){
  const table=$("#jobsT"); if(!table) return;
  const js=jobs();
  setHTML(table, `<tr><th>Zadanie</th><th>Stan</th><th>Urządzenie</th><th>Model / narzędzie</th><th>Postęp</th><th>Utworzono</th><th></th></tr>`+
  (js.map(j=>`<tr data-row="${esc(j.id)}">
    <td><b>${esc(j.title)}</b><div class="small muted">${j.kind==="chat"?"czat":"narzędzie"} · ${esc(j.id.slice(0,6))}${j.note?" · "+esc(j.note):""}</div></td>
    <td data-caption="${esc(t('Stan'))}"><span class="pill st-${j.status}">${statusPL[j.status]||j.status}</span>${j.attempts?`<div class="small muted">prób: ${j.attempts}</div>`:""}</td>
    <td data-caption="${esc(t('Urządzenie'))}">${allocationHTML(j,true)}${(j.history||[]).length>1?`<div class="small muted">wcześniej: ${j.history.slice(0,-1).map(nodeName).map(esc).join(" → ")}</div>`:""}</td>
    <td data-caption="${esc(t('Model / narzędzie'))}">${esc(j.kind==="chat"?(j.runModel||j.model):j.tool)}</td>
    <td data-caption="${esc(t('Postęp'))}" style="min-width:110px">${j.status==="running"?(j.kind==="tool"?`<div class="bar"><i style="width:${(j.progress||0).toFixed(0)}%"></i></div><span class="small">${(j.progress||0).toFixed(0)}%</span>`:(!(j.partial||"")&&j.progress>0&&j.progress<100?`<div class="bar"><i style="width:${j.progress.toFixed(0)}%"></i></div><span class="small">⏳ wczytywanie modelu ${j.progress.toFixed(0)}%</span>`:`<span class="small">${(j.partial||"").length} znaków</span>`)):(j.files&&j.files.length?`<span class="small">${j.files.length} plik(ów)</span>`:"")}</td>
    <td data-caption="${esc(t('Utworzono'))}" class="small">${fmtT(j.created)}</td>
    <td style="white-space:nowrap"><button class="b2" onclick="jobDetails('${j.id}')">Szczegóły</button>
      ${["running","queued","paused"].includes(j.status)?`<button class="b2" onclick="jobAct('${j.id}','cancel')">Anuluj</button>`:""}
      ${["failed","cancelled","paused"].includes(j.status)?`<button class="b2" onclick="jobAct('${j.id}','retry')">Ponów</button>`:""}
      ${["done","failed","cancelled"].includes(j.status)?`<button class="b2 danger" onclick="jobAct('${j.id}','delete')">Usuń</button>`:""}</td></tr>`).join("") || `<tr><td colspan="7" class="muted">Brak zadań</td></tr>`));
}
async function jobAct(id,a){
  if(a==="delete"&&!await confirmRemoval(S.state.jobs[id]?.title||id,t("Usunąć zadanie z historii?"),t("Usuń")))return;
  try{ await api(`/api/jobs/${id}`+(a==="delete"?"":"/"+a),{method:a==="delete"?"DELETE":"POST",json:a==="delete"?undefined:{}}); toast("OK"); refresh(); }catch(e){ toast(e.message); } }
// speedText – generation speed under a chat answer / in job details („ · 12.4 tok/s”).
function speedText(sp,bare){
  if(!sp||!sp.tokS) return "";
  let t=`${sp.estimated?"~":""}${sp.tokS.toFixed(1)} tok/s`;
  if(sp.draft>0) t+=` · model pomocniczy trafia w ${Math.round(100*(sp.accepted||0)/sp.draft)}%`;
  return bare?t:" · "+t;
}
// forceStepText – "Force" mode eased after the system killed a process (each form is its own
// sentence, so every language gets the right plural).
function forceStepText(n){
  if(n===1) return "złagodzone o 1 krok po siłowym zamknięciu procesu";
  if(n>=2&&n<=4) return `złagodzone o ${n} kroki po siłowym zamknięciu procesu`;
  return `złagodzone o ${n} kroków po siłowym zamknięciu procesu`;
}
function jobDetails(id){
  const j=S.state.jobs[id]; if(!j) return;
  modal(`<h3>${esc(j.title)}</h3><div class="balanceBox" id="jobAllocation" data-job="${esc(id)}"></div><div class="kv">
  <span>Historia</span><span>${(j.history||[]).map(nodeName).map(esc).join(" → ")||"—"}</span><span>Model</span><span>${esc(j.runModel||j.model||j.tool||"")}</span>
  <span>Utworzono</span><span>${fmtT(j.created)}</span><span>Zakończono</span><span>${fmtT(j.finished)}</span>${j.speed?`<span>Szybkość</span><span>${esc(speedText(j.speed,true))}${j.speed.promptTokS?` · czytanie zapytania ${j.speed.promptTokS.toFixed(0)} tok/s`:""}</span>`:""}<span>Uwagi</span><span>${esc(j.note||"—")}</span></div>
  ${j.error?`<h3 style="margin-top:12px;color:var(--err)">Błąd</h3><pre>${esc(j.error)}</pre>`:""}
  ${j.thinking?`<details style="margin-top:12px"><summary><b>💭 Myślenie modelu</b> <span class="small muted">(${j.thinking.length} znaków)</span></summary><pre>${esc(j.thinking)}</pre></details>`:""}
  ${j.result||j.partial?`<h3 style="margin-top:12px">Wynik</h3><pre>${esc(j.result||j.partial)}</pre>`:""}
  ${(j.files||[]).length?`<h3 style="margin-top:12px">Pliki</h3>${j.files.map(fileButtons).join("")}`:""}
  ${j.log?`<h3 style="margin-top:12px">Dziennik programu</h3><pre>${esc(j.log)}</pre>`:""}
  ${j.params?`<h3 style="margin-top:12px">Parametry</h3><pre>${esc(JSON.stringify(j.params,null,1))}</pre>`:""}
  <div style="margin-top:12px"><button class="b2" onclick="closeModal()">Zamknij</button></div>`);
  refreshJobAllocation();
}

// ---------- Pliki ----------
function vPliki(){
  $("#main").innerHTML = bannerHTML()+`<div class="card"><div class="row"><h3 style="flex:3;margin:0">Pliki w roju</h3>
   <div style="flex:0 0 auto"><input type="file" id="upF" class="hidden"><button class="b" onclick="$('#upF').click()">⬆ Wgraj plik</button></div></div>
   <p class="muted small">Wyniki narzędzi i pliki wgrane z przeglądarki. Każdy plik może mieć kopie na kilku urządzeniach – pobierzesz go z dowolnego, dopóki któraś kopia jest dostępna.</p>
   <div style="overflow:auto"><table id="filesT"></table></div></div>`;
  $("#upF").onchange=async e=>{ const f=e.target.files[0]; if(!f) return; toast("Wysyłanie…"); try{ const r=await fetch("/api/upload?name="+encodeURIComponent(f.name),{method:"POST",headers:{"Authorization":"Bearer "+KEY},body:f}); if(!r.ok) throw new Error("HTTP "+r.status); toast("Wgrano"); refresh(); }catch(err){ toast(err.message); } };
  updFilesTable();
}
function updFilesTable(){
  const t=$("#filesT"); if(!t) return;
  const fs=Object.values(S.state.files||{}).sort((a,b)=>new Date(b.created)-new Date(a.created));
  setHTML(t,`<tr><th>Plik</th><th>Rozmiar</th><th>Kopie na</th><th>Zadanie</th><th>Data</th><th></th></tr>`+(fs.map(f=>{
    const pend=(f.targets||[]).filter(x=>!(f.replicas||[]).includes(x));
    const j=f.job&&S.state.jobs[f.job];
    return `<tr><td><b>${esc(f.name)}</b><div class="small muted">${f.kind==="upload"?"wgrany":"wynik"}${f.found?' · <span class="badge warn" title="plik był na dysku, ale nie w spisie roju (np. po zaniku prądu albo awarii sieci)">odnaleziony</span>':""}</div></td><td>${fmtB(f.size)}</td>
    <td>${(f.replicas||[]).map(r=>`<span class="badge ${alive(r)?"ok":"err"}">${esc(nodeName(r))}</span>`).join(" ")}${pend.length?`<div class="small muted">kopiowanie na: ${pend.map(nodeName).map(esc).join(", ")}</div>`:""}</td>
    <td class="small">${j?esc(j.title):"—"}</td><td class="small">${fmtT(f.created)}</td>
    <td style="white-space:nowrap"><a class="b2" style="text-decoration:none;color:var(--text);padding:5px 10px;border:1px solid var(--line);border-radius:8px" href="/api/files/${f.id}/download?key=${encodeURIComponent(KEY)}">⬇</a>
     <a class="b2" target="_blank" style="text-decoration:none;color:var(--text);padding:5px 10px;border:1px solid var(--line);border-radius:8px" href="/api/files/${f.id}/view?key=${encodeURIComponent(KEY)}">👁</a>
     <button class="b2" onclick="saveFileTo('${f.id}')">💾</button>
     <button class="b2 danger" onclick="delFile('${f.id}')">✕</button></td></tr>`;}).join("")||`<tr><td colspan="6" class="muted">Brak plików</td></tr>`));
}
async function delFile(id){ if(!confirm("Usunąć plik z listy? (plik na dysku urządzenia zostaje)")) return; try{ await api("/api/files/"+id,{method:"DELETE"}); refresh(); }catch(e){ toast(e.message); } }

// ---------- Modele ----------
function vModele(){
  const ns=nodes();
  $("#main").innerHTML = bannerHTML()+`
  <div class="card" id="mcBox" style="margin-bottom:14px;border-color:var(--acc)"></div>
  ${can("admin")?'<div class="card" id="diskModels" style="margin-bottom:14px"></div>':""}
  <div class="card" id="mfBox" style="margin-bottom:14px"></div>
  <div class="card" style="margin-bottom:14px" id="provBox"></div>
  <div class="card" style="margin-bottom:14px" id="hfBox"></div>
  <div class="card" style="margin-bottom:14px">
   <h3>Kategorie modeli</h3>
   <div id="modelCategories" class="tabs" style="flex-wrap:wrap"></div>
   <div id="modelCategoryView" style="margin-top:12px"></div>
  </div>
  <div class="card"><h3>Gdzie są modele</h3><p class="muted small">● – załadowany w pamięci, ✓ – plik na dysku (mieści się w limicie RAM), ◐ – plik jest, ale model się nie zmieści (może zostać podzielony z innymi urządzeniami).</p><div style="overflow:auto" id="modelMatrix"></div></div>
  <div class="grid" style="margin-top:14px">
   <div class="card"><h3>Pobierz model / plik na urządzenie</h3>
    <label>Urządzenie</label><select id="dlNode">${ns.map(n=>`<option value="${n.id}">${esc(n.name)}</option>`).join("")}</select>
    <div id="dlRec" class="small muted" style="margin-top:6px"></div>
    <label>Adres pliku (np. link do .gguf z Hugging Face)</label><input id="dlUrl" placeholder="https://huggingface.co/…/resolve/main/model-Q4_K_M.gguf" oninput="$('#dlCens').innerHTML=this.value.trim()?censorBadge(censorOf(this.value.trim().replace('https://huggingface.co/',''))):''">
    <div id="dlCens" class="small" style="margin-top:4px"></div>
    <div class="row"><div><label>Folder</label><select id="dlDir"><option value="models">Modele</option><option value="downloads">Pobrane</option></select></div><div><label>Nazwa (opcjonalnie)</label><input id="dlName"></div></div>
    <div style="margin-top:10px"><button class="b" id="dlGo">Pobierz na to urządzenie</button> <a class="small" style="color:var(--acc2)" target="_blank" href="https://huggingface.co/models?library=gguf&sort=trending">szukaj modeli GGUF ↗</a></div>
    <div id="dlList" style="margin-top:10px"></div></div>
   <div class="card"><h3>Modele zapasowe</h3><p class="muted small">Gdy model niedostępny (np. urządzenie z nim rozłączone), rój użyje wariantu zapasowego. Format: jeden wiersz na model: <code>model = zapas1, zapas2</code></p>
    <textarea id="fbText" style="min-height:120px"></textarea>
    <label>Model domyślny dla „auto”</label><select id="defModel"></select>
    <div style="margin-top:10px"><button class="b" id="fbSave">Zapisz</button></div></div>
  </div>`;
  const st=S.state.settings;
  $("#fbText").value = Object.entries(st.fallbacks||{}).map(([k,v])=>`${k} = ${v.join(", ")}`).join("\n");
  $("#defModel").innerHTML = `<option value="auto">auto – największy, który się zmieści</option>`+allModels().map(m=>`<option ${m.name===st.defaultModel?"selected":""}>${esc(m.name)}</option>`).join("");
  $("#fbSave").onclick=async()=>{ const fb={}; for(const l of $("#fbText").value.split("\n")){ const [k,v]=l.split("="); if(k&&v) fb[k.trim()]=v.split(",").map(x=>x.trim()).filter(Boolean); }
    if(await saveSettings(next=>{next.fallbacks=fb;next.defaultModel=$("#defModel").value},st)){ toast("Zapisano");vModele(); } };
  if($("#diskModels"))drawDiskModels();
  const lastDownload=store.get("downloadNode",S.self);
  if(ns.some(n=>n.id===lastDownload))$("#dlNode").value=lastDownload;
  $("#dlNode").onchange=()=>{store.set("downloadNode",$("#dlNode").value);updModels();};
  $("#dlGo").onclick=async()=>{ const id=$("#dlNode").value; try{ await api(`/api/node/${id}/local/download`,{json:{url:$("#dlUrl").value.trim(),dir:$("#dlDir").value,name:$("#dlName").value.trim()}}); toast("Pobieranie rozpoczęte"); $("#dlUrl").value=""; }catch(e){ toast(e.message); } };
  updModels();
}
function reportedFiles(r){return [...(r?.modelFiles||[]),...(r?.linkedModels||[])];}
function allModelFiles(){
  const m=new Map();
  for(const n of nodes())if(alive(n.id))for(const f of reportedFiles(rep(n.id)))m.set(f.name,f);
  return [...m.values()].sort((a,b)=>a.name.localeCompare(b.name));
}
function modelTransferLabel(phase){
  if(phase==="source")return t("Sprawdzanie źródła SHA-256");
  if(phase==="verify")return t("Sprawdzanie kopii SHA-256");
  return t("Kopiowanie…");
}
function drawDiskModels(lora=null){
  const box=$("#diskModels"),url="/api/local/model-library";
  box.innerHTML=`<h3>Modele z dysku</h3>
    <p class="small muted"><b data-notr>${esc(nodeName(S.self))}</b> · <span>Wybierz folder lub plik modelu. Wyszukiwanie obejmuje podfoldery.</span></p>
    <div class="row"><input id="diskPath" aria-label="Ścieżka na tym urządzeniu" placeholder="Ścieżka na tym urządzeniu">
    <button class="b2" id="diskPick" hidden>Wybierz folder</button><button class="b" id="diskScan">Wyszukaj</button></div>
    <p class="small">Dodaj ze ścieżki, aby używać oryginału. Importuj, aby utworzyć osobną kopię w folderze aplikacji.</p>
    <div class="row" style="margin-top:8px">
      <button class="b2" id="diskRemember">Zapamiętaj folder wyszukiwania</button><button class="b2" id="diskSetDefault">Ustaw jako domyślny bez przenoszenia</button>
      <button class="b2" id="diskResetDefault">Przywróć ustawienie fabryczne</button>
    </div>
    <p class="small">
      <span>Folder domyślny</span>:
      <code data-notr id="diskScanDefault" style="overflow-wrap:anywhere"></code>
    </p>
    <code hidden data-notr id="diskDir"></code><button class="b2" id="diskPrevious" hidden>Wyszukaj w poprzednim folderze</button>
    <div class="row"><p role="status" id="diskStatus"></p><button class="b2" id="diskCancel" hidden>Anuluj</button></div>
    <progress id="diskProgress" hidden style="width:100%" aria-labelledby="diskStatus"></progress>
    <div id="diskFound"></div><div id="diskLinked"></div>`;
  const path=$("#diskPath"),cancel=$("#diskCancel"),status=$("#diskStatus"),scan=$("#diskScan"),pick=$("#diskPick"),
    dir=$("#diskDir"),found=$("#diskFound"),linked=$("#diskLinked");
  let items=[],links=[],running=false,watch=0;
  const progress=$("#diskProgress");
  function displayTransfer(info){
    progress.hidden=false;
    const known=info.phase!=="copy"&&info.total>0;
    if(known){progress.max=info.total;progress.value=info.done;}else progress.removeAttribute("value");
    status.textContent=modelTransferLabel(info.phase)+" · "+info.name+" · "+
      (known?Math.floor(100*info.done/info.total)+"% · "+fmtB(info.done)+" / ":"")+fmtB(info.total);
  }
  function stopWatching(){watch++;progress.hidden=true;}
  function watchTransfer(resumed){
    const token=++watch;
    const poll=async()=>{
      if(token!==watch||!box.isConnected)return;
      try{
        const data=await api(url+"?progress=1",{cache:"no-store"});
        if(token!==watch||!box.isConnected)return;
        if(data.active)displayTransfer(data);
        else if(resumed){
          stopWatching();running=false;
          await run("");refresh();return;
        }
      }catch(e){if(token!==watch)return;}
      if(token===watch&&box.isConnected)setTimeout(poll,timingMs("importNext",900));
    };
    setTimeout(poll,timingMs("importFirst",450));
  }

  const setDefault=$("#diskSetDefault");
  const resetDefault=$("#diskResetDefault");
  const defaultLabel=$("#diskScanDefault");

  let preferenceBusy=false;

  function showScanDefault(data,fillPath=false){
    defaultLabel.textContent=data.default||data.directory||"";
    const prev=$("#diskPrevious");
    prev.hidden=!data.previous;
    prev.title=data.previous||"";
    prev.onclick=()=>{path.value=data.previous;scan.click();};
    if(fillPath && !path.value){
      path.value=data.scanDefault||"";
    }
  }

  async function changeScanDefault(reset,scanOnly=false){
    if(running||preferenceBusy)return;

    preferenceBusy=true;
    setDefault.disabled=true;
    resetDefault.disabled=true;

    try{
      const data=await api(url,{
        method:"POST",
        json:{
          action:scanOnly?"setScanDefault":reset?"resetModelDefault":"setModelDefault",
          path:reset?"":path.value
        }
      });

      if(scanOnly){toast(t("Zapisano"));return;}
      showScanDefault(data);
      items=[];found.replaceChildren();dir.textContent=data.directory;
      if(STOR[S.self])await storLoad(S.self);
      storRedraw();refresh();
      toast("Zapisano");
    }catch(e){
      toast(e.message);
    }finally{
      preferenceBusy=false;
      setDefault.disabled=false;
      resetDefault.disabled=false;
    }
  }

  $("#diskRemember").onclick=()=>changeScanDefault(false,true);
  setDefault.onclick=()=>changeScanDefault(false);
  resetDefault.onclick=()=>changeScanDefault(true);

  box.repaint=()=>rows(found,items,false);
  function rows(el,models,saved){
    el.replaceChildren();
    if(!models.length)return;
    const title=document.createElement("h4");title.textContent=t(saved?"Dodane ze ścieżki":"Znalezione modele");el.append(title);
    for(const m of models){
      const row=document.createElement("div");row.className="diskModel";
      row.innerHTML=`<div><b data-notr>${esc(m.name)}</b> · ${m.missing?t("Brak pliku"):fmtB(m.size)}<br><small data-notr>${esc(m.path)}</small></div>`;
      const match=lora&&compareLoRA(lora.adapter,m);
      if(m.conflicts?.length){
        const note=document.createElement("div");
        note.className="small";
        note.style.cssText="color:var(--warn);white-space:pre-line;overflow-wrap:anywhere";
        note.setAttribute("data-notr","");
        note.textContent=t("Ta nazwa jest już zajęta w magazynie. Plik źródłowy pozostaje na miejscu.")+"\n"+m.conflicts.join("\n");
        row.firstElementChild.append(note);
      }
      if(lora&&!saved){
        const note=document.createElement("div");note.className="small";note.textContent=t(matchLabels[match]);row.firstElementChild.append(note);
      }
      const button=(label,action)=>{
        const btn=document.createElement("button");btn.className="b2"+(action==="unlink"?" danger":"");btn.textContent=t(label);
        if(m.conflicts?.length && ["move","import","link"].includes(action)){
          btn.dataset.conflict="1";
          btn.disabled=true;
        }
        btn.onclick=async()=>{
          if(action==="move"&&!await confirmRemoval(m.path,t("Przenieś")+" → "+defaultLabel.textContent,t(label)))return;
          if(action==="adapter"){lora.pick(m);return;}
          if(action==="unlink"&&!await confirmRemoval(m.path,t("Usunięte zostanie tylko powiązanie. Plik pozostanie na dysku."),t(label)))return;
          run(action,m);
        };
        row.append(btn);
      };
      if(lora&&match==="adapter")button("Wybierz nakładkę","adapter");
      else if(saved)button("Usuń powiązanie","unlink");
      else if(match==="conflict"){el.append(row);continue;}
      else{
        if(!links.some(x=>x.path===m.path))button("Dodaj ze ścieżki","link");
        button("Importuj","import");if(m.movable)button("Przenieś","move");
      }
      el.append(row);
    }
  }
  async function run(action,m={}){
    if(running)return;
    running=true;
    const ctrl=new AbortController();
    cancel.onclick=()=>ctrl.abort();
    cancel.hidden=!["scan","import","move"].includes(action);
    box.querySelectorAll("button,input").forEach(el=>el.disabled=el!==cancel);
    let resume=false;
    status.textContent=t((action==="import"||action==="move")?"Kopiowanie…":"Wczytywanie…");
    if((action==="import"||action==="move")){progress.hidden=false;progress.removeAttribute("value");watchTransfer(false);}
    try{
      const data=await api(url,{signal:ctrl.signal,json:action?{action,path:m.path||path.value.trim(),id:m.id,lora:!!lora}:undefined});
      if(!box.isConnected)return;
      status.textContent="";
      if(action==="pick"){if(data.path){path.value=data.path;items=[];}}
      else if(action==="scan"){
        items=data.items;
        status.textContent=t("Znaleziono")+" "+items.length+" · "+t("Pominięto")+" "+data.skipped+(data.limited?" · "+t("Osiągnięto limit. Wybierz mniejszy folder."):"");
      }else{
        dir.textContent=data.directory;showScanDefault(data,!action);pick.hidden=!data.picker;links=data.linked;
        if(!action&&data.transfer?.active){
          resume=true;displayTransfer(data.transfer);watchTransfer(true);
        }
        if((action==="import"||action==="move"))items=items.filter(x=>x.id!==m.id);
        if(action){status.textContent=t("Zapisano")+((action==="import"||action==="move")?" · "+(data.imported||data.directory):"");refresh();if(lora)await lora.inspect(action==="unlink"?"":m.name);}
      }
      rows(found,items,false);rows(linked,links,true);
    }catch(e){status.textContent=ctrl.signal.aborted?t("Anulowano"):e.message;}
    finally{
      cancel.hidden=true;
      if(!resume){stopWatching();running=false;box.querySelectorAll("button,input").forEach(el=>el.disabled=!!el.dataset.conflict);}
      else box.querySelectorAll("button,input").forEach(el=>el.disabled=true);
    }
  }
  path.oninput=()=>{items=[];found.replaceChildren();};
  path.onkeydown=e=>{if(e.key==="Enter")scan.click();};
  scan.onclick=()=>run("scan");pick.onclick=()=>run("pick");run("");
}
// moeModels – names of mixture-of-experts models reported by the devices (badge in the lists).
const moeModels=memoS(()=>nodes().flatMap(n=>{ const r=rep(n.id); return r?(r.models||[]).filter(m=>m.moe).map(m=>m.name):[]; }));
function drawModelFiles(){
  const box=$("#mfBox"); if(!box) return;
  const st=S.state.settings, reps=st.modelReplicas||{}, mc=st.modelCluster||{}, em=st.emergencyModel||{};
  const files=allModelFiles();
  const holders=name=>nodes().filter(n=>{ const r=rep(n.id); return r&&alive(n.id)&&(r.modelFiles||[]).some(f=>f.name===name); });
  setHTML(box, `<h3>Wszystkie modele w roju – także do obrazów, muzyki, wideo, YuE2 Studio</h3>
   <p class="muted small">Pliki i foldery z folderu „Modele” każdego urządzenia (GGUF, safetensors, ONNX, foldery modeli). Rój trzyma kopie na kilku urządzeniach i sam dociąga brakujący model – od innego urządzenia albo z internetu.</p>
   <table><tr><th>Model</th><th>Rodzaj</th><th>Rozmiar</th><th>Jest na</th><th>Kopie</th><th></th></tr>${files.map(f=>{ const hs=holders(f.name),refs=nodes().filter(n=>alive(n.id)&&rep(n.id)?.linkedModels?.some(x=>x.name===f.name)); const want=f.name===em.name&&em.enabled?"wszystkie":f.name===mc.model&&mc.enabled?(st.modelCopies||2)+" (klaster)":(reps[f.name]||"—");
     return `<tr><td>${esc(f.name)}${moeModels().includes(f.name.replace(/\.gguf$/i,""))?' <span class="badge" title="mixture of experts – na każde słowo czyta tylko część pliku, więc działa jak dużo mniejszy model">MoE</span>':""}${st.modelSources&&st.modelSources[f.name]?' <span class="small muted" title="znane źródło – można dociągnąć z internetu">🌐</span>':""}</td><td class="small">${{gguf:"GGUF",dir:"folder",file:"plik"}[f.kind]||f.kind}</td><td class="small">${fmtB(f.size)}</td>
     <td>${hs.map(n=>`<span class="badge ok">${esc(n.name)}</span>`).join(" ")} ${refs.map(n=>`<span class="badge">↗ ${esc(n.name)}</span>`).join(" ")}</td>
     <td>${hs.length?`<select data-model="${esc(f.name)}" onchange="setReplicas(this.dataset.model,+this.value)" style="width:auto">${[0,1,2,3,5].map(v=>`<option value="${v}" ${(reps[f.name]||0)===v?"selected":""}>${v?v+" kop.":"auto"}</option>`).join("")}</select> <span class="small muted">${esc(String(want))}</span>`:t("Ze ścieżki")}</td>
     <td>${hs.length&&can("operator")?`<button class="b2" style="padding:3px 9px" title="Usuń model" data-model="${esc(f.name)}" onclick="modelDelDialog(this.dataset.model)">🗑</button>`:""}</td></tr>`; }).join("")||'<tr><td class="muted">Brak modeli</td></tr>'}</table>`);
}
function modelDelDialog(name){
  const st=S.state.settings, hs=nodes().filter(n=>{ const r=rep(n.id); return r&&alive(n.id)&&(r.modelFiles||[]).some(f=>f.name===name); });
  const f=allModelFiles().find(x=>x.name===name)||{};
  const warn=[]; if(st.modelCluster&&st.modelCluster.enabled&&st.modelCluster.model===name) warn.push("to model klastra – klaster modelu zostanie wyłączony");
  if(st.emergencyModel&&st.emergencyModel.enabled&&st.emergencyModel.name===name) warn.push("to model awaryjny – zostanie wyłączony");
  if((st.modelReplicas||{})[name]) warn.push("rój trzyma kopie tego modelu – usunięcie z jednego urządzenia może zostać uzupełnione");
  modal(`<h3>Usuń model „${esc(name)}”</h3><p class="small muted">${fmtB(f.size||0)} na każdym urządzeniu · jest na: ${hs.map(n=>esc(n.name)).join(", ")||"—"}</p>
   ${warn.map(w=>`<div class="banner warn" style="margin:6px 0"><div class="dot"></div><div class="small">${esc(w)}</div></div>`).join("")}
   <div style="display:flex;flex-wrap:wrap;gap:6px;margin-top:10px">${hs.map(n=>`<button class="b2" data-model="${esc(name)}" data-node="${esc(n.id)}" onclick="modelDel(this.dataset.model,this.dataset.node)">Usuń z: ${esc(n.name)}</button>`).join("")}</div>
   <div style="display:flex;gap:8px;margin-top:12px"><button class="b" style="background:var(--err)" data-model="${esc(name)}" onclick="modelDel(this.dataset.model,'')">Usuń ze wszystkich urządzeń</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
}
async function modelDel(name,node){
  if(!await confirmRemoval(name,node?t("Pliki modelu zostaną skasowane z dysku urządzenia.")+" "+nodeName(node):
    t("Pliki modelu zostaną skasowane ze wszystkich urządzeń roju."),t("Usuń pliki")))return;
  try{ const r=await api("/api/models/delete",{json:{name,node}}); toast(r.failed&&r.failed.length?"Częściowo: "+r.failed.join("; "):"Usunięto ("+fmtB(r.freed||0)+" zwolnione)"); refresh(); }catch(e){ toast(e.message); }
}
async function setReplicas(name,v){ if(await saveSettings(st=>{ st.modelReplicas=st.modelReplicas||{}; if(v>0) st.modelReplicas[name]=v; else delete st.modelReplicas[name]; })) toast(v?"Zapisano docelową liczbę kopii: "+v:"Kopie automatyczne"); }
const MODEL_CATEGORIES=[
 {id:"chat",name:"Czat",hint:"Modele językowe do rozmowy i analizy"},
 {id:"image",name:"Tworzenie i edycja obrazów",hint:"Generowanie i edycja obrazów"},
 {id:"text",name:"Tworzenie i edycja tekstów",hint:"Pisanie, tłumaczenie i redakcja"},
 {id:"video",name:"Tworzenie i edycja wideo",hint:"Generowanie i przetwarzanie filmów"},
 {id:"music",name:"Tworzenie i edycja muzyki",hint:"Generowanie i edycja utworów"},
 {id:"multimodal",name:"Modele multimodalne",hint:"Rozumieją naraz kilka rodzajów danych – tekst, obraz, dźwięk, wideo, dokumenty"}
];
const MM_KINDS=[
 {id:"image-text-to-text",name:"Obraz + tekst → tekst",re:/(-vl|vl-|vision|llava|gemma-?3|smolvlm|internvl|pixtral|minicpm-v|moondream|mistral-small-3\.1)/},
 {id:"video-text-to-text",name:"Wideo + tekst → tekst",re:/(video-?llava|smolvlm2|llava-?video|videochat)/},
 {id:"audio-text-to-text",name:"Dźwięk + tekst → tekst",re:/(audio|whisper.*chat|qwen2-?audio|ultravox|voxtral)/},
 {id:"any-to-any",name:"Dowolne → dowolne (omni)",re:/(omni|any-?to-?any|janus)/},
 {id:"visual-question-answering",name:"Pytania o obraz",re:/(vqa|blip)/},
 {id:"document-question-answering",name:"Pytania o dokument",re:/(docvqa|layoutlm|donut|docowl)/},
 {id:"visual-document-retrieval",name:"Wyszukiwanie w dokumentach (obrazy stron)",re:/(colpali|colqwen|visrag)/}
];
let mmKind="";
function mmKindOf(n){ n=n.toLowerCase(); for(const k of MM_KINDS.slice(1)) if(k.re.test(n)) return k.id; return MM_KINDS[0].re.test(n)?"image-text-to-text":""; }
const MODEL_CATALOG=[
 {category:"chat",name:"Llama 3.2 3B Instruct",size:2.1*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/bartowski/Llama-3.2-3B-Instruct-GGUF/resolve/main/Llama-3.2-3B-Instruct-Q4_K_M.gguf"},
 {category:"chat",name:"Qwen2.5 7B Instruct",size:4.7*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/bartowski/Qwen2.5-7B-Instruct-GGUF/resolve/main/Qwen2.5-7B-Instruct-Q4_K_M.gguf"},
 {category:"chat",name:"Qwen2.5 14B Instruct",size:9.1*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/second-state/Qwen2.5-14B-Instruct-GGUF/resolve/main/Qwen2.5-14B-Instruct-Q4_K_M.gguf"},
 {category:"chat",name:"Qwen3 30B A3B Instruct 2507",moe:"30B, aktywne 3B",size:18.6e9,provider:"Hugging Face · unsloth",downloadable:true,file:"Qwen3-30B-A3B-Instruct-2507-Q4_K_M.gguf",url:"https://huggingface.co/unsloth/Qwen3-30B-A3B-Instruct-2507-GGUF/resolve/main/Qwen3-30B-A3B-Instruct-2507-Q4_K_M.gguf"},
 {category:"chat",name:"Qwen3 30B A3B Instruct 2507 (Q3, mniej pamięci)",moe:"30B, aktywne 3B",size:14.7e9,provider:"Hugging Face · unsloth",downloadable:true,file:"Qwen3-30B-A3B-Instruct-2507-Q3_K_M.gguf",url:"https://huggingface.co/unsloth/Qwen3-30B-A3B-Instruct-2507-GGUF/resolve/main/Qwen3-30B-A3B-Instruct-2507-Q3_K_M.gguf"},
 {category:"chat",name:"gpt-oss 20B",moe:"21B, aktywne 3,6B",size:12.1e9,provider:"Hugging Face · ggml-org",downloadable:true,file:"gpt-oss-20b-MXFP4.gguf",url:"https://huggingface.co/ggml-org/gpt-oss-20b-GGUF/resolve/main/gpt-oss-20b-MXFP4.gguf"},
 {category:"chat",name:"LFM2.5 8B A1B",moe:"8B, aktywne ~1,5B",size:5.16e9,provider:"Hugging Face · LiquidAI",downloadable:true,file:"LFM2.5-8B-A1B-Q4_K_M.gguf",url:"https://huggingface.co/LiquidAI/LFM2.5-8B-A1B-GGUF/resolve/main/LFM2.5-8B-A1B-Q4_K_M.gguf"},
 {category:"chat",name:"Qwen2.5 0.5B Instruct",draftFor:"Qwen2.5 7B / 14B",size:0.531e9,provider:"Hugging Face",downloadable:true,file:"Qwen2.5-0.5B-Instruct-Q8_0.gguf",url:"https://huggingface.co/bartowski/Qwen2.5-0.5B-Instruct-GGUF/resolve/main/Qwen2.5-0.5B-Instruct-Q8_0.gguf"},
 {category:"chat",name:"Llama 3.2 1B Instruct",draftFor:"Llama 3.1 8B",size:0.773e9,provider:"Hugging Face",downloadable:true,file:"Llama-3.2-1B-Instruct-Q4_0.gguf",url:"https://huggingface.co/bartowski/Llama-3.2-1B-Instruct-GGUF/resolve/main/Llama-3.2-1B-Instruct-Q4_0.gguf"},
 {category:"chat",name:"Mistral Small 24B",size:15*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/bartowski/Mistral-Small-24B-Instruct-2501-GGUF/resolve/main/Mistral-Small-24B-Instruct-2501-Q4_K_M.gguf"},
 {category:"image",name:"Stable Diffusion XL Base",size:6.9*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/stabilityai/stable-diffusion-xl-base-1.0/resolve/main/sd_xl_base_1.0.safetensors"},
 {category:"image",name:"Stable Diffusion 1.5 (fp16)",size:2.1*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/Comfy-Org/stable-diffusion-v1-5-archive/resolve/main/v1-5-pruned-emaonly-fp16.safetensors"},
 {category:"text",name:"Qwen2.5 7B Instruct",size:4.7*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/bartowski/Qwen2.5-7B-Instruct-GGUF/resolve/main/Qwen2.5-7B-Instruct-Q4_K_M.gguf"},
 {category:"text",name:"Llama 3.1 8B Instruct",size:5.1*1024*1024*1024,provider:"Hugging Face",downloadable:true,url:"https://huggingface.co/bartowski/Meta-Llama-3.1-8B-Instruct-GGUF/resolve/main/Meta-Llama-3.1-8B-Instruct-Q4_K_M.gguf"},
 {category:"video",name:"Wan2.1 I2V 14B",size:29*1024*1024*1024,provider:"Hugging Face",downloadable:false,url:"https://huggingface.co/Wan-AI/Wan2.1-I2V-14B-720P"},
 {category:"video",name:"Wan2.1 T2V 1.3B",size:6*1024*1024*1024,provider:"Hugging Face",downloadable:false,url:"https://huggingface.co/Wan-AI/Wan2.1-T2V-1.3B"},
 {category:"multimodal",kind:"image-text-to-text",name:"Gemma 3 4B (obraz + tekst)",size:3.2*1024*1024*1024,provider:"Hugging Face · ggml-org",downloadable:false,url:"https://huggingface.co/ggml-org/gemma-3-4b-it-GGUF"},
 {category:"multimodal",kind:"image-text-to-text",name:"Qwen2.5-VL 7B",size:5.5*1024*1024*1024,provider:"Hugging Face · ggml-org",downloadable:false,url:"https://huggingface.co/ggml-org/Qwen2.5-VL-7B-Instruct-GGUF"},
 {category:"multimodal",kind:"video-text-to-text",name:"SmolVLM2 2.2B (obraz, wideo)",size:1.9*1024*1024*1024,provider:"Hugging Face · ggml-org",downloadable:false,url:"https://huggingface.co/ggml-org/SmolVLM2-2.2B-Instruct-GGUF"},
 {category:"multimodal",kind:"any-to-any",name:"Qwen2.5-Omni 3B (tekst, obraz, dźwięk)",size:3.0*1024*1024*1024,provider:"Hugging Face · ggml-org",downloadable:false,url:"https://huggingface.co/ggml-org/Qwen2.5-Omni-3B-GGUF"},
 {category:"music",name:"ACE-Step v1 3.5B",size:7*1024*1024*1024,provider:"Hugging Face",downloadable:false,url:"https://huggingface.co/ACE-Step/ACE-Step-v1-3.5B"}
];
let modelCategory="chat";
function modelCategoryOf(f){
 const n=(f.name||"").toLowerCase();
 if(mmKindOf(n) || nodes().some(x=>{ const r=rep(x.id); return r&&(r.models||[]).some(m=>m.vision&&m.name===f.name); })) return "multimodal";
 if(/(ace.?step|music|audio.?gen|stable.?audio|yue)/.test(n)) return "music";
 if(/(wan2|\bwan\b|video|sora|hunyuan.*video)/.test(n)) return "video";
 if(/\b(sd|sdxl|stable.?diffusion|flux|diffusion|controlnet|image|upscale)\b/.test(n)||/\.(safetensors|ckpt|pth)$/i.test(n)) return "image";
 if(/(qwen|llama|mistral|gemma|phi|command.?r|deepseek|text)/.test(n)||/\.gguf$/i.test(n)) return "chat";
 return "chat";
}
function clusterCapacity(){
 let maxRam=0,total=0,live=0;
 for(const n of nodes()){ const r=rep(n.id); if(r&&alive(n.id)){ live++; const ram=r.ramBudget||0; maxRam=Math.max(maxRam,ram); total+=ram; } }
 return {maxRam,total,live};
}
function recommendationStatus(m,capacity){
 const need=m.size*1.15+268435456;
 if(capacity.maxRam>=need) return {ok:true,style:"ok",label:"Zmieści się na jednym urządzeniu"};
 const st=S.state.settings;
 if(st.allowSharding && capacity.total>=need) return {ok:true,style:"warn",label:"Możliwe po podziale modelu między urządzenia"};
 return {ok:false,style:"warn",label:"Za duże dla obecnego klastra"};
}
function drawModelCategories(){
 const tabs=$("#modelCategories"), view=$("#modelCategoryView"); if(!tabs||!view)return;
 setHTML(tabs, MODEL_CATEGORIES.map(c=>`<button class="b2 ${c.id===modelCategory?"active":""}" style="margin:3px" onclick="modelCategory='${c.id}';drawModelCategories()">${esc(c.name)}</button>`).join(""));
 const cat=MODEL_CATEGORIES.find(c=>c.id===modelCategory)||MODEL_CATEGORIES[0];
 const local=allModelFiles().filter(f=>{
   const category=modelCategoryOf(f);
   if(modelCategory==="multimodal" && mmKind) return category==="multimodal" && (mmKindOf(f.name)||"image-text-to-text")===mmKind;
   return category===modelCategory || (modelCategory==="text" && category==="chat");
 });
 const capacity=clusterCapacity();
 setHTML(view, `<p class="muted small">${esc(cat.hint)} · Budżet roju: ${capacity.live} urządz., ${fmtB(capacity.total)} łącznie RAM, ${fmtB(capacity.maxRam)} maks. na jednym urządzeniu</p>
   <div class="grid" style="grid-template-columns:1fr 1fr">
    <div><h3>Lokalnie dostępne</h3>${local.length?`<table><tr><th>Model</th><th>Rozmiar</th><th>Urządzenia</th></tr>${local.map(f=>{
      const hs=nodes().filter(n=>{const r=rep(n.id);return r&&alive(n.id)&&reportedFiles(r).some(x=>x.name===f.name)});
      return `<tr><td>${esc(f.name)}</td><td>${fmtB(f.size)}</td><td>${hs.map(n=>`<span class="badge ok">${esc(n.name)}</span>`).join(" ")||"—"}${can("operator")&&hs.some(n=>rep(n.id).modelFiles?.some(x=>x.name===f.name))?` <button class="b2" style="padding:1px 7px;flex:none" title="Usuń model z urządzeń" data-model="${esc(f.name)}" onclick="modelDelDialog(this.dataset.model)">🗑</button>`:""}</td></tr>`;
    }).join("")}</table>`:`<div class="muted small">Brak modeli lokalnych w tej kategorii.</div>`}</div>
    <div>${modelCategory==="multimodal"?`<div style="display:flex;flex-wrap:wrap;gap:5px;margin-bottom:8px"><button class="${mmKind?"b2":"b"}" style="padding:3px 9px" onclick="mmKind='';drawModelCategories()">wszystkie</button>${MM_KINDS.map(k=>`<button class="${mmKind===k.id?"b":"b2"}" style="padding:3px 9px" onclick="mmKind='${k.id}';drawModelCategories()">${esc(k.name)}</button>`).join("")}</div>`:""}
     <h3>Proponowane ze źródeł AI</h3><div class="listcap">${MODEL_CATALOG.filter(m=>m.category===modelCategory&&(!mmKind||modelCategory!=="multimodal"||m.kind===mmKind)).map(m=>{
      const rs=recommendationStatus(m,capacity);
      const downloadLabel=rs.ok?"Pobierz":"Pobierz mimo to";
      const downloadName=m.file||m.name+(m.category==="chat"||m.category==="text"?".gguf":".safetensors");
      return `<div style="border:1px solid var(--line);border-radius:10px;padding:10px;margin:8px 0">
       <div><b>${esc(m.name)}</b> <span class="badge">${esc(m.provider)}</span> ${censorBadge(censorOf(m.url.replace("https://huggingface.co/",""),[],{chat:"text-generation",text:"text-generation",image:"text-to-image",video:"text-to-video",music:"text-to-audio",multimodal:"image-text-to-text"}[m.category]))}</div>
       <div class="small muted" style="margin-top:4px">Wielkość: ${fmtB(m.size)} · <span style="color:${rs.style==="ok"?"var(--ok)":"var(--warn)"}">${esc(rs.label)}</span></div>
       ${m.moe?`<div class="small" style="margin-top:4px"><span class="badge">MoE · ${esc(m.moe)}</span> wiedza dużego modelu, a szybkość małego – na każde słowo czyta tylko część pliku</div>`:""}
       ${m.draftFor?`<div class="small" style="margin-top:4px"><span class="badge">pomocniczy</span> przyspiesza ${esc(m.draftFor)} (dekodowanie spekulatywne) – wystarczy pobrać na to samo urządzenie</div>`:""}
       ${m.downloadable
         ? `<button class="b2" style="margin-top:8px" onclick="proposeModelDownload('${encodeURIComponent(m.url)}','${encodeURIComponent(downloadName)}')">${downloadLabel}</button>`
         : `<button class="b2" style="margin-top:8px" onclick="hfFiles('${esc(m.url.replace("https://huggingface.co/",""))}')">Wybierz pliki…</button> <span class="small muted">${m.kind?esc((MM_KINDS.find(k=>k.id===m.kind)||{}).name||""):"repozytorium wieloplikowe"}</span>`}
       <button class="b2" style="margin-top:8px;margin-left:6px" onclick="hfFiles('${esc(m.url.replace("https://huggingface.co/","").split("/").slice(0,2).join("/"))}')">Opinie, pobrania, zaufanie…</button>
       <a class="small" style="margin-left:8px;color:var(--acc2)" href="${esc(m.url)}" target="_blank" rel="noopener">Strona modelu ↗</a>
      </div>`;
    }).join("")}</div></div>
   </div>`);
}
async function proposeModelDownload(url,name){
  const id=$("#dlNode")&&$("#dlNode").value;
  if(!id){ toast("Nie ma urządzenia do pobrania modelu"); return; }
  try{
    await api(`/api/node/${id}/local/download`,{json:{url:decodeURIComponent(url),dir:"models",name:decodeURIComponent(name)}});
    toast("Pobieranie rozpoczęte");
    $("#dlList")?.scrollIntoView({behavior:"smooth",block:"center"});
  }catch(e){ toast(e.message); }
}
// ---------- Hugging Face: wszystkie modele, kategorie, wyszukiwanie ----------
const HF_GROUPS=[
 {name:"Modele multimodalne",tags:[["image-text-to-text","Obraz + tekst → tekst"],["video-text-to-text","Wideo + tekst → tekst"],["audio-text-to-text","Dźwięk + tekst → tekst"],["any-to-any","Dowolne → dowolne"],["visual-question-answering","Pytania o obraz"],["document-question-answering","Pytania o dokument"],["visual-document-retrieval","Wyszukiwanie w dokumentach"]]},
 {name:"Przetwarzanie języka",tags:[["text-generation","Generowanie tekstu (czat)"],["translation","Tłumaczenie"],["summarization","Streszczanie"],["question-answering","Odpowiadanie na pytania"],["text-classification","Klasyfikacja tekstu"],["token-classification","Rozpoznawanie słów (NER)"],["zero-shot-classification","Klasyfikacja bez przykładów"],["fill-mask","Uzupełnianie luk"],["sentence-similarity","Podobieństwo zdań"],["feature-extraction","Embeddingi (wektory)"],["text-ranking","Ranking tekstów"],["table-question-answering","Pytania o tabele"]]},
 {name:"Obraz i wideo",tags:[["text-to-image","Tekst → obraz"],["image-to-image","Obraz → obraz (edycja)"],["text-to-video","Tekst → wideo"],["image-to-video","Obraz → wideo"],["video-to-video","Wideo → wideo"],["image-to-text","Obraz → tekst (opis)"],["unconditional-image-generation","Generowanie obrazów bez opisu"],["image-classification","Klasyfikacja obrazów"],["object-detection","Wykrywanie obiektów"],["image-segmentation","Segmentacja obrazu"],["depth-estimation","Szacowanie głębi"],["mask-generation","Generowanie masek"],["zero-shot-image-classification","Klasyfikacja obrazów bez przykładów"],["zero-shot-object-detection","Wykrywanie obiektów bez przykładów"],["image-feature-extraction","Cechy obrazu"],["keypoint-detection","Punkty charakterystyczne"],["video-classification","Klasyfikacja wideo"],["text-to-3d","Tekst → 3D"],["image-to-3d","Obraz → 3D"]]},
 {name:"Dźwięk i muzyka",tags:[["text-to-audio","Tekst → dźwięk / muzyka"],["text-to-speech","Tekst → mowa"],["automatic-speech-recognition","Rozpoznawanie mowy"],["audio-to-audio","Dźwięk → dźwięk"],["audio-classification","Klasyfikacja dźwięku"],["voice-activity-detection","Wykrywanie mowy"]]},
 {name:"Dane tabelaryczne",tags:[["tabular-classification","Klasyfikacja tabel"],["tabular-regression","Regresja"],["time-series-forecasting","Prognozowanie szeregów czasowych"]]},
 {name:"Inne",tags:[["reinforcement-learning","Uczenie ze wzmocnieniem"],["robotics","Robotyka"],["graph-ml","Grafy"]]}
];
const HF_TAG_PL=Object.fromEntries(HF_GROUPS.flatMap(g=>g.tags));
let HF={tag:"text-generation",results:null,busy:false};
function drawHF(){
  const box=$("#hfBox"); if(!box) return;
  const f=HF.f||{search:"",sort:"trending",library:"gguf",language:"",license:"",author:"",uncensored:false};
  HF.f=f;
  box.innerHTML=`<h3>Hugging Face – wszystkie modele</h3>
   <p class="muted small">Przeglądaj i wyszukuj modele z Hugging Face według kategorii. Pobrane trafiają do folderu „Modele” wybranego urządzenia (całe repozytorium – do własnego podfolderu).</p>
   ${HF_GROUPS.map(g=>`<div class="small muted" style="margin-top:8px">${esc(g.name)}</div><div style="display:flex;flex-wrap:wrap;gap:4px;margin-top:3px">${g.tags.map(([t,n])=>`<button class="${HF.tag===t?"b":"b2"}" style="padding:3px 9px;font-size:12px" onclick="HF.tag='${t}';hfSearch()">${esc(n)}</button>`).join("")}</div>`).join("")}
   <div class="row" style="margin-top:12px">
    <div style="flex:3"><label>Szukaj (nazwa modelu lub autora)</label><input id="hf_q" value="${esc(f.search)}" placeholder="np. qwen, llama 3, bielik…" onkeydown="if(event.key==='Enter')hfSearch()"></div>
    <div><label>Sortuj</label><select id="hf_sort">${[["trending","Popularne teraz"],["downloads","Najczęściej pobierane"],["likes","Najbardziej lubiane"],["lastModified","Ostatnio zmienione"],["createdAt","Najnowsze"]].map(([v,n])=>`<option value="${v}" ${f.sort===v?"selected":""}>${n}</option>`).join("")}</select></div>
    <div><label>Format / biblioteka</label><select id="hf_lib">${[["","dowolny"],["gguf","GGUF (llama.cpp – działa w roju)"],["transformers","Transformers"],["diffusers","Diffusers"],["safetensors","Safetensors"],["onnx","ONNX"],["mlx","MLX (Apple)"],["sentence-transformers","Sentence Transformers"],["pytorch","PyTorch"]].map(([v,n])=>`<option value="${v}" ${f.library===v?"selected":""}>${n}</option>`).join("")}</select></div>
   </div>
   <div class="row">
    <div><label>Język</label><select id="hf_lang">${[["","dowolny"],["pl","polski"],["en","angielski"],["de","niemiecki"],["uk","ukraiński"],["multilingual","wielojęzyczne"]].map(([v,n])=>`<option value="${v}" ${f.language===v?"selected":""}>${n}</option>`).join("")}</select></div>
    <div><label>Licencja</label><select id="hf_lic">${[["","dowolna"],["apache-2.0","Apache 2.0"],["mit","MIT"],["llama3.1","Llama 3.1"],["llama3.2","Llama 3.2"],["gemma","Gemma"],["cc-by-4.0","CC BY 4.0"],["cc-by-nc-4.0","CC BY-NC 4.0 (niekomercyjna)"],["openrail","OpenRAIL"],["other","inna"]].map(([v,n])=>`<option value="${v}" ${f.license===v?"selected":""}>${n}</option>`).join("")}</select></div>
    <div><label>Autor / organizacja</label><input id="hf_author" value="${esc(f.author)}" placeholder="np. bartowski, ggml-org, speakleash"></div>
   </div>
   <div class="row"><div><label>Cenzura</label><select id="hf_cens">${[["","dowolna"],["unc","🔓 tylko nieocenzurowane"],["cens","🔒 tylko z filtrem bezpieczeństwa"],["base","◐ tylko bazowe"]].map(([v,n])=>`<option value="${v}" ${(f.censor||"")===v?"selected":""}>${n}</option>`).join("")}</select></div><div style="flex:2"></div></div>
   <div style="margin-top:8px;display:flex;gap:8px;align-items:center"><button class="b" onclick="hfSearch()">🔎 Szukaj w kategorii: ${esc(HF_TAG_PL[HF.tag]||HF.tag)}</button>
    ${can("admin")?`<button class="b2" onclick="hfTokenDialog()">Token Hugging Face…</button>`:""}<span class="small muted" id="hfInfo"></span></div>
   <div id="hfRes" style="margin-top:10px"></div>`;
  drawHFResults();
}
function trustBadge(t){ if(!t) return ""; const cls={trusted:"ok",likely:"ok",caution:"warn",untrusted:"err"}[t.level]||""; return `<span class="badge ${cls}" title="${esc((t.reasons||[]).join(" · "))}">${{trusted:"✔",likely:"✓",caution:"!",untrusted:"✖"}[t.level]||""} ${esc(t.label)}</span>`; }
function drawHFResults(){
  const box=$("#hfRes"); if(!box) return;
  if(HF.busy){ box.innerHTML=`<div class="muted small">Szukam na Hugging Face…</div>`; return; }
  if(!HF.results){ box.innerHTML=`<div class="muted small">Wybierz kategorię albo wpisz nazwę i naciśnij „Szukaj”.</div>`; return; }
  const cf=(HF.f&&HF.f.censor)||"";
  const list=HF.results.filter(m=>!cf||censorOf(m.id,m.tags,m.pipeline).lvl===cf);
  if(!list.length){ box.innerHTML=`<div class="muted small">Nic nie znaleziono – zmień filtry (np. format „dowolny” albo cenzura „dowolna”).</div>`; return; }
  box.innerHTML=hfTable(list,{tid:"hft-search"});
}
// tabela modeli z Hugging Face (wyszukiwarka, producenci, aplikacje) – przewijana, z sortowaniem po kliknięciu kolumny
const HFT={}; let hftSeq=0;
function fmtParams(n){ if(!n) return ""; if(n>=1e9) return (n/1e9).toLocaleString("pl-PL",{maximumFractionDigits:n>=1e10?0:1})+" mld"; if(n>=1e6) return Math.round(n/1e6)+" mln"; return n.toLocaleString("pl-PL"); }
const HF_SORTS={
  name:{t:"Model · zaufanie · cenzura",f:m=>(m.id||"").toLowerCase(),txt:true},
  cat:{t:"Kategoria",f:m=>(HF_TAG_PL[m.pipeline]||m.pipeline||"").toLowerCase(),txt:true},
  size:{t:"Rozmiar",f:m=>m.params||(m.storage?m.storage/2:0)},
  dl:{t:"Pobrania (30 dni)",f:m=>m.downloads||0},
  likes:{t:"❤",f:m=>m.likes||0}
};
function hfTable(list,opts={}){
  const id=opts.tid||("hft"+(++hftSeq));
  const prev=HFT[id]; HFT[id]={list,opts:{...opts,tid:id},key:prev?prev.key:"",dir:prev?prev.dir:0};
  return `<div id="${id}">${hfTableInner(id)}</div>`;
}
function hfSort(id,key){
  const t=HFT[id]; if(!t) return;
  // kolejno: malejąco (liczby) / A→Z (tekst), potem odwrotnie, potem bez sortowania
  const first=HF_SORTS[key].txt?1:-1;
  if(t.key!==key){ t.key=key; t.dir=first; } else if(t.dir===first){ t.dir=-first; } else { t.key=""; t.dir=0; }
  const box=document.getElementById(id); if(box) box.innerHTML=hfTableInner(id);
}
function hfTableInner(id){
  const t=HFT[id], opts=t.opts;
  let list=t.list.slice();
  if(t.key){ const f=HF_SORTS[t.key].f; list.sort((a,b)=>{ if(a.missing!==b.missing) return a.missing?1:-1; const x=f(a), y=f(b); return (x<y?-1:x>y?1:0)*t.dir; }); }
  const th=k=>`<th class="sortable" onclick="hfSort('${id}','${k}')" title="Kliknij, aby posortować">${HF_SORTS[k].t} <span class="muted">${t.key===k?(t.dir>0?"▲":"▼"):"↕"}</span></th>`;
  return `<div class="hfscroll"><table><thead><tr>${th("name")}${th("cat")}${th("size")}${th("dl")}${th("likes")}<th></th></tr></thead><tbody>${list.map(m=>{
   if(m.missing) return `<tr><td colspan="6" class="small muted">${esc(m.id)} – ${esc(m.error||"brak na Hugging Face")}</td></tr>`;
   const c=censorOf(m.id,m.tags,m.pipeline);
   return `<tr>
   <td><b>${esc(m.id)}</b> ${opts.unofficial?'<span class="badge err" title="repozytorium nie pochodzi od tej firmy">⚠ NIEOFICJALNE</span>':trustBadge(m.trust)} ${m.gguf?'<span class="badge ok">GGUF</span>':""} ${censorBadge(c)}${m.gated?' <span class="badge err" title="trzeba zaakceptować licencję na stronie modelu i dodać token">licencja</span>':""}${/nc|non-commercial/i.test(m.license||"")?' <span class="badge warn" title="licencja niekomercyjna">tylko niekomercyjnie</span>':""}<div class="small muted">${esc(m.library||"")}${m.license?" · "+esc(m.license):""} · zmieniony ${fmtT(m.updated)}${opts.note&&opts.note[m.id]?" · "+esc(opts.note[m.id]):""}</div></td>
   <td class="small">${esc(HF_TAG_PL[m.pipeline]||m.pipeline||"—")}</td>
   <td class="small" style="white-space:nowrap" title="liczba parametrów modelu i miejsce zajmowane przez całe repozytorium (przy GGUF – wszystkie warianty razem)">${m.params?`<b>${fmtParams(m.params)}</b> param.`:"—"}${m.storage?`<div class="muted">repozytorium ${fmtB(m.storage)}</div>`:""}</td>
   <td class="small" title="pobrania w ostatnich 30 dniach">${Number(m.downloads||0).toLocaleString("pl-PL")}</td><td class="small" title="polubienia">${m.likes||0}</td>
   <td style="white-space:nowrap">${can("operator")?`<button class="b2" onclick="hfFiles('${esc(m.id)}')">Pliki / pobierz</button>`:""}${opts.gguf&&!m.gguf?` <button class="b2" title="wersje GGUF od społeczności (działają w roju)" onclick="hfGgufOf('${esc(m.id)}')">GGUF…</button>`:""} <a class="small" href="https://huggingface.co/${esc(m.id)}" target="_blank" rel="noopener">strona ↗</a></td></tr>`; }).join("")}</tbody></table></div>
   <div class="small muted" style="margin-top:4px">${list.length} modeli · kliknij nagłówek kolumny, aby posortować · Cenzura: 🔓 nieocenzurowany · 🔒 z filtrem bezpieczeństwa producenta · ◐ model bazowy · ❔ nieznane – ocena automatyczna po nazwie i tagach, najedź na znaczek po szczegóły.</div>`;
}
// ---------- cenzura modeli (ocena po nazwie i tagach) ----------
const UNC_RE=/(uncensor|abliterat|unfilter|unalign|decensor|orthogonali|no-?refus|amoral|nsfw|\bdolphin|\blexi\b|heretic|jailbr)/i;
const CN_RE=/(deepseek|qwen|glm|kimi|moonshot|\byi-|01-ai|baichuan|internlm|minimax|hunyuan|ernie|step-?\d|thudm|zai-org)/i;
const CHAT_FAMILY=/(llama|gemma|qwen|mistral|mixtral|ministral|magistral|devstral|phi-?\d|deepseek|command|aya|gpt-oss|granite|bielik|olmo|smollm|falcon|glm|kimi|nemotron|hermes|internlm|yi-)/i;
function censorOf(id,tags,pipeline){
  tags=tags||[]; pipeline=pipeline||""; id=id||"";
  const s=(id+" "+tags.join(" ")).toLowerCase(), author=id.split("/")[0].toLowerCase(), name=(id.split("/")[1]||id).toLowerCase();
  if(UNC_RE.test(s)) return {lvl:"unc",label:"🔓 nieocenzurowany",why:"Nazwa lub tagi wskazują usunięty filtr odmów (np. abliteration, uncensored). Model odpowiada także na prośby, których oficjalne modele odmawiają – również o treści szkodliwe. Używasz na własną odpowiedzialność."};
  const media=/(text-to-image|image-to-image|text-to-video|image-to-video|video-to-video|text-to-audio|text-to-speech|audio-to-audio|unconditional)/.test(pipeline)||/(ace.?step|music|stable.?audio|yue|heartmula|diffusion|sdxl|flux|wan2|ltx|hunyuan.?video|piper|tts)/.test(name);
  if(media) return {lvl:"unk",label:"❔ filtr nieznany",why:"Modele obrazu, wideo, mowy i muzyki zwykle nie mają wbudowanych odmów – ograniczenia wynikają z danych treningowych i licencji (zakazane zastosowania)."};
  if(pipeline&&!/(text-generation|text2text|image-text-to-text|video-text-to-text|audio-text-to-text|any-to-any|conversational|visual-question)/.test(pipeline))
    return {lvl:"na",label:"– nie dotyczy",why:"Model nie prowadzi rozmowy (np. rozpoznawanie mowy, embeddingi, klasyfikacja) – cenzura go nie dotyczy."};
  const cn=CN_RE.test(author+" "+name)?" Modele z Chin mają dodatkowo ograniczenia w tematach politycznych (np. Chiny, Tajwan).":"";
  if(/(^|[-_.])(base|pt|pretrain(ed)?)([-_.]|$)/.test(name)&&!/(instruct|chat|-it\b|-it-|thinking)/.test(name))
    return {lvl:"base",label:"◐ bazowy",why:"Model bazowy, bez dostrajania do rozmowy – zwykle nie odmawia, ale też słabo wykonuje polecenia (dokańcza tekst)."+cn};
  if(/(instruct|chat|-it\b|-it-|_it\b|thinking|assistant|-r1|reason)/.test(name)||CHAT_FAMILY.test(name))
    return {lvl:"cens",label:"🔒 z filtrem bezpieczeństwa",why:"Dostrojony model czatu z filtrem bezpieczeństwa producenta – odmawia części próśb."+cn+" Wersje nieocenzurowane znajdziesz, zaznaczając „Cenzura: tylko nieocenzurowane”."};
  return {lvl:"unk",label:"❔ nieznane",why:"Nie da się ocenić po nazwie – sprawdź opis na stronie modelu."};
}
function censorBadge(c){ const cls={unc:"warn",cens:"",base:"",unk:"",na:""}[c.lvl]||""; return `<span class="badge ${cls}" title="${esc(c.why)} (ocena automatyczna)">${esc(c.label)}</span>`; }
async function hfSearch(){
  const f=HF.f; f.search=$("#hf_q").value.trim(); f.sort=$("#hf_sort").value; f.library=$("#hf_lib").value; f.language=$("#hf_lang").value; f.license=$("#hf_lic").value; f.author=$("#hf_author").value.trim(); f.censor=$("#hf_cens").value; f.uncensored=f.censor==="unc";
  const p=new URLSearchParams({pipeline_tag:HF.tag,sort:f.sort,limit:"50"});
  if(f.search) p.set("search",f.search); if(f.library) p.set("library",f.library); if(f.language) p.set("language",f.language);
  if(f.license) p.set("license",f.license); if(f.author) p.set("author",f.author); if(f.uncensored) p.set("uncensored","1");
  HF.busy=true; drawHF();
  try{ HF.results=await api("/api/hf/models?"+p.toString()); }catch(e){ HF.results=null; toast(e.message); }
  HF.busy=false; drawHF();
}
async function hfFiles(repo){
  modal(`<h3>${esc(repo)}</h3><div class="muted small">Wczytywanie listy plików…</div>`);
  let d; try{ d=await api("/api/hf/files?repo="+encodeURIComponent(repo)); }catch(e){ modal(`<h3>${esc(repo)}</h3><p style="color:var(--err)">${esc(e.message)}</p><button class="b2" onclick="closeModal()">Zamknij</button>`); return; }
  const files=d.files||[], gg=files.filter(f=>/\.gguf$/i.test(f.path)), mm=gg.filter(f=>/mmproj/i.test(f.path));
  let info=null; try{ info=await api("/api/hf/info?repo="+encodeURIComponent(repo)); }catch(e){}
  const t=info&&info.trust;
  const infoHTML=info?`<div style="border:1px solid var(--line);border-radius:10px;padding:10px;margin:8px 0">
    <div>${trustBadge(t)} <span class="small muted">ocena ${t?t.score:0} pkt</span> ${(()=>{ const c=censorOf(repo,info.tags,info.pipeline); return censorBadge(c)+`<div class="small" style="margin-top:4px">${esc(c.why)}</div>`; })()}</div>
    <div class="small" style="margin-top:6px">⬇ ${Number(info.downloads||0).toLocaleString("pl-PL")} pobrań w ostatnich 30 dniach${info.downloadsAll?` · ${Number(info.downloadsAll).toLocaleString("pl-PL")} łącznie`:""} · ❤ ${info.likes||0} polubień · 💬 ${info.discussions||0} dyskusji · autor: <b>${esc(info.author||"")}</b>${info.license?" · licencja: "+esc(info.license):""} · zmieniony ${fmtT(info.updated)}</div>
    <ul class="small" style="margin:6px 0 0 18px">${(t&&t.reasons||[]).map(x=>`<li>${esc(x)}</li>`).join("")}</ul>
    ${(info.opinions||[]).length?`<details style="margin-top:6px"><summary class="small">Opinie społeczności – ostatnie dyskusje (${info.opinions.length})</summary>${info.opinions.map(o=>`<div class="small" style="margin:4px 0">${o.status==="closed"?"✔":"💬"} <a href="${esc(o.url)}" target="_blank" rel="noopener">${esc(o.title)}</a> <span class="muted">· ${esc(o.author||"")} · ${fmtT(o.date)}${o.comments?` · ${o.comments} kom.`:""}</span></div>`).join("")}</details>`:`<div class="small muted" style="margin-top:6px">Brak dyskusji o tym modelu.</div>`}
    <div class="small muted" style="margin-top:6px">Hugging Face nie ma ocen gwiazdkowych – opinie to dyskusje użytkowników na stronie modelu. Ocena zaufania jest wskazówką: autor, popularność, wiek, formaty plików i skan bezpieczeństwa Hugging Face.</div></div>`:"";
  const devs=nodes().filter(n=>alive(n.id));
  modal(`<h3>${esc(repo)}</h3>${infoHTML}<p class="small muted">${files.length} plików · razem ${fmtB(d.total||0)}${gg.length?" · dla roju wybierz jeden wariant GGUF (np. Q4_K_M)":""}${mm.length?" · model multimodalny: zaznacz też plik mmproj":""}</p>
   <div style="max-height:45vh;overflow:auto;border:1px solid var(--line);border-radius:8px;padding:6px">${files.map((f,i)=>`<label class="check small" style="margin:2px 0"><input type="checkbox" class="hfsel" value="${esc(f.path)}" ${gg.length&&(/q4_k_m/i.test(f.path)||/mmproj.*f16/i.test(f.path))&&!/0000[2-9]-of/.test(f.path)?"checked":""}> ${esc(f.path)} <span class="muted">· ${fmtB(f.size)}</span></label>`).join("")}</div>
   <div class="row" style="margin-top:10px"><div><label>Pobierz na urządzenie</label><select id="hfNode">${devs.map(n=>`<option value="${n.id}" ${n.id===($("#providerTarget")?.value||S.self)?"selected":""}>${esc(n.name)} (wolne RAM: ${fmtB((rep(n.id)||{}).ramBudget||0)})</option>`).join("")}</select></div></div>
   <div style="display:flex;flex-wrap:wrap;gap:8px;margin-top:12px"><button class="b" onclick="hfDownload('${esc(repo)}',false)">Pobierz zaznaczone</button><button class="b2" onclick="hfDownload('${esc(repo)}',true)">Pobierz całe repozytorium (${fmtB(d.total||0)})</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
}
async function hfDownload(repo,all){
  const files=all?[]:[...document.querySelectorAll(".hfsel:checked")].map(x=>x.value);
  if(!all&&!files.length){ toast("Zaznacz pliki"); return; }
  try{ const r=await api("/api/hf/download",{json:{repo,files,node:$("#hfNode").value}});
    const node=$("#hfNode")?.value;
    if($("#dlNode")&&node){$("#dlNode").value=node;store.set("downloadNode",node);updateDownloads();}
    closeModal();refresh();
    toast(r.errors&&r.errors.length?"Część plików nie ruszyła: "+r.errors[0]:"Pobieranie ruszyło: "+r.started+" plik."); }catch(e){ toast(e.message); }
}
function hfTokenDialog(){
  modal(`<h3>Token Hugging Face</h3><p class="small">Potrzebny tylko do modeli, które wymagają akceptacji licencji (np. Llama, Gemma). Utwórz token typu „Read” w ustawieniach konta Hugging Face i zaakceptuj licencję na stronie modelu.</p>
   <input id="hfTok" type="password" value="${esc(S.state.settings.hfToken||"")}" placeholder="hf_…"><div style="display:flex;gap:8px;margin-top:10px"><button class="b" onclick="saveSettings(st=>{st.hfToken=$('#hfTok').value.trim()}).then(ok=>{if(!ok)return;closeModal();toast('Zapisano')})">Zapisz</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
}
// ---------- modele producentów i aplikacji ----------
const PROVIDERS=[
 {id:"google",name:"Google",authors:["google"],note:"Otwarte modele Gemma (czat, obraz + tekst), EmbeddingGemma, PaliGemma i inne. Modele Gemini nie są do pobrania."},
 {id:"anthropic",name:"Anthropic",authors:[],closed:true,note:"Anthropic nie udostępnia wag swoich modeli (Claude) – działają tylko w usłudze Anthropic. Na Hugging Face nie ma oficjalnych modeli do pobrania.",unofficial:"claude",unofficialNote:"Modele innych autorów, w nazwie z „Claude” – zwykle dostrojone na odpowiedziach Claude albo podszywające się pod niego. To NIE są modele Anthropic."},
 {id:"openai",name:"OpenAI",authors:["openai"],note:"Otwarte modele gpt-oss (rozumowanie, czat) oraz Whisper (rozpoznawanie mowy) i CLIP. Modele GPT z ChatGPT nie są do pobrania."},
 {id:"meta",name:"Meta",authors:["meta-llama","facebook"],note:"Modele Llama (czat, obraz + tekst) i badawcze modele Meta. Większość wymaga akceptacji licencji na stronie modelu i tokenu Hugging Face."},
 {id:"mistral",name:"Mistral AI",authors:["mistralai"],note:"Mistral, Ministral, Mistral Small, Magistral, Devstral, Voxtral, Pixtral – czat, kod, mowa i obraz."},
 {id:"cohere",name:"Cohere",authors:["CohereLabs","CohereForAI"],note:"Command R / Command A i wielojęzyczne Aya (także po polsku). Licencje zwykle niekomercyjne – sprawdź przy modelu."},
 {id:"deepseek",name:"DeepSeek",authors:["deepseek-ai"],note:"DeepSeek V3 / R1 i mniejsze wersje „distill” (oparte na Qwen i Llama) – te mniejsze zmieszczą się na komputerze domowym."},
 {id:"skild",name:"Skild AI",authors:[],closed:true,note:"Skild AI tworzy modele sterujące robotami (Skild Brain, S1) i udostępnia je tylko przez swoją usługę – wag nie ma do pobrania.",unofficial:"skild",unofficialNote:"Repozytoria innych autorów z „Skild” w nazwie – nieoficjalne."},
 {id:"ssi",name:"Safe Superintelligence ⚠",authors:[],closed:true,experimental:true,note:"Safe Superintelligence (SSI) nie opublikowała dotąd żadnego modelu, wag ani API. Wszystko, co w internecie podaje się za model SSI, jest nieoficjalne.",unofficial:"superintelligence",unofficialNote:"EKSPERYMENTALNE – repozytoria podające się za modele SSI albo związane z nazwą. Nie pochodzą od SSI, mogą być fałszywe lub szkodliwe. Na własną odpowiedzialność."}
];
const APP_MODELS=[
 {id:"acestep",name:"ACE-Step (Python, ComfyUI, YuE2 Studio)",link:"https://github.com/ace-step/ACE-Step-1.5",note:"Muzyka z tekstu i opisu stylu (ACE Studio + StepFun, licencja MIT). Wersja 1.5: base, sft, turbo i XL (4B).",repos:["ACE-Step/acestep-v15-base","ACE-Step/acestep-v15-sft","ACE-Step/acestep-v15-xl-turbo-diffusers","ACE-Step/ACE-Step-v1-3.5B"],search:{search:"ACE-Step",author:"ACE-Step"}},
 {id:"acestepcpp",name:"acestep.cpp (GGUF, procesor)",link:"https://github.com/ServeurpersoCom/acestep.cpp",note:"ACE-Step 1.5 w C++/GGML – działa na samym procesorze, także na słabszych komputerach. Potrzebuje plików .gguf.",search:{search:"ACE-Step-1.5-GGUF",library:"gguf"}},
 {id:"audiocpp",name:"audio.cpp",link:"https://github.com/0xShug0/audio.cpp",note:"Silnik C++/GGML dla wielu modeli dźwięku: ACE-Step 1.5 (z XL), MiniMax Music 3, mowa (ASR/TTS), separacja wokalu.",repos:["CaptainArni/audio.cpp-gguf"],search:{search:"audio.cpp"}},
 {id:"hotstep",name:"HOT-Step (HOT-Step-CPP, HOT-Step-9000)",link:"https://github.com/scragnog/HOT-Step-CPP",note:"Aplikacja do muzyki z ACE-Step 1.5, MiniMax Music 3 i StableStep (Stable Audio 3) na silniku GGML. Zwykle sama pobiera modele w Menedżerze modeli – tu pobierzesz je na dowolne urządzenie roju.",repos:["scragnog/HOT-Step-CPP-StableStep","FenomAI/MiniMax-Music3"],search:{search:"HOT-Step"}},
 {id:"minimax",name:"MiniMax Music 3",link:"https://huggingface.co/MiniMaxAI/MiniMax-Music3",note:"Całe piosenki do 5 minut z wokalem (~11 mld parametrów, ok. 57 GB). Licencja MiniMax-Music3 Community License – użytek niekomercyjny, sprawdź warunki. Oryginał wymaga karty graficznej 24 GB+; wersje GGUF/MLX od społeczności są lżejsze.",repos:["MiniMaxAI/MiniMax-Music3","FenomAI/MiniMax-Music3"],search:{search:"MiniMax-Music3"}},
 {id:"yue",name:"YuE (YuE2 Studio)",link:"https://github.com/multimodal-art-projection/YuE",note:"Piosenki z tekstem i wokalem (modele etapu 1 i 2). Używane przez YuE2 Studio.",search:{search:"YuE",author:"m-a-p"}},
 {id:"heartmula",name:"HeartMuLa",link:"https://github.com/HeartMuLa/heartlib",note:"Rodzina otwartych modeli muzycznych (generowanie piosenek, kodek, rozpoznawanie tekstu).",repos:["HeartMuLa/HeartMuLaGen"],search:{search:"HeartMuLa"}}
];
let PROV={tab:"prov",sel:"google",res:null,busy:false,unofficial:false};
function drawProviders(){
  const box=$("#provBox"); if(!box) return;
  const list=PROV.tab==="prov"?PROVIDERS:APP_MODELS, cur=list.find(x=>x.id===PROV.sel)||list[0];
  box.innerHTML=`<div class="row"><h3 style="flex:3;margin:0">Modele producentów i aplikacji</h3><div style="flex:0 1 auto;max-width:100%">
     <button class="${PROV.tab==="prov"?"b":"b2"}" onclick="PROV={tab:'prov',sel:'google'};drawProviders();provLoad()">Producenci</button>
     <button class="${PROV.tab==="app"?"b":"b2"}" onclick="PROV={tab:'app',sel:'acestep'};drawProviders();provLoad()">Aplikacje muzyczne (YuE2 Studio…)</button></div></div>
   <div style="display:flex;flex-wrap:wrap;gap:5px;margin:10px 0">${list.map(x=>`<button class="${x.id===cur.id?"b":"b2"}" style="padding:4px 10px" onclick="PROV.sel='${x.id}';PROV.res=null;PROV.unofficial=false;drawProviders();provLoad()">${esc(x.name)}</button>`).join("")}</div>
   <div class="small" style="padding:8px 10px;border:1px solid ${cur.experimental?"var(--warn)":"var(--line)"};border-radius:10px">${esc(cur.note)}${cur.link?` · <a target="_blank" rel="noopener" style="color:var(--acc2)" href="${esc(cur.link)}">strona projektu ↗</a>`:""}
    ${PROV.tab==="app"?`<div class="muted" style="margin-top:4px">Pobrane repozytorium trafia do folderu Modele/&lt;autor&gt;__&lt;nazwa&gt; wybranego urządzenia – wskaż ten folder w aplikacji (np. YuE2 Studio, HOT-Step) albo zrób z niego narzędzie w zakładce Narzędzia.</div>`:""}
    ${cur.closed&&cur.unofficial?`<div style="margin-top:6px"><button class="b2" onclick="provUnofficial()">${cur.experimental?"⚠ Pokaż nieoficjalne (eksperymentalne)":"Pokaż nieoficjalne repozytoria"}</button></div>`:""}</div>
   ${can("operator")?`<label>Pobierz na urządzenie<select id="providerTarget" onchange="store.set('providerTarget',this.value)">${nodes().filter(n=>alive(n.id)).map(n=>`<option value="${esc(n.id)}" ${n.id===store.get("providerTarget",S.self)?"selected":""}>${esc(n.name)}</option>`).join("")}</select></label>`:""}
   <div id="provRes" style="margin-top:10px">${PROV.busy?'<div class="muted small">Wczytywanie z Hugging Face…</div>':PROV.res?(PROV.res.length?(PROV.unofficial?`<div class="small" style="color:var(--warn);margin-bottom:6px">${esc(cur.unofficialNote)}</div>`:"")+hfTable(PROV.res,{gguf:true,unofficial:PROV.unofficial,tid:"hft-prov"}):'<div class="muted small">Brak modeli.</div>'):(cur.closed?'':'<div class="muted small">Kliknij producenta albo aplikację, aby wczytać modele.</div>')}</div>`;
}
async function provLoad(){
  const list=PROV.tab==="prov"?PROVIDERS:APP_MODELS, cur=list.find(x=>x.id===PROV.sel)||list[0];
  if(cur.closed){ PROV.res=null; drawProviders(); return; }
  PROV.busy=true; drawProviders();
  try{
    let res=[];
    if(cur.repos&&cur.repos.length) res=res.concat(await api("/api/hf/batch?repos="+encodeURIComponent(cur.repos.join(","))));
    const qs=cur.authors?cur.authors.map(a=>({author:a})):[cur.search];
    for(const q of qs){ const p=new URLSearchParams({sort:"downloads",limit:"40",...q}); try{ res=res.concat(await api("/api/hf/models?"+p)); }catch(e){} }
    const seen=new Set(); PROV.res=res.filter(m=>m&&!seen.has(m.id)&&seen.add(m.id));
  }catch(e){ PROV.res=[]; toast(e.message); }
  PROV.busy=false; drawProviders();
}
async function provUnofficial(){
  const cur=PROVIDERS.find(x=>x.id===PROV.sel);
  if(!confirm((cur.experimental?"EKSPERYMENTALNE – na własną odpowiedzialność.\n\n":"")+cur.unofficialNote+"\n\nPokazać takie repozytoria?")) return;
  PROV.busy=true; PROV.unofficial=true; drawProviders();
  try{ PROV.res=await api("/api/hf/models?"+new URLSearchParams({search:cur.unofficial,sort:"downloads",limit:"40"})); }catch(e){ PROV.res=[]; toast(e.message); }
  PROV.busy=false; drawProviders();
}
// wersje GGUF modelu od społeczności (bartowski, unsloth, ggml-org…) – działają w roju
async function hfGgufOf(repo){
  const name=repo.split("/")[1]||repo;
  modal(`<h3>Wersje GGUF: ${esc(name)}</h3><div class="muted small">Szukam…</div>`);
  let r=[]; try{ r=await api("/api/hf/models?"+new URLSearchParams({search:name,library:"gguf",sort:"downloads",limit:"30"})); }catch(e){ modal(`<h3>Wersje GGUF</h3><p style="color:var(--err)">${esc(e.message)}</p><button class="b2" onclick="closeModal()">Zamknij</button>`); return; }
  modal(`<h3>Wersje GGUF: ${esc(name)}</h3><p class="small muted">Konwersje do formatu GGUF przygotowane przez społeczność – działają w roju (llama.cpp). Sprawdź zaufanie autora.</p>${r.length?hfTable(r):'<div class="muted small">Nie znaleziono wersji GGUF.</div>'}<div style="margin-top:10px"><button class="b2" onclick="closeModal()">Zamknij</button></div>`);
}
async function setPreferredModel(name){
  if(!can("admin")) return;

  if(await saveSettings(st=>{
    st.defaultModel=st.defaultModel===name?"auto":name;
  })){
    toast(t("Zapisano"));
    updModels();
  }
}

function preferredModelButton(name){
  const active=S.state.settings.defaultModel===name;

  return `<button class="b2"
    data-model="${esc(name)}"
    aria-pressed="${active}"
    ${can("admin")?"":"disabled"}
    title="${esc(t("Model domyślny dla „auto”"))}"
    onclick="setPreferredModel(this.dataset.model)"
    style="padding:2px 8px;color:${active?"var(--acc)":"var(--text)"}">${active?"★":"☆"}</button>`;
}

function updModels(){
  drawModelCluster(true);
  drawModelFiles();
  if($("#hfBox")&&!$("#hfBox").innerHTML) drawHF();
  if($("#provBox")&&!$("#provBox").innerHTML){ drawProviders(); provLoad(); }
  drawModelCategories();
  const box=$("#modelMatrix"); if(!box) return;
  const ns=nodes(); const names=new Set(); for(const n of ns){ const r=rep(n.id); if(r) (r.models||[]).forEach(m=>names.add(m.name)); }
  const list=[...names].sort();
  setHTML(box, list.length?`<table class="matrix"><tr><th>Model</th><th>Rozmiar</th>${ns.map(n=>`<th>${esc(n.name)}</th>`).join("")}</tr>${list.map(name=>{
    let size=0; const cells=ns.map(n=>{ const r=rep(n.id); const m=r&&(r.models||[]).find(x=>x.name===name); if(!m) return `<td class="muted">·</td>`; if(m.size) size=m.size;
      if(m.loaded) return `<td style="color:var(--acc2)">●</td>`; if(m.source!=="local") return `<td title="${esc(m.source)}">✓ ${esc(m.source)}</td>`;
      const fits = m.size*1.15+268435456 <= r.ramBudget; return `<td style="color:${fits?"var(--text)":"var(--warn)"}">${fits?"✓":"◐"}</td>`; }).join("");
    return `<tr><td>${preferredModelButton(name)} ${esc(name)}</td><td class="small">${size?fmtB(size):"—"}</td>${cells}</tr>`; }).join("")}</table>`:`<div class="muted">Żadne urządzenie nie zgłosiło modeli. Pobierz model poniżej albo ustaw folder modeli / serwer Ollama w zakładce Urządzenia.</div>`);
  updateDownloads();
}
function updateDownloads(){
  const target=$("#dlNode"),list=$("#dlList"); if(!target||!list)return;
  const id=target.value,r=id&&rep(id);
  const completed=(rep(S.self)?.downloads||[]).filter(x=>x.status==="gotowe").map(x=>x.id+":"+x.finished).join(",");
  if(list.completed!==undefined&&list.completed!==completed)list.onComplete?.();
  list.completed=completed;
  if($("#dlRec")) $("#dlRec").textContent = r&&r.bench ? r.bench.recText : "Uruchom test wydajności tego urządzenia (zakładka Urządzenia), aby zobaczyć zalecany rozmiar modelu.";
  const keepH=r?(r.dlKeepHours||0):0, keepMs=keepH<0?0:(keepH||24)*3600e3;
  const fin=r?(r.downloads||[]).filter(d=>d.status!=="pobieranie"):[];
  if($("#dlList")) setHTML($("#dlList"), r&&(r.downloads||[]).length ? `<div class="row" style="align-items:center;margin-top:4px">
     <b class="small" style="flex:3">Pobrania na tym urządzeniu</b>
     <div style="flex:0 0 auto;display:flex;gap:6px;align-items:center;flex-wrap:wrap">
      <label class="small muted" style="margin:0">Gotowe chowaj po</label>
      <select class="small" style="width:auto" onchange="dlKeepSet('${id}',+this.value)">${[[1,"1 h"],[0,"24 h"],[168,"7 dniach"],[-1,"nigdy"]].map(([v,t])=>`<option value="${v}" ${keepH===v?"selected":""}>${t}</option>`).join("")}</select>
      ${fin.length?`<button class="b2" onclick="dlRemoveDialog('${id}','')">🧹 Wyczyść zakończone (${fin.length})</button>`:""}</div></div>`+r.downloads.map(d=>{
    const pct=d.total?Math.max(0,Math.min(100,d.done/d.total*100)):0;
    const eta=d.status==="pobieranie"&&d.speed>0&&d.total>0?` · zostało ${Math.max(0,Math.ceil((d.total-d.done)/d.speed))} s`:"";
    const left=d.status==="gotowe"&&keepMs&&d.finished?Math.max(1,Math.ceil((new Date(d.finished).getTime()+keepMs-Date.now())/3600e3)):0;
    return `<div class="small" style="margin:8px 0"><div style="display:flex;gap:8px;align-items:flex-start"><div style="flex:1;min-width:0"><b>${esc(d.name)}</b> – ${esc(d.status)}${left?` <span class="muted">(zniknie z listy za ${left} h)</span>`:""}</div>
    ${d.status!=="pobieranie"?`<button class="b2" style="padding:2px 8px;flex:none" title="Usuń z listy" onclick="dlRemoveDialog('${id}','${esc(d.id)}')">✕</button>`:""}</div>
    ${d.total?`<div class="muted" style="margin-top:3px">${fmtB(d.done)} / ${fmtB(d.total)} (${pct.toFixed(0)}%)${d.speed?` · ${fmtB(d.speed)}/s${eta}`:""}</div>`:(d.done?`<div class="muted">${fmtB(d.done)} pobrano${d.speed?` · ${fmtB(d.speed)}/s`:""}</div>`:"")}
    ${d.total?`<div class="bar"><i style="width:${pct.toFixed(0)}%"></i></div>`:""}${d.error?`<span style="color:var(--warn)">${esc(d.error)}</span>`:""}
    ${d.status==="pobieranie"?`<button class="b2" onclick="api('/api/node/${id}/local/download/${d.id}/cancel',{json:{}}).then(()=>{toast('Anulowano');refresh()}).catch(e=>toast(e.message))">Anuluj</button>`:(d.url?`<button class="b2" onclick="dlRedownload('${id}','${esc(d.id)}')">⟳ Pobierz ponownie</button>`:"")}</div>`;
  }).join("") : `<p class="small muted">${t("Brak pobrań")}</p>`);
}

// dlRemoveDialog – remove one finished download (did) or all finished ones (did="") from the list,
// with or without the files.
function dlRemoveDialog(node,did){
  const r=rep(node); if(!r) return;
  const list=(r.downloads||[]).filter(d=>d.status!=="pobieranie"&&(!did||d.id===did));
  if(!list.length) return;
  const withFile=list.filter(d=>d.status==="gotowe"), size=withFile.reduce((a,d)=>a+(d.total||d.done||0),0);
  const what=did?`„${esc(list[0].name)}”`:`${list.length} zakończonych pobrań`;
  modal(`<h3>Usuń z listy: ${what}</h3>
   <p class="small muted">Urządzenie: ${esc(nodeName(node))}. Wpis znika tylko z tej listy. Usunięcie z plikami kasuje też pobrane pliki z dysku${withFile.some(d=>d.dir==="models")?" – model zniknie z roju na tym urządzeniu (jeśli rój trzyma jego kopie, może go pobrać ponownie)":""}.</p>
   ${list.length>1?`<ul class="small" style="padding-left:18px;max-height:160px;overflow:auto">${list.map(d=>`<li>${esc(d.name)} – ${esc(d.status)}</li>`).join("")}</ul>`:""}
   <div style="display:flex;flex-wrap:wrap;gap:6px;margin-top:10px">
    <button class="b" id="dlrEntry">Usuń ${did?"wpis":"wpisy"} (pliki zostają)</button>
    ${withFile.length?`<button class="b2 danger" id="dlrFiles">Usuń ${did?"wpis i plik":"wpisy i pliki"} (${fmtB(size)})</button>`:""}
    <button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  const go=async file=>{ closeModal(); try{
      const res=await api(`/api/node/${node}/local/`+(did?`download/${encodeURIComponent(did)}/remove`:"downloads/clear"),{json:{file}});
      toast(file?`Usunięto ${res.removed} wpis(y), zwolniono ${fmtB(res.freed||0)}`:`Usunięto ${res.removed} wpis(y)`);
      if(res.errors&&res.errors.length) toast(res.errors[0]);
      refresh();
    }catch(e){ toast(e.message); } };
  $("#dlrEntry").onclick=()=>go(false);
  if($("#dlrFiles")) $("#dlrFiles").onclick=()=>go(true);
}
async function dlKeepSet(node,hours){ try{ await api(`/api/node/${node}/local/downloads/keep`,{json:{hours}}); toast("Zapisano"); refresh(); }catch(e){ toast(e.message); } }
// dlRedownload – restart a finished/failed/cancelled download from its stored source URL.
async function dlRedownload(node,did){
  const r=rep(node), d=r&&(r.downloads||[]).find(x=>x.id===did);
  if(!d||!d.url){ toast("Brak zapisanego adresu – pobierz z listy modeli"); return; }
  try{ await api(`/api/node/${node}/local/download`,{json:{url:d.url,dir:d.dir,name:d.name}}); toast("Pobieranie ponowione"); refresh(); }catch(e){ toast(e.message); }
}

let DEV_OPEN = null;
// ================= podział obliczeń =================
const computeModes = {
  auto:"Automatyczny", speed:"Maksymalna wydajność", balanced:"Równomierne obciążenie",
  eco:"Oszczędzanie energii", manual:"Ręczny podział modelu"
};
function openCPUTest(){
  const ns=nodes().filter(n=>alive(n.id)||n.id===S.self);
  modal(`<h3>Test CPU</h3><form id="cpuTest">
    <label for="cpuNode">Urządzenie</label><select id="cpuNode">${ns.map(n=>`<option value="${esc(n.id)}" ${n.id===S.self?"selected":""}>${esc(n.name)}</option>`).join("")}</select>
    <div class="row"><div><label for="cpuThreads">Liczba wątków</label><input id="cpuThreads" required type="number" min="1"></div>
    <div><label for="cpuDuration">Sekundy na próbę</label><input id="cpuDuration" required type="number" min="1" max="30" value="5"></div></div>
    <label for="cpuLoad">Obciążenie na wątek</label>
    <div class="row"><input id="cpuLoad" type="range" min="10" max="100" step="5" value="75"><output id="cpuPct">75%</output></div>
    <p class="small muted">Test mierzy GFLOPS dla jednego wątku i wybranej liczby wątków. Nie zmienia przydziału mocy.</p>
    <progress style="width:100%" value="0" max="1"></progress>
    <div class="kv"><span>1 wątek</span><strong id="cpuOne">—</strong><span id="cpuManyLabel">Wiele wątków</span><strong id="cpuMany">—</strong></div>
    <p role="status" id="cpuStatus"></p>
    <div class="row"><button class="b" type="submit">Start</button><button class="b2" type="button" id="cpuStop" disabled>Stop</button>
    <button class="b2" type="button" onclick="closeModal()">Zamknij</button></div></form>`);
  const form=$("#cpuTest"),node=$("#cpuNode"),threads=$("#cpuThreads"),duration=$("#cpuDuration"),load=$("#cpuLoad"),
    one=$("#cpuOne"),many=$("#cpuMany"),status=$("#cpuStatus"),stop=$("#cpuStop"),bar=form.querySelector("progress");
  function reset(){
    one.textContent=many.textContent="—";status.textContent="";bar.value=0;
    $("#cpuPct").textContent=load.value+"%";
    $("#cpuManyLabel").textContent=t("Wiele wątków")+" ("+threads.value+")";
  }
  node.onchange=()=>{threads.max=threads.value=rep(node.value)?.metrics?.cores||1;reset();};
  node.onchange();form.oninput=reset;
  form.onsubmit=async e=>{
    e.preventDefault();if(!stop.disabled)return;
    const controller=new AbortController(),seconds=+duration.value,counts=+threads.value===1?[1]:[1,+threads.value];
    cancelModalWork=stop.onclick=()=>controller.abort();
    const busy=v=>{stop.disabled=!v;form.querySelectorAll("input,select,[type=submit]").forEach(el=>el.disabled=v);};
    reset(); busy(true);
    let timer;
    try{
      for(const [i,count] of counts.entries()){
        status.textContent=t("Test w toku…")+" "+(i+1)+"/"+counts.length;
        const start=performance.now();
        timer=setInterval(()=>bar.value=(i+Math.min(.99,(performance.now()-start)/1000/seconds))/counts.length,120);
        const result=await api(`/api/node/${encodeURIComponent(node.value)}/local/cpu-test`,
          {signal:controller.signal,json:{threads:count,load:+load.value,seconds}});
        clearInterval(timer);
        (i?many:one).textContent=result.gflops.toFixed(2)+" GFLOPS";
        bar.value=(i+1)/counts.length;
      }
      status.textContent=t("Test zakończony");
    }catch(err){status.textContent=controller.signal.aborted?t("Przerwano test"):err.message;}
    finally{clearInterval(timer);busy(false);if(form.isConnected)cancelModalWork=null;}
  };
}
const fleetLabels={all:"Wszystkie urządzenia",issues:"Wymagają uwagi",offline:"Offline",missing:"Brak pomiaru CPU",app:"Tylko CPU SWARM",high:"CPU ≥ 90%",busy:"Wykonują zadania"};
function fleetPage(ns,form,running){
  const filter=$("#fleetFilter"),query=$("#fleetQuery").value.trim().toLowerCase();
  const counts=Object.fromEntries(Object.keys(fleetLabels).map(k=>[k,0]));
  const busy=new Set(running.flatMap(j=>taskAllocation(j).parts.map(p=>p.id)));
  const filtered=ns.filter(n=>{
    const r=rep(n.id),on=alive(n.id),m=r?.metrics||{},v=m.cpuPercent;
    const missing=on&&(!Number.isFinite(v)||v<0),high=on&&v>=90;
    const flags={all:true,offline:!on,missing,high,app:on&&!missing&&["swarm","core"].includes(m.cpuScope),
      busy:on&&busy.has(n.id),issues:!on||missing||high||r?.accepting===false};
    for(const k in counts)if(flags[k])counts[k]++;
    return flags[filter.value]&&(!query||[n.name,n.platform,n.http,n.id].some(x=>x?.toLowerCase().includes(query)));
  });
  for(const opt of filter.options){
    const value=t(fleetLabels[opt.value])+" ("+counts[opt.value]+")";
    if(opt.textContent!==value)opt.textContent=value;
  }
  const size=24;
  form.page=Math.max(0,Math.min(form.page,Math.ceil(filtered.length/size)-1));
  const start=form.page*size,end=Math.min(start+size,filtered.length);
  $("#fleetCount").textContent=`${end?start+1:0}–${end} / ${filtered.length} · ${t("Offline")} ${counts.offline} · ${t("Brak pomiaru CPU")} ${counts.missing}`;
  $("#fleetPrev").disabled=!start;$("#fleetNext").disabled=end>=filtered.length;
  return filtered.slice(start,end);
}
function vMoc(){
  const base=S.state.settings,cfg=base.compute||{}, editable=can("admin")&&isCoordinator();
  $("#main").innerHTML=bannerHTML()+`<section id="compute">
    <div class="row"><h3 style="flex:1;margin:0">Moc obliczeniowa</h3><button class="b2" onclick="goTab('modele')">Modele</button></div>
    <div id="powerSummary" class="powerGrid"></div>
    <form class="card" id="powerForm">
     <label for="powerMode">Tryb podziału obliczeń</label>
   <label class="check"><input type="checkbox" id="s_sh" ${editable?"":"disabled"} ${base.allowSharding?"checked":""}> Dziel duże modele między urządzenia (llama.cpp RPC)</label>
     <select id="powerMode" ${editable?"":"disabled"}>${Object.entries(computeModes).map(([v,n])=>`<option value="${v}">${n}</option>`).join("")}</select>
     <div id="powerInputs" class="powerGrid"></div>
     <div class="small muted" style="margin:10px 0">Nowy podział modelu obowiązuje od następnego wczytania. Aktywne zadania zachowują swój przydział.</div>
     <div class="row"><span id="powerSum" role="status"></span>${can("operator")?'<button type="button" class="b2" id="powerBench">Test CPU</button>':""}${editable?'<button class="b" type="submit">Zapisz</button>':""}</div>
    </form>
    <div class="card balanceBox" id="powerBalance"></div>
    <div class="card" id="fleet">
      <div class="row"><input type="search" id="fleetQuery" aria-label="Szukaj urządzenia" placeholder="Szukaj urządzenia">
       <select id="fleetFilter" aria-label="Filtr urządzeń">
       ${Object.entries(fleetLabels).map(([v,n])=>`<option value="${v}">${esc(t(n))}</option>`).join("")}</select></div>
      <div class="powerTop"><span id="fleetCount" role="status"></span>
       <div><button class="b2" id="fleetPrev" aria-label="Poprzednia strona">‹</button>
       <button class="b2" id="fleetNext" aria-label="Następna strona">›</button></div></div>
    </div>
    <div id="powerClients" class="powerGrid"></div>
    <div id="powerSpeeds" class="card"></div>
  </section>`;
  const form=$("#powerForm"),mode=$("#powerMode"),fields=$("#powerInputs"),sum=$("#powerSum");
  if($("#powerBench"))$("#powerBench").onclick=openCPUTest;
  form.samples=new Map();form.page=0;
  $("#fleetQuery").oninput=$("#fleetFilter").onchange=()=>{form.page=0;updMoc();};
  $("#fleetPrev").onclick=()=>{form.page--;updMoc();};
  $("#fleetNext").onclick=()=>{form.page++;updMoc();};
  mode.value=cfg.mode||"auto";
  function percentages(){
    const values=Object.create(null);
    for(const input of fields.querySelectorAll("input")) values[input.dataset.client]=input.valueAsNumber;
    return values;
  }
  function check(){
    const manual=mode.value==="manual";
    fields.hidden=!manual;
    for(const input of fields.querySelectorAll("input")) input.disabled=!manual||!editable;
    const total=Object.values(percentages()).reduce((a,b)=>a+b,0);
    sum.textContent=manual?(Number.isFinite(total)?total:"—")+" / 100%":"";
    if(editable)form.querySelector("button[type=submit]").disabled=form.saving||manual&&total!==100;
  }
  function sync(){
    if(mode.value!=="manual"){fields.hidden=true;return;}
    const ns=nodes(),signature=JSON.stringify(ns.map(n=>[n.id,n.name]));
    if(signature===form.signature)return;
    const current=percentages();
    form.signature=signature;
    fields.innerHTML=ns.map(n=>`<label><span data-notr>${esc(n.name)}</span> %
      <input type="number" min="0" max="100" step="1" required data-client="${esc(n.id)}" value="${esc(current[n.id]??cfg.percent?.[n.id]??0)}"></label>`).join("");
    check();
  }
  form.sync=sync;
  form.oninput=()=>{form.dirty=true;check();};
  mode.onchange=()=>{sync();form.oninput();};
  form.onsubmit=async e=>{
    e.preventDefault();
    if(!editable||form.saving||form.querySelector("button[type=submit]").disabled||!form.reportValidity())return;
    const policy={...cfg,mode:mode.value};
    if(policy.mode==="manual") policy.percent=percentages();
    form.saving=true;check();
    try{
      if(await saveSettings(st=>{st.compute=policy;st.allowSharding=$("#s_sh").checked;},base)){
        form.config=JSON.stringify(S.state.settings.compute||{});
        form.dirty=false;vMoc();
        toast("Zapisano");
      }
    }finally{form.saving=false;check();}
  };
  updMoc();
}
function updMoc(){
  const form=$("#powerForm");if(!form)return;
  const cfg=S.state.settings.compute||{};
  if(!form.dirty&&!form.saving&&form.config!==JSON.stringify(cfg)){
    if(form.config!==undefined){vMoc();return;}
    form.config=JSON.stringify(cfg);
  }
  form.sync();
  const ns=nodes(),live=ns.filter(n=>alive(n.id)),all=jobs(),running=all.filter(j=>j.status==="running");
  const ready=live.filter(n=>rep(n.id).accepting);
  const sum=f=>ready.reduce((v,n)=>v+(f(rep(n.id))||0),0);
  const stat=(v,k)=>`<div class="card stat"><div class="v">${v}</div><div class="l">${k}</div></div>`;
  const measured=ready.filter(n=>rep(n.id).bench?.gflops>0).length;
  setHTML($("#powerSummary"),stat(ready.length+" / "+ns.length,"Przyjmują zadania")+
    stat(measured?sum(r=>r.bench?.gflops).toFixed(1):"—","GFLOPS · CPU")+
    stat(fmtB(sum(r=>r.metrics?.ramAvail)),"Dostępny RAM")+
    stat(running.length,"Zadania w toku"));
  const shares=modelShares();
  const num=(n,suffix)=>Number.isFinite(n)&&n>=0?n.toFixed(1)+suffix:"—";
  setHTML($("#powerBalance"),balanceHTML(all));
  setHTML($("#powerClients"),fleetPage(ns,form,running).map(n=>{
    const r=rep(n.id),on=alive(n.id),m=on?r.metrics||{}:{},b=r?.bench;
    const local=running.filter(j=>j.node===n.id||j.rpcNodes?.includes(n.id)||(r?.rpc&&j.rpc?.includes(r.rpc)));
    const history=form.samples.get(n.id)||[];
    if(!on)history.length=0;
    else if(m.cpuPercent>=0&&history.at(-1)?.time!==r.receivedAt){
      history.push({time:r.receivedAt,v:Math.min(100,m.cpuPercent)});
      if(history.length>36)history.shift();
    }
    form.samples.set(n.id,history);
    const graph=history.map(x=>`<i style="height:${Math.max(2,x.v)}%"></i>`).join("");
    const status=!on?"Offline":r.accepting?"Online":esc(r.reason||"Nie przyjmuje zadań");
    const assignments=local.map(j=>{
      const portion=taskAllocation(j).parts.find(p=>p.id===n.id)?.pct;
      return `<div class="powerAssignment"><b data-notr>${esc(j.runModel||j.tool||j.model)}</b> ${portion>0?" · "+portion.toFixed(1)+"%":""}</div>`;
    }).join("");
    return `<article class="card" data-row="${esc(n.id)}">
      <div class="powerTop"><b data-notr>${esc(n.name)}</b><span class="small" style="color:var(--${on&&r.accepting?"ok":"warn"})">${status}</span></div>
      <div class="powerTop"><span>${cpuLabel(m)}</span><strong>${on?esc(cpuValue(m)):t("Offline")}</strong></div>
      <div class="powerHistory" aria-hidden="true">${graph}</div>
      <div class="powerTop"><span>RAM</span><span>${on?fmtB(m.ramAvail)+" / "+fmtB(m.ramTotal):"—"}</span></div>
      <div class="powerTop small muted"><span>${num(b?.gflops," GFLOPS")}</span><span>${num(b?.memGBs," GB/s")}</span></div>
      <div class="powerTop small muted"><span>${num(m.tempC," °C")}</span><span>${num(m.battery,"%")}</span></div>
      ${assignments||on&&shares[n.id]&&sharesHTML(shares[n.id],n.id)||""}
    </article>`;
  }).join(""));
  const recent=all.filter(j=>j.status==="done"&&!j.warmup&&j.speed?.tokS>0&&j.speed.tokens>=16).slice(0,8);
  setHTML($("#powerSpeeds"),'<h3>Ostatnie pomiary</h3>'+ (recent.map(j=>
    `<div class="powerTop"><span data-notr>${esc(j.runModel||j.model)}<br><small class="muted">${[...new Set([j.node,...j.rpcNodes||[]])].filter(Boolean).map(id=>esc(nodeName(id))).join(" + ")}</small></span><b>${num(j.speed.tokS," tok/s")}</b></div>`
  ).join("")||"—"));
}

function vUrzadzenia(){
  $("#main").innerHTML = bannerHTML()+`<div class="row" style="margin-bottom:12px"><h3 style="margin:0;flex:3">Urządzenia</h3><div style="flex:0 0 auto"><button class="b" onclick="addDevice()">+ Dodaj urządzenie</button></div></div>
  <div id="devEdit"></div><div id="devList"></div>
  <div class="card" id="modeBox" style="margin-top:14px">${modeBoxHTML()}</div>`;
  updDevList(); if(DEV_OPEN && can("operator")) editDevice(DEV_OPEN); // aktualizacje przeniesione do „Ustawień”; tu per‑urządzenie (kolumna Wersja + „Aktualizuj”)
}
function drawUpdates(){
  const box=$("#updBox"); if(!box||!S) return;
  const st=S.state.settings, u=S.state.update||{}, run=S.state.updateRun||{};
  const rel=st.updateChannel==="stable"?u.stable:u.beta;
  const outd=nodes().filter(n=>{ const r=rep(n.id); return r&&alive(n.id)&&r.update&&r.update.available; });
  const busy=nodes().filter(n=>{ const r=rep(n.id); return r&&r.update&&r.update.state; });
  setHTML(box, `<div class="card" style="margin-bottom:14px"><div class="row"><h3 style="flex:3;margin:0">⬆ Aktualizacje</h3>
   <div style="flex:0 0 auto;display:flex;gap:6px">${can("operator")?`<button class="b2" onclick="updAct('check')">Sprawdź teraz</button>`:""}
   ${can("operator")&&outd.length&&!run.active?`<button class="b" onclick="updAct('all')">⬆ Aktualizuj wszystkie (${outd.length})</button>`:""}
   ${can("operator")&&run.active?`<button class="b2" onclick="updAct('stop')">Przerwij kolejkę</button>`:""}</div></div>
   <p class="small" style="margin:8px 0 0">${rel?`Najnowsze wydanie (${st.updateChannel==="stable"?"stabilne":"beta"}): <b>${esc(rel.tag)}</b> · ${fmtT(rel.published)}`:"Brak informacji o wydaniach"}${u.checked&&!u.checked.startsWith("0001")?` · sprawdzono ${fmtT(u.checked)}`:""}${u.error?` · <span style="color:var(--err)">${esc(u.error)}</span>`:""}</p>

   ${outd.length?`<p class="small muted">Do aktualizacji: ${outd.map(n=>esc(n.name)).join(", ")}. Urządzenia aktualizują się po kolei, koordynator na końcu – rój cały czas działa.</p>`:rel?`<p class="small muted">Wszystkie działające urządzenia mają najnowszą wersję.</p>`:""}
   ${updProgressHTML(run,busy)}
   ${can("admin")?`<div class="row" style="margin-top:8px"><div><label>Kanał</label><select id="u_ch" onchange="updSet()"><option value="beta" ${st.updateChannel!=="stable"?"selected":""}>beta – najnowsze wersje do testów</option><option value="stable" ${st.updateChannel==="stable"?"selected":""}>stabilne – tylko zatwierdzone</option></select></div>
     <div><label>Nowa wersja</label><select id="u_auto" onchange="updSet()">${[["ask","zapytaj o instalację na każdym urządzeniu"],["notify","tylko pokaż, zainstaluję sam"],["install","instaluj automatycznie (po kolei)"]].map(([v,t])=>`<option value="${v}" ${(st.updateAuto||"ask")===v?"selected":""}>${t}</option>`).join("")}</select></div></div>
     <div class="row"><div><label>Przed instalacją</label><select id="u_rs" onchange="updSet()"><option value="drain" ${st.updateRestart!=="now"?"selected":""}>dokończ bieżące zadania (nie bierz nowych)</option><option value="now" ${st.updateRestart==="now"?"selected":""}>instaluj od razu (zadania przejmą inne urządzenia)</option></select></div>
      <div><label>Czekaj na zadania najwyżej (min)</label><input id="u_dm" type="number" min="1" max="240" value="${st.updateDrainMin||15}" onchange="updSet()"></div></div>
     <div class="row"><div><label>Po aktualizacji – modele w pamięci</label><select id="u_mod" onchange="updSet()"><option value="keep" ${st.updateModels!=="reload"?"selected":""}>działają dalej (bez ponownego wczytywania)</option><option value="reload" ${st.updateModels==="reload"?"selected":""}>wczytaj od nowa</option></select></div></div>
     <div class="row" style="margin-top:6px;align-items:center"><div class="small" style="flex:3">🔓 <b>Bez pytania</b>: ${(()=>{const sl=nodes().filter(n=>(st.updateSilent||{})[n.id]); return sl.length?sl.map(n=>esc(n.name)).join(", "):"żadne urządzenie"})()} – te urządzenia koordynator aktualizuje sam, od razu po wydaniu nowej wersji (także przy „zapytaj”). Ustawisz to przy każdym urządzeniu na liście.</div>
      <div style="flex:0 0 auto;display:flex;gap:6px"><button class="b2" onclick="setSilentAll(true)">Wszystkie</button><button class="b2" onclick="setSilentAll(false)">Żadne</button></div></div>
     <p class="small muted">Aplikacja uruchamia się po aktualizacji ponownie, a załadowany model i udostępniona pamięć (rpc-server) działają dalej. Wyjątek: przy wymianie całej aplikacji na Androidzie i w Windows modele wczytują się od nowa (system wymienia pliki programu).</p>`:""}</div>`);
}
// ---------- update progress: the whole queue, every device, steps ----------
const UPD_STEPS=["pobieranie","zadania","instalacja","ponowne uruchomienie"];
// updStage – step of one device: -2 waiting in the queue, 0..3 steps above, 4 done, -1 error
function updStage(id,run){
  const r=rep(id), x=r&&r.update||{};
  if((run.done||[]).includes(id)) return {i:4};
  if((run.failed||[]).includes(id)) return {i:-1,err:x.error||"brak odpowiedzi"};
  if(x.state==="error") return {i:-1,err:x.error||""};
  if(x.state==="downloading") return {i:0,p:x.progress||0};
  if(x.state==="draining") return {i:1};
  if(x.state==="installing") return {i:2};
  if(x.state==="confirm") return {i:2,wait:"⚠ czeka na potwierdzenie na urządzeniu"+(x.error?": "+x.error:"")};
  if(run.current===id) return (!r||!alive(id))?{i:3}:{i:0,p:0}; // after install the device restarts and is away for a moment
  if((run.queue||[]).includes(id)) return {i:-2};
  return null;
}
// updFrac – how far a device is (0..1) for the bars
function updFrac(st){ if(!st) return 0; if(st.i===4) return 1; if(st.i<0) return st.i===-1?1:0; return [0.05+0.45*(st.p||0),0.6,0.78,0.92][st.i]; }
function updStepsHTML(st){
  return `<div class="small muted" style="margin-top:2px">`+UPD_STEPS.map((t,k)=>{
    const mark=st.i===4||k<st.i?"✓":k===st.i?"●":"○", col=k===st.i?"var(--acc2)":st.i===4||k<st.i?"var(--ok)":"var(--muted)";
    return `<span style="color:${col}">${mark} ${t}${k===0&&st.i===0&&st.p?" "+Math.round(st.p*100)+"%":""}</span>`;
  }).join(" → ")+`</div>`;
}
function updProgressHTML(run,busy){
  const ids=[...new Set([...(run.done||[]),...(run.failed||[]),...(run.current?[run.current]:[]),...(run.queue||[]),...busy.map(n=>n.id)])];
  if(!ids.length) return "";
  const rows=ids.map(id=>({id,st:updStage(id,run)})).filter(x=>x.st);
  if(!rows.length) return "";
  let head="";
  if(run.active||(run.done||[]).length||(run.failed||[]).length){
    const total=ids.length, sum=rows.reduce((a,x)=>a+updFrac(x.st),0), done=(run.done||[]).length, fail=(run.failed||[]).length;
    const pct=Math.round(100*sum/Math.max(1,total));
    head=`<div style="margin:10px 0 6px"><div class="small"><b>Aktualizacja${run.tag?" do "+esc(run.tag):""}: ${done} z ${total} urządzeń</b>${fail?` · <span style="color:var(--err)">nieudane: ${fail}</span>`:""}${run.active&&run.current?` · teraz: ${esc(nodeName(run.current))}`:run.active?"":" · zakończona"}</div>
      <div class="bar" style="height:10px;margin-top:4px"><i style="width:${pct}%"></i></div><div class="small muted">${pct}% · urządzenia aktualizują się po kolei, koordynator na końcu</div></div>`;
  }
  return head+rows.map(({id,st})=>{
    const txt=st.i===-2?"czeka w kolejce":st.i===4?"✓ zaktualizowane":st.i===-1?`<span style="color:var(--err)">błąd: ${esc(st.err)}</span>`:st.wait?esc(st.wait):UPD_STEPS[st.i]+(st.i===0&&st.p?" "+Math.round(st.p*100)+"%":"…");
    const w=Math.round(updFrac(st)*100);
    return `<div style="margin:8px 0"><div class="small"><b>${esc(nodeName(id))}</b> – ${txt}</div>
      ${st.i>=0&&st.i<4?`<div class="bar"><i style="width:${w}%"></i></div>${updStepsHTML(st)}`:""}</div>`;
  }).join("");
}
// confirmation before installing: what, where and what happens to loaded models
function updConfirm(ids,doIt){
  const st=S.state.settings, u=S.state.update||{}, rel=st.updateChannel==="stable"?u.stable:u.beta;
  const names=ids.map(nodeName).map(esc).join(", ");
  modal(`<h3>Zainstalować aktualizację${rel?" "+esc(rel.tag):""}?</h3>
   <p class="small">Urządzenia: <b>${names}</b>${ids.length>1?" – po kolei, koordynator na końcu; rój cały czas działa":""}.</p>
   <ul class="small" style="padding-left:18px">
    <li>${st.updateRestart==="now"?"Instalacja od razu – bieżące zadania przejmą inne urządzenia.":`Każde urządzenie najpierw dokończy bieżące zadania (najwyżej ${st.updateDrainMin||15} min) i nie weźmie nowych.`}</li>
    <li>Załadowane modele: ${st.updateModels==="reload"?"zostaną wczytane od nowa":"działają dalej – aplikacja uruchamia się ponownie bez ich przerywania"} (na Androidzie i w Windows przy wymianie aplikacji – od nowa).</li>
    ${(()=>{ const ask=ids.filter(id=>{ const r=rep(id), c=r&&r.update&&r.update.silent; return c&&c!=="silent"; }); return ask.length?`<li>Potwierdzenie na urządzeniu będzie potrzebne na: ${ask.map(nodeName).map(esc).join(", ")} (${ask.map(id=>esc((SILENT_CAPS[rep(id).update.silent]||[,""])[1])).join("; ")}).</li>`:"<li>Wszystkie wybrane urządzenia zainstalują aktualizację bez pytania.</li>"; })()}</ul>
   ${rel?`<p class="small"><a target="_blank" rel="noopener" style="color:var(--acc2)" href="https://github.com/Kurzoczek/I-AM-THE-SWARM/releases/tag/${esc(rel.tag)}">Co nowego w ${esc(rel.tag)} ↗</a> · zmienisz to w Urządzenia → Aktualizacje</p>`:""}
   <div class="row" style="margin-top:10px"><button class="b" id="ucGo">⬆ Zainstaluj</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  $("#ucGo").onclick=()=>{ closeModal(); doIt(); };
}
async function updAct(action,node){
  if(action==="all"||action==="node"){
    const ids=action==="node"?[node]:nodes().filter(n=>{ const r=rep(n.id); return r&&alive(n.id)&&r.update&&r.update.available; }).map(n=>n.id);
    return updConfirm(ids,()=>updActRun(action,node));
  }
  return updActRun(action,node);
}
async function updActRun(action,node){ try{ await api("/api/updates",{json:{action,node}}); toast({check:"Sprawdzono",all:"Aktualizacja ruszyła – po kolei",node:"Aktualizacja urządzenia ruszyła",stop:"Kolejka przerwana"}[action]); refresh(); }catch(e){ toast(e.message); } }
async function updSet(){ if(await saveSettings(st=>{ st.updateChannel=$("#u_ch").value; st.updateAuto=$("#u_auto").value; st.updateRestart=$("#u_rs").value; st.updateDrainMin=Math.max(1,+$("#u_dm").value||15); st.updateModels=$("#u_mod").value; })) toast("Zapisano"); }
function verOf(r){ if(!r) return "—"; const u=r.update||{}; return esc(r.appVersion+(u.build?" ("+u.build+")":""))+(u.available?` <span class="badge warn" title="dostępna ${esc(u.available)}">⬆ ${esc(u.available)}</span>`:""); }
// „aktualizuj bez pytania” – przełącznik (admin) i czy system urządzenia rzeczywiście nie zapyta
const SILENT_CAPS={silent:["✓","system nie pyta"],once:["①","pierwszą aktualizację trzeba raz potwierdzić na urządzeniu – potem bez pytania"],permission:["⚠","Android: brak zgody „Instalowanie nieznanych aplikacji” – telefon pokaże jednorazową prośbę"],ask:["⚠","ten system zawsze pyta (Android starszy niż 12)"]};
function silentHTML(n,r){
  const on=!!((S.state.settings.updateSilent||{})[n.id]);
  const cap=r&&r.update&&r.update.silent, c=SILENT_CAPS[cap];
  const box=can("admin")?`<label class="check" style="margin:4px 0 0;font-size:.95em" title="Koordynator instaluje nowe wersje na tym urządzeniu sam, bez pytania użytkownika urządzenia"><input type="checkbox" ${on?"checked":""} onchange="setSilent('${n.id}',this.checked)"> bez pytania</label>`:(on?`<div class="small">🔓 bez pytania</div>`:"");
  return box+(on&&c?`<div class="small ${cap==="silent"?"muted":""}" title="${esc(c[1])}">${c[0]} ${esc(c[1])}</div>`:"");
}
async function setSilent(id,on){
  if(on&&!confirm(`Aktualizacje bez pytania dla „${nodeName(id)}”: koordynator (i każdy administrator roju) będzie instalował nowe wersje aplikacji na tym urządzeniu bez zgody jego użytkownika. Włączyć?`)){ updDevList(); return; }
  if(await saveSettings(st=>{ st.updateSilent=Object.assign({},st.updateSilent||{}); if(on) st.updateSilent[id]=true; else delete st.updateSilent[id]; })) toast(on?"Włączono – urządzenie zaktualizuje się samo":"Wyłączono");
}
async function setSilentAll(on){
  if(on&&!confirm("Aktualizacje bez pytania dla WSZYSTKICH urządzeń roju – koordynator będzie sam instalował nowe wersje bez zgody użytkowników urządzeń. Włączyć?")) return;
  if(await saveSettings(st=>{ st.updateSilent={}; if(on) for(const n of nodes()) st.updateSilent[n.id]=true; })) toast(on?"Włączono dla wszystkich":"Wyłączono dla wszystkich");
}
let devRequest=0;
function closeDevice(){
  DEV_OPEN=null; devRequest++;
  document.querySelectorAll("#branch-urzadzenia [data-dev]").forEach(b=>b.classList.remove("selected"));
  const box=$("#devEdit"); if(box)box.replaceChildren();
  updDevList();
}
function canForget(id){return can("operator")&&id!==S.self&&id!==S.info.leaderId;}
async function forgetDevice(id){
  if(!canForget(id))return;
  const auto=S.state.settings.compute?.mode==="manual"&&S.state.settings.compute.percent?.[id]>0;
  if(!await confirmRemoval(nodeName(id),t("Usunąć wpis? Pliki pozostaną na urządzeniu. Po ponownym połączeniu wpis może wrócić.")+(auto?"\n"+t("Podział obliczeń wróci do trybu automatycznego."):""),t("Usuń wpis")))return;
  try{
    await api("/api/nodes/"+encodeURIComponent(id),{method:"DELETE"});
    if(DEV_OPEN===id)closeDevice();
    await refresh();
  }catch(e){toast(e.message);}
}
function updDevList(){
  const box=$("#devList"); if(!box) return;
  const selected=$("#devCPU");
  if(selected&&DEV_OPEN&&selected.dataset.id===DEV_OPEN)selected.textContent=deviceCPU(DEV_OPEN);
  if(DEV_OPEN&&!S.state.nodes[DEV_OPEN]){closeDevice();return;}
  box.onclick=e=>{
    const row=e.target.closest("tr[data-row]"); if(!row||!can("operator"))return;
    const id=row.dataset.row,btn=e.target.closest("button,a,input,label,select");
    if(!btn||btn.dataset.action==="open")editDevice(id);
    else if(btn.dataset.action==="forget")forgetDevice(id);
    else if(btn.dataset.action==="logs")showDevLog(id);
  };
  setHTML(box, `<div class="card"><h3>📋 Lista urządzeń</h3><div style="overflow:auto"><table><tr><th>Urządzenie</th><th>Rola</th><th>Stan</th><th>CPU</th><th>Zasoby dla klastra</th><th>Test</th><th>Wersja</th><th></th></tr>${nodes().map(n=>{const r=rep(n.id);
   return `<tr data-row="${esc(n.id)}" aria-selected="${DEV_OPEN===n.id}"><td><b>${esc(n.name)}</b><div class="small muted">${platIcon(n.platform)} · ${esc(n.http)}</div></td>
    <td>${n.id===S.info.leaderId?"👑 koordynator":(S.state.voters||[]).includes(n.id)?"rada":"agent"}</td>
    <td>${alive(n.id)?(r.accepting?"dostępne":"pauza: "+esc(r.reason)):"rozłączone"}</td>
    <td class="small" data-cpu>${esc(deviceCPU(n.id))}</td>
    <td class="small">${r?`${fmtB(r.ramBudget)} RAM · ${r.threads} wątków · ${r.slots} zad. naraz · tryb ${({auto:"auto",manual:"ręczny",force:"⚠ wymuś"})[r.limits?.mode]||"auto"}`:"—"}</td>
    <td class="small">${r&&r.bench?`${r.bench.gflops.toFixed(1)} GFLOPS · ${r.bench.memGBs.toFixed(1)} GB/s`:"—"}</td>
    <td class="small">${verOf(r)}${r&&r.update&&r.update.available&&alive(n.id)&&can("operator")?` <button class="b2" style="padding:2px 8px" onclick="updAct('node','${n.id}')">Aktualizuj</button>`:""}${silentHTML(n,r)}</td>
    <td style="white-space:nowrap">${can("operator")?`<button class="b2" data-action="open">Zarządzaj</button> ${alive(n.id)?'<button class="b2" data-action="logs">Dziennik</button>':canForget(n.id)?'<button class="b2 danger" data-action="forget">Usuń wpis</button>':""}`:""}${!alive(n.id)&&n.mac&&can("operator")?` <button class="b2" onclick="nodeAct('${n.id}','wol')" title="Wake-on-LAN">⏻ Obudź</button>`:""}</td></tr>`}).join("")}</table></div></div>`);
}
async function manage(id,action){
  const msg={restart:"Uruchomić ponownie aplikację na tym urządzeniu? Załadowany model działa dalej; zadanie liczone właśnie na tym urządzeniu zostanie dokończone przez rój.",quit:"Zamknąć aplikację na tym urządzeniu? Nie uruchomi się sama, dopóki ktoś jej nie włączy (albo urządzenie nie połączy się ponownie z Wi‑Fi, jeśli tak ustawiono)."}[action];
  if(msg && !confirm(msg)) return;
  try{ await api(`/api/node/${id}/local/manage`,{json:{action}}); toast({restart:"Uruchamianie ponowne…",quit:"Zamykanie aplikacji…",pause:"Praca wstrzymana",resume:"Praca wznowiona"}[action]); setTimeout(()=>{ if(DEV_OPEN===id && action!=="quit") editDevice(id); },1500); }catch(e){ toast(e.message); }
}
function leaveDialog(id){
  id=id||S.self; const me=id===S.self;
  modal(`<h3>Odłączyć ${me?"to urządzenie":"„"+esc(nodeName(id))+"”"} od roju?</h3>
   <p class="small">Urządzenie przestanie należeć do roju „${esc(S.state.settings.clusterName||"")}”. ${id===S.info.leaderId?"Jest koordynatorem – najpierw przekaże tę rolę innemu urządzeniu. ":""}Modele i pliki na nim zostają.</p>
   <p><b>Co potem?</b></p>
   <div style="display:flex;flex-direction:column;gap:8px">
    <button class="b2" style="text-align:left" onclick="leaveGo('${id}','continue')">▶ <b>Działaj dalej</b> – jako osobny, nowy rój (tylko to urządzenie)</button>
    <button class="b2" style="text-align:left" onclick="leaveGo('${id}','quit')">⏹ <b>Zakończ działanie</b> – zamknij aplikację; przy następnym uruchomieniu pojawi się kreator</button>
    <button class="b2" onclick="closeModal()">Anuluj</button></div>`);
}
async function leaveGo(id,then){
  const path = id===S.self ? "/api/local/leave" : `/api/node/${id}/local/leave`;
  try{ await api(path,{json:{then}}); closeModal();
    if(id===S.self){ $("#main").innerHTML=`<div class="card" style="max-width:560px;margin:40px auto"><h3>${then==="continue"?"Odłączono – uruchamiam jako osobny rój…":"Odłączono od roju. Aplikacja się zamyka."}</h3><p class="muted small">${then==="continue"?"Panel odświeży się za chwilę.":"Możesz zamknąć to okno."}</p></div>`; if(then==="continue") setTimeout(()=>location.reload(),6000); }
    else { toast("Urządzenie odłączone"); refresh(); }
  }catch(e){ toast(e.message); }
}
// działania zlecone z menu aplikacji (Android / zasobnik Windows / skrót Linux): #update=self, #update=all, #leave
async function hashAction(){
  const h=location.hash.slice(1).split("&")[0]; if(!h||!S) return;
  if(!["update=self","update=all","leave"].includes(h)) return;
  history.replaceState(null,"",location.pathname);
  if(h==="leave"){ leaveDialog(S.self); return; }
  goTab("urzadzenia");
  try{
    await api("/api/updates",{json:{action:"check"}}); await refresh();
    if(h==="update=self"){ const r=rep(S.self); if(!(r&&r.update&&r.update.available)){ toast("To urządzenie ma najnowszą wersję"); return; }
      updConfirm([S.self],async()=>{ try{ await api("/api/local/update",{json:{action:"install"}}); toast("Aktualizacja tego urządzenia ruszyła"); }catch(e){ toast(e.message); } }); }
    else { await updAct("all"); }
  }catch(e){ toast(e.message); }
}
window.addEventListener("hashchange",()=>hashAction());
async function nodeAct(id,action){
  try{ await api("/api/nodes/"+id,{json:{action}}); toast({lead:"Przekazano rolę koordynatora",wol:"Wysłano sygnał wybudzenia"}[action]); refresh(); }catch(e){ toast(e.message); }
}
// Device log: app (dated file with rotation), model engine, rpc-server.
const DLOG={};
let logRequest=0;
// Use an authenticated request, not a credential in the download URL.
// A bounded stream avoids unbounded memory use on phones.
async function downloadDeviceLog(id,source,button){
  if(button.disabled)return;
  button.disabled=true;
  const controller=new AbortController(),limit=32*1024*1024;
  let reader=null;
  try{
    const headers=KEY?{Authorization:"Bearer "+KEY}:{};
    const url=`/api/node/${encodeURIComponent(id)}/local/logs?source=${encodeURIComponent(source)}&download=1`;
    const response=await fetch(url,{headers,signal:controller.signal,credentials:"same-origin",redirect:"error",cache:"no-store"});
    if(!response.ok)throw Error("HTTP "+response.status);
    if(Number(response.headers.get("content-length"))>limit)throw Error("Dziennik przekracza limit 32 MiB. Otwórz pełny plik na urządzeniu.");
    if(!response.body)throw Error("Brak strumienia dziennika");
    reader=response.body.getReader();
    const chunks=[];let total=0;
    for(;;){
      const {done,value}=await reader.read();if(done)break;
      total+=value.byteLength;
      if(total>limit)throw Error("Dziennik przekracza limit 32 MiB. Otwórz pełny plik na urządzeniu.");
      chunks.push(value);
    }
    const objectURL=URL.createObjectURL(new Blob(chunks,{type:"text/plain;charset=utf-8"}));
    const link=document.createElement("a");
    link.href=objectURL;link.download="swarm-"+String(source).replace(/[^a-z0-9_-]/gi,"_")+".log";
    try{document.body.append(link);link.click();}finally{link.remove();setTimeout(()=>URL.revokeObjectURL(objectURL),30000);}
  }catch(e){controller.abort();toast(e.message);}
  finally{if(reader)reader.releaseLock();button.disabled=false;}
}
async function showDevLog(id,keep){
  const st=DLOG[id]||(DLOG[id]={source:"app",lines:500,q:""});
  const req=++logRequest;
  let d;
  try{ d=await api(`/api/node/${id}/local/logs?source=${encodeURIComponent(st.source)}&lines=${st.lines}&q=${encodeURIComponent(st.q)}`); }
  catch(e){ // starsza wersja na urządzeniu – dziennik z pamięci
    try{ const m=await api(`/api/node/${id}/local/manage?lines=400`); d={sources:[],lines:m.log,version:m.version,platform:m.platform,started:m.started,old:true}; }
    catch(e2){ toast(e2.message); return; }
  }
  if(req!==logRequest)return;
  if(d.source)st.source=d.source;
  const lines=d.lines||[];
  const color=l=>/błąd|error|nie udało|nie można|nieoczekiwanie|panic|fatal|abort|⚠/i.test(l)?"color:var(--err)":/ostrzeż|warn|zatrzyman|przerwan/i.test(l)?"color:var(--warn)":"";
  const body=lines.length?lines.map(l=>`<div style="${color(l)}">${esc(l)}</div>`).join(""):`<div class="muted">${st.q?"Nic nie pasuje do szukanego tekstu.":"Dziennik jest pusty."}</div>`;
  const html=`<h3>📜 Dziennik: ${esc(nodeName(id))}</h3>
   <p class="small muted">Wersja ${esc(d.version||"")} · ${platIcon(d.platform)} · działa od ${fmtT(d.started)}${d.dir?` · pliki: <code>${esc(d.dir)}</code>`:""}${d.old?" · starsza wersja aplikacji – tylko ostatnie wiersze z pamięci":""}</p>
   ${d.sources&&d.sources.length?`<div class="row" style="align-items:flex-end">
     <div style="flex:2"><label>Dziennik</label><select id="dl_src">${d.sources.map(x=>`<option value="${esc(x.id)}" ${x.id===st.source?"selected":""}>${esc(x.title)} · ${fmtB(x.size)}</option>`).join("")}</select></div>
     <div style="flex:2"><label>Szukaj</label><input id="dl_q" value="${esc(st.q)}" placeholder="np. błąd, model, aktualizacja"></div>
     <div style="flex:1"><label>Wierszy</label><select id="dl_n">${[200,500,2000,10000].map(n=>`<option ${n===st.lines?"selected":""}>${n}</option>`).join("")}</select></div>
   </div>`:""}
   ${d.writeError?`<p role="alert" style="color:var(--err)">Błąd zapisu dziennika · ${esc(d.writeError)}</p>`:""}
   <pre id="dl_pre" style="max-height:58vh;overflow:auto;font-size:12px;white-space:pre-wrap">${body}</pre>
   <div class="row" style="margin-top:8px">
     ${!d.old?'<button class="b2" id="dlCreate">Utwórz wpis diagnostyczny</button>':""}
     ${d.sources&&d.sources.length?`<button class="b2" onclick="showDevLog('${id}',true)">↻ Odśwież</button>
     <button class="b2" id="dlDownload">⬇ Pobierz cały dziennik</button>`:""}
     <button class="b2" onclick="closeModal()">Zamknij</button></div>`;
  modal(html);
  cancelModalWork=()=>{logRequest++;};
  const activeLog=logRequest;
  const download=$("#dlDownload");if(download)download.onclick=()=>downloadDeviceLog(id,st.source,download);
  if($("#dlCreate"))$("#dlCreate").onclick=async()=>{
    try{
      const data=await api(`/api/node/${id}/local/logs`,{json:{action:"checkpoint"}});
      if(activeLog!==logRequest)return;
      st.source=data.writeError?"memory":"app";st.q="";
      await showDevLog(id,true);
    }catch(e){toast(e.message);}
  };
  const pre=$("#dl_pre"); if(pre) pre.scrollTop=pre.scrollHeight;
  if($("#dl_src")){
    $("#dl_src").onchange=()=>{ st.source=$("#dl_src").value; showDevLog(id,true); };
    $("#dl_n").onchange=()=>{ st.lines=+$("#dl_n").value; showDevLog(id,true); };
    let t=0; $("#dl_q").oninput=()=>{ clearTimeout(t); t=setTimeout(()=>{ if(activeLog!==logRequest||!$("#dl_q"))return; st.q=$("#dl_q").value; showDevLog(id,true).then(()=>{ const q=$("#dl_q"); if(q){ q.focus(); q.setSelectionRange(q.value.length,q.value.length); } }); },400); };
  }
}
function accountCard(){
  const sess=KEY&&KEY.startsWith("sess-");
  return `<div class="card"><h3>Moje konto</h3><p>👤 <b>${esc(S.me.name)}</b> · ${ROLE_PL[S.me.role]||""}</p>
   ${sess?`<label>Obecne hasło</label><input id="pw_old" type="password"><label>Nowe hasło (min. 8 znaków)</label><input id="pw_new" type="password">
   <div style="margin-top:8px;display:flex;gap:8px"><button class="b" onclick="changePass()">Zmień hasło</button><button class="b2" onclick="logout()">Wyloguj</button></div>`
   :`<p class="muted small">Zalogowano ${S.me.name==="to urządzenie"?"lokalnie na tym urządzeniu":"kluczem roju"}. Załóż konto, żeby logować się hasłem z innych urządzeń.</p>`}</div>`;
}
async function changePass(){ try{ await api("/api/password",{json:{old:$("#pw_old").value,new:$("#pw_new").value}}); toast("Hasło zmienione – inne sesje wylogowane"); $("#pw_old").value=$("#pw_new").value=""; }catch(e){ toast(e.message); } }
function usersCard(){
  const us=Object.values(S.state.users||{}).sort((a,b)=>a.name.localeCompare(b.name));
  return `<div class="card"><h3>Konta użytkowników</h3>
   ${us.length?"":`<div class="banner warn"><div class="dot"></div><div class="small">Nie ma jeszcze kont. Załóż konto administratora – potem z innych urządzeń loguje się nazwą i hasłem.</div></div>`}
   ${us.map(u=>`<div class="ev" style="display:block"><div style="display:flex;gap:8px;align-items:center"><div style="flex:1"><b>${esc(u.name)}</b>${u.disabled?' <span class="badge err">zablokowane</span>':""}<div class="small muted">ostatnio: ${u.lastLogin&&!u.lastLogin.startsWith("0001")?fmtT(u.lastLogin):"—"}</div></div>
    <select onchange="userUpd('${esc(u.name)}',{role:this.value})" style="width:auto">${Object.keys(ROLE_PL).map(r=>`<option value="${r}" ${u.role===r?"selected":""}>${ROLE_PL[r]}</option>`).join("")}</select></div>
    <div style="display:flex;flex-wrap:wrap;gap:6px;margin-top:6px"><button class="b2" onclick="userPass('${esc(u.name)}')">Nowe hasło</button> <button class="b2" onclick="userUpd('${esc(u.name)}',{disabled:${!u.disabled}})">${u.disabled?"Odblokuj":"Zablokuj"}</button> <button class="b2" onclick="userUpd('${esc(u.name)}',{logout:true})">Wyloguj wszędzie</button> <button class="b2" onclick="userDel('${esc(u.name)}')">Usuń</button></div></div>`).join("")}
   <h3 style="margin-top:14px">Nowe konto</h3>
   <div class="row"><div><label>Nazwa</label><input id="nu_name"></div><div><label>Hasło (min. 8 znaków)</label><input id="nu_pass" type="password"></div>
   <div><label>Rola</label><select id="nu_role">${Object.keys(ROLE_PL).map(r=>`<option value="${r}" ${r===(us.length?"user":"admin")?"selected":""}>${ROLE_PL[r]}</option>`).join("")}</select></div></div>
   <div style="margin-top:8px"><button class="b" onclick="userAdd()">Utwórz konto</button></div>
   <p class="muted small">Podgląd – tylko ogląda. Użytkownik – czat, zadania, pliki. Operator – też zarządza urządzeniami, usługami i dołączaniem. Administrator – wszystko, także konta, klucze API i ustawienia roju.</p></div>`;
}
async function userAdd(){ try{ await api("/api/users",{json:{name:$("#nu_name").value,password:$("#nu_pass").value,role:$("#nu_role").value}}); toast("Utworzono konto"); refresh().then(vUstawienia); }catch(e){ toast(e.message); } }
async function userUpd(n,ch){ try{ await api("/api/users/"+encodeURIComponent(n),{method:"PUT",json:ch}); toast("Zapisano"); refresh().then(vUstawienia); }catch(e){ toast(e.message); } }
async function userPass(n){ const p=prompt("Nowe hasło dla „"+n+"” (min. 8 znaków):"); if(p) userUpd(n,{password:p}); }
async function userDel(n){ if(confirm("Usunąć konto „"+n+"”?")) try{ await api("/api/users/"+encodeURIComponent(n),{method:"DELETE"}); toast("Usunięto"); refresh().then(vUstawienia); }catch(e){ toast(e.message); } }
let securityBase;
function securityCard(st){securityBase=st;
  const https=`https://${location.hostname}:${HELLO.tlsPort}/`;
  return `<div class="card"><h3>Bezpieczeństwo</h3>
   <label class="check"><input type="checkbox" id="sec_tls" ${st.transport!=="plain"?"checked":""}> Szyfruj komunikację między urządzeniami (TLS z certyfikatami roju)</label>
   <label class="check"><input type="checkbox" id="sec_rpc" ${st.transportRpc!=="plain"?"checked":""}> Szyfruj też dzielenie modelu między urządzenia (llama.cpp RPC – kilka % wolniej)</label>
   <label class="check"><input type="checkbox" id="sec_local" ${st.localAccess!=="login"?"checked":""}> Panel na samym urządzeniu (aplikacja, 127.0.0.1) bez logowania</label>
   <div style="margin-top:8px"><button class="b" onclick="saveSecurity()">Zapisz</button></div>
   <p class="small" style="margin-top:12px">Panel przez HTTPS: <a href="${https}">${esc(https)}</a><br>
   Żeby przeglądarka nie ostrzegała, zainstaluj <a href="/api/ca.crt" download>certyfikat roju</a> jako zaufany urząd certyfikacji (tylko na swoich urządzeniach).</p>
   <p class="muted small">Szyfrowanie wymaga wersji 0.5.0 lub nowszej na wszystkich urządzeniach – starsze nie połączą się z rojem, dopóki nie zostaną zaktualizowane.</p></div>`;
}
async function saveSecurity(){ if(await saveSettings(st=>{ st.transport=$("#sec_tls").checked?"tls":"plain"; st.transportRpc=$("#sec_rpc").checked?"tls":"plain"; st.localAccess=$("#sec_local").checked?"":"login"; },securityBase)){securityBase=S.state.settings;toast("Zapisano");} }
// pliki aplikacji dla każdego systemu i architektury (nazwy jak w wydaniach na GitHubie)
const DL_TARGETS=[
  ["android-arm64","📱 Android – telefon/tablet (większość, 64-bit)",n=>n==="IamTheSwarm-android-arm64.apk"],
  ["android-armv7","📱 Android – starszy telefon 32-bit",n=>n==="IamTheSwarm-android-armv7.apk"],
  ["android-x86_64","📱 Android – Chromebook / emulator (x86_64)",n=>n==="IamTheSwarm-android-x86_64.apk"],
  ["android-universal","📱 Android – nie wiem (uniwersalny, większy)",n=>n==="IamTheSwarm-android-universal.apk"],
  ["windows-x64","🖥️ Windows 10/11 – zwykły komputer (x64)",n=>n==="IamTheSwarm-windows-x64-setup.exe"],
  ["windows-arm64","🖥️ Windows 11 na ARM (Snapdragon)",n=>n==="IamTheSwarm-windows-arm64-setup.exe"],
  ["windows-x86","🖥️ Windows 32-bit",n=>n==="IamTheSwarm-windows-x86-setup.exe"],
  ["deb-amd64","🐧 Debian/Ubuntu/Mint – PC (amd64)",n=>/^iamtheswarm_.*_amd64\.deb$/.test(n)],
  ["deb-arm64","🐧 Debian/Ubuntu/Raspberry Pi OS 64-bit (arm64)",n=>/^iamtheswarm_.*_arm64\.deb$/.test(n)],
  ["deb-armhf","🐧 Raspberry Pi OS 32-bit (armhf)",n=>/^iamtheswarm_.*_armhf\.deb$/.test(n)],
  ["deb-i386","🐧 Debian/Ubuntu 32-bit (i386)",n=>/^iamtheswarm_.*_i386\.deb$/.test(n)],
  ["deb-riscv64","🐧 Debian/Ubuntu RISC-V (riscv64)",n=>/^iamtheswarm_.*_riscv64\.deb$/.test(n)],
  ["rpm-x86_64","🐧 Fedora/openSUSE – PC (x86_64)",n=>/^iamtheswarm-.*\.x86_64\.rpm$/.test(n)],
  ["rpm-aarch64","🐧 Fedora/openSUSE – ARM (aarch64)",n=>/^iamtheswarm-.*\.aarch64\.rpm$/.test(n)],
  ["tgz-amd64","🐧 Inny Linux (Arch, Alpine…) – x64",n=>n==="IamTheSwarm-linux-amd64.tar.gz"],
  ["tgz-arm64","🐧 Inny Linux – ARM 64-bit",n=>n==="IamTheSwarm-linux-arm64.tar.gz"],
  ["mac-arm64","🍎 macOS – Apple Silicon (M1–M4)",n=>n==="IamTheSwarm-macos-arm64.zip"],
  ["mac-x64","🍎 macOS – Intel",n=>n==="IamTheSwarm-macos-x64.zip"],
  ["freebsd-amd64","😈 FreeBSD – sam rdzeń (x64)",n=>n==="swarm-freebsd-amd64"],
];
const RELEASES_URL="https://github.com/Kurzoczek/I-AM-THE-SWARM/releases";
function dlAsset(target){
  const u=(S&&S.state.update)||{}, ch=(S&&S.state.settings.updateChannel)||"beta";
  const rel=(ch==="stable"?u.stable:u.beta)||u.beta||u.stable; const t=DL_TARGETS.find(x=>x[0]===target);
  if(rel&&t){ const a=Object.values(rel.assets||{}).find(x=>t[2](x.name)); if(a) return {url:a.url,name:a.name,size:a.size,tag:rel.tag}; }
  return {url:RELEASES_URL+(rel?"/tag/"+rel.tag:""),name:"",tag:rel?rel.tag:""};
}
function drawDlQR(){
  const sel=$("#dlSys"); if(!sel) return; store.set("dlSys",sel.value);
  const a=dlAsset(sel.value);
  $("#dlQR").src="/api/qr.svg?text="+encodeURIComponent(a.url)+"&key="+encodeURIComponent(KEY);
  $("#dlInfo").innerHTML=a.name?`<a href="${esc(a.url)}" style="color:var(--acc2)">${esc(a.name)}</a> · ${fmtB(a.size||0)} · ${esc(a.tag)}`:`Brak tego pliku w wydaniu${a.tag?" "+esc(a.tag):""} – kod prowadzi do <a href="${esc(a.url)}" style="color:var(--acc2)">strony wydań</a>`;
}
async function addDevice(){
  let ji; try{ ji=await api("/api/join-info"); }catch(e){ toast(e.message); return; }
  const def=store.get("dlSys","android-arm64");
  modal(`<h3>Dodaj urządzenie do roju</h3>
  <div class="row" style="align-items:flex-start;flex-wrap:wrap;gap:14px">
   <div style="flex:0 0 auto;text-align:center"><div class="small" style="margin-bottom:4px"><b>1. Pobierz aplikację</b></div>
    <img id="dlQR" alt="Kod QR pobrania aplikacji" style="width:200px;height:200px;border-radius:10px;background:#fff;padding:6px">
    <select id="dlSys" style="display:block;margin:6px auto 0;max-width:260px" onchange="drawDlQR()">${DL_TARGETS.map(t=>`<option value="${t[0]}" ${t[0]===def?"selected":""}>${esc(t[1])}</option>`).join("")}</select>
    <div id="dlInfo" class="small muted" style="max-width:260px;margin-top:4px"></div></div>
   <div style="flex:0 0 auto;text-align:center"><div class="small" style="margin-bottom:4px"><b>2. Dołącz do roju</b></div>
    <img src="/api/join-qr.svg?key=${encodeURIComponent(KEY)}&t=${Date.now()}" alt="Kod QR roju" style="width:200px;height:200px;border-radius:10px;background:#fff;padding:6px"><div class="small muted">kod QR roju „${esc(ji.clusterName)}”</div></div>
   <div style="flex:1;min-width:220px"><ol class="small" style="padding-left:18px;margin-top:0">
    <li>Wybierz system nowego urządzenia i zeskanuj <b>pierwszy kod</b> jego aparatem (albo otwórz link na tym urządzeniu) – pobierze się właściwa aplikacja.</li>
    <li>Zainstaluj i uruchom aplikację (instrukcje: <a href="#" onclick="closeModal();goHelp('start');return false">Pomoc → Pierwsze kroki</a>).</li>
    <li><b>Telefon:</b> w kreatorze naciśnij „Skanuj kod QR” i zeskanuj <b>drugi kod</b> – albo zeskanuj go zwykłym aparatem.</li>
    <li><b>Komputer:</b> w kreatorze wklej kod dołączenia (poniżej) albo kliknij go jako link.</li>
    <li>Rolę (koordynator czy element) aplikacja wybierze sama.</li></ol></div></div>
  <label>Kod dołączenia</label><pre id="jk" style="max-height:90px">${esc(ji.code)}</pre>
  <div class="row"><button class="b2" onclick="navigator.clipboard&&navigator.clipboard.writeText($('#jk').textContent).then(()=>toast('Skopiowano kod'))">Kopiuj kod</button><button class="b2" onclick="closeModal()">Zamknij</button></div>
  <p class="muted small">Drugi kod zawiera klucz roju – kto go ma, może dołączyć urządzenie i sterować rojem. Nie pokazuj go poza domem. Pierwszy kod to tylko adres pliku na GitHubie.</p>`);
  drawDlQR();
}
const PURPOSE_PL={image:"🖼 obrazy",video:"🎬 wideo",music:"🎵 muzyka",speech:"🗣 mowa",transcription:"📝 transkrypcja",other:"🔧 inne"};
const TOOL_PRESETS = {
  "Obrazy (stable-diffusion.cpp)": {name:"obrazy",title:"Obrazy (stable-diffusion.cpp)",purpose:"image",needs:"sd",command:"sd-cli",
    note:"Tworzy obraz z opisu; gdy dołączysz obraz (np. w czacie w trybie 🖼 Obraz), przerabia go według opisu (img2img). Model: plik .gguf lub .safetensors Stable Diffusion / SDXL z zakładki Modele.",
    args:["-m","{model}","-p","{prompt}","[-n {negative}]","-W","{width}","-H","{height}","--steps","{steps}","--cfg-scale","{cfg}","-s","{seed}","-t","{threads}","[-i {image} --strength {strength}]","-o","{out}/obraz.png"],
    workDir:"",outputGlob:"*.png",params:[{name:"prompt",label:"Opis obrazu (najlepiej po angielsku)",type:"textarea",default:""},{name:"negative",label:"Czego unikać (opcjonalnie)",type:"textarea",default:""},{name:"model",label:"Model",type:"model",default:""},{name:"image",label:"Obraz do przeróbki (opcjonalnie)",type:"file",default:""},{name:"strength",label:"Siła przeróbki 0–1 (im więcej, tym mniej z oryginału)",type:"number",default:"0.6"},{name:"width",label:"Szerokość",type:"select",default:"512",options:"512|640|768|1024"},{name:"height",label:"Wysokość",type:"select",default:"512",options:"512|640|768|1024"},{name:"steps",label:"Kroki (więcej = dokładniej, wolniej)",type:"number",default:"20"},{name:"cfg",label:"Trzymanie się opisu (CFG)",type:"number",default:"7"},{name:"seed",label:"Ziarno (-1 = losowe)",type:"number",default:"-1"}],minRamMb:2500,timeoutMin:90},
  "Transkrypcja (whisper.cpp)": {name:"whisper",title:"Transkrypcja audio",purpose:"transcription",needs:"whisper",command:"whisper-cli",
    note:"Zamienia nagranie na tekst i napisy .srt. Model whisper pobierzesz w sekcji Programy (whisper.cpp → modele).",
    args:["-m","{model_path}","-f","{audio}","-t","{threads}","-l","{lang}","-otxt","-osrt","-of","{out}/transkrypcja"],workDir:"",outputGlob:"*.txt;*.srt",
    params:[{name:"audio",label:"Plik audio (wav, mp3, flac, ogg)",type:"file",default:""},{name:"model_path",label:"Plik modelu whisper",type:"text",default:"{models}/whisper/ggml-base.bin"},{name:"lang",label:"Język (pl, en, auto…)",type:"text",default:"pl"}],minRamMb:500,timeoutMin:120},
  "Czytanie tekstu (Piper)": {name:"piper",title:"Synteza mowy",purpose:"speech",needs:"piper",command:"piper",
    note:"Czyta tekst na głos i zapisuje plik .wav. Polski głos pobierzesz w sekcji Programy (Piper → głosy).",
    args:["--model","{voice_model}","--output_file","{out}/mowa.wav"],stdin:"{text}",workDir:"",outputGlob:"*.wav",
    params:[{name:"text",label:"Tekst do przeczytania",type:"textarea",default:""},{name:"voice_model",label:"Głos (.onnx)",type:"select",default:"{models}/piper/pl_PL-gosia-medium.onnx",options:"{models}/piper/pl_PL-gosia-medium.onnx|{models}/piper/pl_PL-darkman-medium.onnx"}],minRamMb:300,timeoutMin:20},
  "Konwersja audio/wideo (FFmpeg)": {name:"ffmpeg",title:"Konwersja audio/wideo",purpose:"other",needs:"ffmpeg",command:"ffmpeg",
    note:"Zamienia format pliku (np. wideo → mp3, wav → flac).",
    args:["-y","-i","{plik}","-threads","{threads}","{out}/wynik.{format}"],workDir:"",outputGlob:"wynik.*",
    params:[{name:"plik",label:"Plik wejściowy",type:"file",default:""},{name:"format",label:"Format wyjściowy",type:"select",default:"mp3",options:"mp3|flac|wav|ogg|m4a|mp4|webm|mkv"}],minRamMb:200,timeoutMin:120},
  "Muzyka (ACE-Step – skrypt Python)": {name:"ace-step",title:"ACE-Step – muzyka",purpose:"music",needs:"python",command:"python3",
    note:"Wymaga zainstalowanego ACE-Step i skryptu generującego (np. generate_small_ace_android.py) w folderze roboczym – zobacz Samouczki → Muzyka.",
    args:["generate_small_ace_android.py","--prompt","{prompt}","--lyrics","{lyrics}","--duration","{duration}","--output","{out}"],workDir:"",outputGlob:"*.wav;*.mp3;*.flac",
    params:[{name:"prompt",label:"Opis stylu / tagi",type:"textarea",default:""},{name:"lyrics",label:"Tekst piosenki",type:"textarea",default:"[instrumental]"},{name:"duration",label:"Długość (s)",type:"number",default:"60"}],minRamMb:3000,timeoutMin:240,resumable:true},
  "Wideo (własny skrypt)": {name:"wideo",title:"Wideo",purpose:"video",needs:"python",command:"python3",
    note:"Szablon dla własnego skryptu generującego film (np. Wan, LTX-Video w Pythonie). Skrypt dostaje opis i folder wyników {out}.",
    args:["generuj_wideo.py","--prompt","{prompt}","--seconds","{duration}","[--image {image}]","--out","{out}"],workDir:"",outputGlob:"*.mp4;*.webm",
    params:[{name:"prompt",label:"Opis filmu",type:"textarea",default:""},{name:"image",label:"Obraz startowy (opcjonalnie)",type:"file",default:""},{name:"duration",label:"Długość (s)",type:"number",default:"5"}],minRamMb:6000,timeoutMin:360},
  "Pusty szablon": {name:"moje-narzedzie",title:"Moje narzędzie",purpose:"other",command:"",note:"",args:[],workDir:"",outputGlob:"*",params:[{name:"prompt",label:"Opis",type:"textarea",default:""}],minRamMb:0,timeoutMin:60}
};

// ================= Narzędzia =================
let TOOLSETS={}; // id urządzenia → {tools,os,…} | {error}
async function loadToolsets(){
  const ns=nodes().filter(n=>alive(n.id));
  await Promise.all(ns.map(async n=>{ try{ TOOLSETS[n.id]=await api(`/api/node/${n.id}/local/toolset`); }catch(e){ TOOLSETS[n.id]={error:e.message,tools:[]}; } }));
}
function vNarzedzia(){
  const sel=store.get("toolNode",S.self);
  $("#main").innerHTML=bannerHTML()+`
  <div class="card"><div class="row"><h3 style="flex:3;margin:0">Narzędzia w roju</h3>
    <div style="flex:0 0 auto"><button class="b2" onclick="toolDialog(false)">▶ Uruchom narzędzie</button> <button class="b2" onclick="goHelp('narzedzia')">❓ Pomoc</button></div></div>
   <p class="muted small">Narzędzia to programy uruchamiane przez rój: obrazy, muzyka, wideo, mowa, transkrypcja, konwersje. Każde urządzenie ma własną listę – rój zleca zadanie temu, które ma narzędzie o potrzebnym przeznaczeniu i dość pamięci. Tryby czatu 🖼 Obraz, 🎬 Wideo i 🎵 Muzyka korzystają właśnie z nich.</p>
   <div style="overflow:auto"><table id="toolT"><tr><td class="muted">Wczytywanie narzędzi z urządzeń…</td></tr></table></div></div>
  <div class="grid" style="margin-top:14px;grid-template-columns:repeat(auto-fill,minmax(min(100%,360px),1fr))">
   <div class="card"><h3>Dodaj narzędzia</h3>
    <label>Urządzenie</label><select id="tnNode">${nodes().map(n=>`<option value="${n.id}" ${n.id===sel?"selected":""}>${esc(n.name)} – ${platIcon(n.platform)}</option>`).join("")}</select>
    <label>Szablon</label><select id="tnPre">${Object.keys(TOOL_PRESETS).map(k=>`<option>${esc(k)}</option>`).join("")}</select>
    <div id="tnNote" class="small muted" style="margin-top:6px"></div>
    <div class="row" style="margin-top:10px"><button class="b" id="tnAdd">+ Dodaj i dostosuj</button></div>
    <div class="row" style="margin-top:8px;flex-wrap:wrap"><button class="b2" id="tnJson">Wczytaj JSON z dysku</button>
    <button class="b2" id="tnZip">Wczytaj ZIP z dysku</button></div>
    <p class="muted small" id="tnLocal">Paczki ZIP wymagają lokalnego panelu administratora na wybranym urządzeniu.</p></div>
   <div class="card" id="progBox"><h3>Programy dla narzędzi i usług</h3><div class="muted small">Wczytywanie…</div></div>
  </div>`;
  const note=()=>{ const t=TOOL_PRESETS[$("#tnPre").value]; $("#tnNote").innerHTML=esc(t.note||"")+(t.needs?` <br>Potrzebny program: <b>${esc(instName(t.needs))}</b> – zainstalujesz go obok, w sekcji „Programy”.`:""); };
  $("#tnPre").onchange=note; note();
  const packageAccess=()=>{ const ok=toolLocal($("#tnNode").value); $("#tnZip").disabled=!ok; $("#tnLocal").hidden=ok; };
  packageAccess();
  $("#tnNode").onchange=e=>{ store.set("toolNode",e.target.value); drawPrograms(); packageAccess(); };
  $("#tnJson").onclick=()=>toolReadJSON($("#tnNode").value,null);
  $("#tnZip").onclick=()=>toolReadZIP($("#tnNode").value);
  $("#tnAdd").onclick=async()=>{ const nid=$("#tnNode").value; if(!TOOLSETS[nid]) await loadToolsets(); const t=JSON.parse(JSON.stringify(TOOL_PRESETS[$("#tnPre").value]));
    const ts=TOOLSETS[nid]||{}; if(ts.os==="windows"&&t.command==="python3") t.command="python";
    toolEditor(nid,null,t); };
  drawPrograms();
  loadToolsets().then(updToolsTable);
}
const INST_NAMES={llama:"llama.cpp",sd:"stable-diffusion.cpp",whisper:"whisper.cpp",piper:"Piper",ffmpeg:"FFmpeg",podman:"Podman",docker:"Docker",cloudflared:"cloudflared",python:"Python 3",git:"Git"};
const instName=id=>INST_NAMES[id]||id;
function updToolsTable(){
  const t=$("#toolT"); if(!t) return;
  const rows=[];
  for(const n of nodes()){ const ts=TOOLSETS[n.id]; if(!ts) continue;
    if(ts.error){ rows.push(`<tr><td colspan="5" class="small" style="color:var(--warn)">${esc(n.name)}: ${esc(ts.error)}</td></tr>`); continue; }
    ts.tools.forEach((x,i)=>rows.push(`<tr><td><b>${esc(x.title||x.name)}</b><div class="small muted">${esc(x.name)}${x.note?" · "+esc(x.note.slice(0,120)):""}</div></td>
     <td>${PURPOSE_PL[x.purpose]||esc(x.purpose||"—")}</td><td>${esc(n.name)}</td>
     <td class="small">${x.found?`<span style="color:var(--ok)">✓</span> <span class="muted">${esc(x.found)}</span>`:`<span style="color:var(--warn)">✗ nie znaleziono „${esc(x.command)}”</span>${x.needs?` – <a href="#" onclick="installProg('${n.id}','${esc(x.needs)}');return false">zainstaluj ${esc(instName(x.needs))}</a>`:""}`}</td>
     <td style="white-space:nowrap"><button class="b2" onclick="toolEditor('${n.id}',${i})">Edytuj</button><button class="b2" onclick="toolCopy('${n.id}',${i})">Kopiuj na…</button>${toolLocal(n.id)?`<button class="b2" onclick="toolExportZIP(${i})">Eksportuj ZIP</button>`:""}<button class="b2 danger" onclick="toolDel('${n.id}',${i})">✕</button></td></tr>`));
  }
  const off=nodes().filter(n=>!alive(n.id));
  t.innerHTML=`<tr><th>Narzędzie</th><th>Do czego</th><th>Urządzenie</th><th>Program</th><th></th></tr>`+(rows.join("")||`<tr><td colspan="5" class="muted">Żadne urządzenie nie ma jeszcze narzędzi – dodaj pierwsze z szablonu poniżej.</td></tr>`)+
    (off.length?`<tr><td colspan="5" class="small muted">Niedostępne teraz (ich narzędzia nie są widoczne): ${off.map(n=>esc(n.name)).join(", ")}</td></tr>`:"");
}
async function saveToolset(nid,tools){
  if(!isCoordinator())throw Error("Zmień ustawienia na urządzeniu koordynatora");
  const result=await api(`/api/node/${nid}/local/toolset`,{method:"PATCH",json:{version:TOOLSETS[nid]?.version,changes:{tools}}});
  if(!result.ok)throw Error("Nie potwierdzono zapisu");
  TOOLSETS[nid]=await api(`/api/node/${nid}/local/toolset`); updToolsTable();
}
async function toolDel(nid,i){
  const ts=TOOLSETS[nid]; const x=ts.tools[i]; if(!confirm(`Usunąć narzędzie „${x.title||x.name}” z urządzenia ${nodeName(nid)}?`)) return;
  try{ await saveToolset(nid,ts.tools.filter((_,k)=>k!==i).map(stripFound)); toast("Usunięto"); }catch(e){ toast(e.message); }
}
const stripFound=t=>{ const o={...t}; delete o.found; return o; };
function toolCopy(nid,i){
  const x=stripFound(TOOLSETS[nid].tools[i]);
  modal(`<h3>Kopiuj „${esc(x.title||x.name)}”</h3><p class="small muted">Definicja narzędzia trafi na wybrane urządzenia. Program (${esc(x.command)}) musi być tam zainstalowany – sprawdzisz to w tabeli.</p>
   ${nodes().filter(n=>n.id!==nid&&alive(n.id)).map(n=>`<label class="check"><input type="checkbox" class="tcN" value="${n.id}"> ${esc(n.name)} – ${platIcon(n.platform)}</label>`).join("")||'<div class="muted">Brak innych dostępnych urządzeń.</div>'}
   <div class="row" style="margin-top:10px"><button class="b" id="tcGo">Kopiuj</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  $("#tcGo").onclick=async()=>{ for(const c of document.querySelectorAll(".tcN:checked")){ const ts=TOOLSETS[c.value]; if(!ts||ts.error) continue;
      const list=ts.tools.map(stripFound).filter(t=>t.name!==x.name).concat([x]); try{ await saveToolset(c.value,list); }catch(e){ toast(nodeName(c.value)+": "+e.message); } }
    closeModal(); toast("Skopiowano"); };
}
// Portable tools. Full packages are deliberately limited to the local admin.
function toolLocal(nid){return nid===S.self && HELLO.local && can("admin");}
function toolPackage(json,file,headers={}){
  return api("/api/tool-package",{method:"POST",headers:{"X-Swarm-Package":"1",...(file?{"Content-Type":"application/zip"}:{}),...headers},json,body:file});
}
function toolFile(accept,read){
  const input=document.createElement("input");input.type="file";input.accept=accept;
  input.onchange=async()=>{const file=input.files[0];if(!file)return;
    try{await read(file);}catch(e){toast(e.message);}
  };
  input.click();
}
function toolJSON(text){
  const o=JSON.parse(text.replace(/^\uFEFF/,""));
  if(!o || typeof o.name!=="string" || typeof o.command!=="string" || !o.command.trim() ||
    !/^[\w.-]+$/.test(o.name) || (o.needs && (typeof o.needs!=="string"||!/^[\w.-]+$/.test(o.needs))) ||
    (o.args!=null&&(!Array.isArray(o.args)||o.args.some(x=>typeof x!=="string"))) ||
    (o.params!=null&&(!Array.isArray(o.params)||o.params.some(x=>!x||typeof x.name!=="string"))) ||
    ["timeoutMin","minRamMb"].some(k=>o[k]!=null&&!Number.isSafeInteger(o[k])) ||
    ["title","workDir","note","purpose","stdin","outputGlob"].some(k=>o[k]!=null&&typeof o[k]!=="string"))throw Error("Nieprawidłowa definicja narzędzia");
  return stripFound(o);
}
function toolReadJSON(nid,idx){
  toolFile(".json,application/json",async file=>{
    if(file.size>1048576)throw Error("JSON > 1 MiB");
    const o=toolJSON(await file.text());
    if(!TOOLSETS[nid])await loadToolsets();
    closeModal();toolEditor(nid,idx,o);
  });
}
function toolPreview(p){
  return `<p class="small">${p.files.length} · ${(p.size/1048576).toFixed(2)} MiB</p>
  <pre style="max-height:28vh;overflow:auto;white-space:pre-wrap;overflow-wrap:anywhere" dir="ltr">${esc(JSON.stringify(p.tool,null,2))}</pre>
  <details><summary>Pliki w paczce</summary><pre style="max-height:25vh;overflow:auto" dir="ltr">${esc(p.files.join("\n")||"—")}</pre></details>`;
}
function toolReadZIP(nid){
  if(!toolLocal(nid))return;
  toolFile(".zip,application/zip",async file=>{
    const p=await toolPackage(undefined,file);
    modal(`<h3>Importuj narzędzie</h3><b>${esc(file.name)} → ${esc(nodeName(nid))}</b>
      <p style="color:var(--warn)">Instaluj tylko z zaufanego źródła. Sprawdź polecenie i argumenty. Rój może uruchomić narzędzie po dodaniu.</p>
      ${toolPreview(p)}
      <label>Nazwa (bez spacji)</label><input id="tpName" value="${esc(p.tool.name)}">
      <p class="small muted" id="tpConflict"></p>
      <div class="row"><button class="b" id="tpInstall">Dodaj do narzędzi</button><button class="b2" id="tpCancel" onclick="closeModal()">Anuluj</button></div>`);
    cancelModalWork=()=>{toolPackage({action:"cancel",upload:p.upload}).catch(()=>{});};
    const install=$("#tpInstall"),input=$("#tpName"),conflict=$("#tpConflict");
    input.oninput=()=>{
      const name=input.value.trim();
      const taken=(TOOLSETS[nid]?.tools||[]).some(t=>t.name.toLowerCase()===name.toLowerCase());
      conflict.textContent=taken?"Na tym urządzeniu jest już narzędzie o tej nazwie":"";
      install.disabled=taken||!/^[\w-][\w.-]{0,95}$/.test(name);
    };input.oninput();
    install.onclick=async()=>{
      install.disabled=input.disabled=$("#tpCancel").disabled=true;
      install.closest(".modal").onclick=null;
      try{
        await toolPackage({action:"install",upload:p.upload,digest:p.digest,name:input.value.trim()});
        if(install.isConnected){cancelModalWork=null;closeModal();}toast("Zapisano narzędzie");
        await loadToolsets();updToolsTable();
      }catch(e){toast(e.message);if(install.isConnected){input.disabled=$("#tpCancel").disabled=false;input.oninput();}}
    };
  });
}
const toolDocument=()=>typeof window.SwarmApp?.saveToolDocument==="function";
function toolFolderHTML(id,value=""){
  return `<div class="row"><input id="${id}" style="flex:3;min-width:0" value="${esc(value)}"><button class="b2" id="${id}Pick">Wybierz folder</button></div>`;
}
function toolBindFolder(id){
  const input=$("#"+id),pick=$("#"+id+"Pick");
  pick.onclick=async()=>{try{
    pick.disabled=true;const r=await toolPackage({action:"pick",folder:input.value});if(r.folder){input.value=r.folder;input.dispatchEvent(new Event("input"));}
  }catch(e){toast(e.message);}finally{pick.disabled=false;}};
}
async function toolWrite(action,btn,folder){
  const document=toolDocument();btn.disabled=true;
  try{
    const r=await toolPackage({...action,folder,document});
    if(document)window.SwarmApp.saveToolDocument(r.name);
    else toast("✓ "+r.path);
    return true;
  }catch(e){toast(e.message);return false;}finally{btn.disabled=false;}
}
function toolExportZIP(index){
  const t=TOOLSETS[S.self].tools[index];
  const src=t.workDir&&!t.workDir.includes("{")?t.workDir:(/^(?:[a-z]:[\\/]|\/)/i.test(t.command)?t.command.replace(/[\\/][^\\/]+$/,""):"");
  modal(`<h3>Eksportuj ZIP</h3><b>${esc(t.title||t.name)}</b>
    ${t.found?`<p class="small" style="overflow-wrap:anywhere">${esc(t.found)}</p>`:""}
    <label>Folder z plikami narzędzia</label>${toolFolderHTML("tpSource",src)}
    <p class="muted small">ZIP zawiera cały folder, także pliki ukryte. Sprawdź, czy nie ma w nim haseł, kluczy ani prywatnych danych. Puste pole zapisuje samą definicję. Programy i modele spoza folderu trzeba zapewnić oddzielnie.</p>
    <button class="b2" id="tpScan">Sprawdź zawartość</button><div id="tpPreview"></div>
    ${toolDocument()?"":'<label>Folder docelowy</label>'+toolFolderHTML("tpDest")}
    <div class="row" style="margin-top:12px"><button class="b" id="tpSave" disabled>Zapisz ZIP</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  if(toolDocument())$("#tpSourcePick").hidden=true;else{toolBindFolder("tpSource");toolBindFolder("tpDest");}
  const input=$("#tpSource"),save=$("#tpSave"),scan=$("#tpScan"),preview=$("#tpPreview");
  let plan;
  input.oninput=()=>{preview.innerHTML="";save.disabled=true;plan=null;};
  scan.onclick=async()=>{
    input.oninput();scan.disabled=true;
    const root=input.value.trim();
    try{
      const p=await toolPackage({action:"scan",name:t.name,root});
      if(root!==input.value.trim())return;
      preview.innerHTML=(p.files.length?"":'<p style="color:var(--warn)"><b>ZIP zawiera tylko definicję. Brak plików programu.</b></p>')+toolPreview(p);
      plan={action:"export",name:t.name,root,digest:p.digest};save.disabled=false;
    }catch(e){toast(e.message);}finally{scan.disabled=false;}
  };
  save.onclick=async()=>{if(plan&&await toolWrite(plan,save,$("#tpDest")?.value.trim())&&save.isConnected)closeModal();};
}

// edytor narzędzia – formularz zamiast JSON (JSON dostępny dla zaawansowanych)
function toolEditor(nid,idx,preset){
  const ts=TOOLSETS[nid]||{tools:[]};
  const t=preset||stripFound(ts.tools[idx]);
  const typeOpt=v=>["text","textarea","number","select","file","model"].map(o=>`<option ${o===v?"selected":""} value="${o}">${{text:"tekst",textarea:"długi tekst",number:"liczba",select:"lista wyboru",file:"plik",model:"model z roju"}[o]}</option>`).join("");
  const prow=p=>`<tr><td><input class="pN" value="${esc(p.name)}" placeholder="nazwa"></td><td><input class="pL" value="${esc(p.label||"")}" placeholder="etykieta"></td><td><select class="pT">${typeOpt(p.type||"text")}</select></td><td><input class="pD" value="${esc(p.default||"")}"></td><td><input class="pO" value="${esc(p.options||"")}" placeholder="a|b|c"></td><td><button class="b2" onclick="this.closest('tr').remove()">✕</button></td></tr>`;
  modal(`<h3>${idx===null||idx===undefined?"Nowe narzędzie":"Edycja narzędzia"} – ${esc(nodeName(nid))}</h3>
   ${t.note?`<p class="small muted">${esc(t.note)}</p>`:""}
   <div class="row"><div><label>Nazwa (bez spacji)</label><input id="teName" value="${esc(t.name)}"></div><div><label>Tytuł</label><input id="teTitle" value="${esc(t.title||"")}"></div>
    <div><label>Do czego</label><select id="tePur">${Object.entries(PURPOSE_PL).map(([k,v])=>`<option value="${k}" ${k===t.purpose?"selected":""}>${v}</option>`).join("")}</select></div></div>
   <div class="row"><div style="flex:2"><label>Program (polecenie lub pełna ścieżka)</label><input id="teCmd" value="${esc(t.command||"")}" list="teBins"><datalist id="teBins">${["sd-cli","sd","whisper-cli","piper","ffmpeg","python3","python","llama-server"].map(b=>`<option>${b}</option>`).join("")}</datalist></div>
    <div><label>Folder roboczy</label><input id="teWd" value="${esc(t.workDir||"")}" placeholder="opcjonalnie"></div></div>
   <label>Argumenty – jeden w linii. Zmienne: {nazwa_parametru}, {out}, {threads}, {models}, {tools}, {job}, {rpc}. Linia w [nawiasach] jest opcjonalna, np. <code>[-i {image}]</code></label>
   <textarea id="teArgs" style="min-height:120px;font-family:ui-monospace,Consolas,monospace;font-size:12px">${esc((t.args||[]).join("\n"))}</textarea>
   <label>Tekst na wejście programu (stdin, opcjonalnie)</label><input id="teStdin" value="${esc(t.stdin||"")}" placeholder="np. {text}">
   <h3 style="margin-top:12px">Parametry (pola w oknie uruchamiania)</h3>
   <div style="overflow:auto"><table id="teP"><tr><th>Nazwa</th><th>Etykieta</th><th>Typ</th><th>Domyślnie</th><th>Opcje</th><th></th></tr>${(t.params||[]).map(prow).join("")}</table></div>
   <button class="b2" id="teAddP" style="margin-top:6px">+ Parametr</button>
   <div class="row"><div><label>Pliki wyników</label><input id="teGlob" value="${esc(t.outputGlob||"*")}"></div><div><label>Min. RAM (MB)</label><input id="teRam" type="number" value="${t.minRamMb||0}"></div><div><label>Limit czasu (min)</label><input id="teTo" type="number" value="${t.timeoutMin??60}"></div></div>
   <label class="check"><input type="checkbox" id="teRes" ${t.resumable?"checked":""}> Można wznowić po przerwie (program obsługuje SWARM_RESUME)</label>
   <div class="row" style="margin-top:8px"><button class="b2" id="teRead">Wczytaj JSON z dysku</button>${toolLocal(nid)?'<button class="b2" id="teWrite">Eksportuj do JSON</button>':""}</div>
   <div id="teDest" hidden><label>Folder docelowy</label>${toolFolderHTML("teFolder")}<button class="b" id="teWriteGo">Zapisz JSON</button></div>
   <details style="margin-top:8px"><summary class="small">Zaawansowane: definicja JSON</summary><textarea id="teJson" style="min-height:160px;font-family:ui-monospace,Consolas,monospace;font-size:12px"></textarea><button class="b2" id="teFromJson">Wczytaj z JSON</button></details>
   <div class="row" style="margin-top:12px"><button class="b" id="teSave">Zapisz na urządzeniu</button><button class="b2" onclick="closeModal()">Anuluj</button></div>`);
  const collect=()=>{ const o={...t,name:$("#teName").value.trim(),title:$("#teTitle").value.trim(),purpose:$("#tePur").value,command:$("#teCmd").value.trim(),workDir:$("#teWd").value.trim(),
      args:$("#teArgs").value.split("\n").map(x=>x.trim()).filter(Boolean),stdin:$("#teStdin").value,outputGlob:$("#teGlob").value.trim(),minRamMb:+$("#teRam").value||0,timeoutMin:+$("#teTo").value||0,resumable:$("#teRes").checked,
      params:[...document.querySelectorAll("#teP tr")].slice(1).map(r=>({name:r.querySelector(".pN").value.trim(),label:r.querySelector(".pL").value,type:r.querySelector(".pT").value,default:r.querySelector(".pD").value,options:r.querySelector(".pO").value})).filter(p=>p.name)};
    if(!o.stdin) delete o.stdin; return o; };
  const sync=()=>{ $("#teJson").value=JSON.stringify(collect(),null,2); };
  document.querySelector(".modal details").ontoggle=sync;
  $("#teAddP").onclick=()=>{ $("#teP").insertAdjacentHTML("beforeend",prow({name:"",label:"",type:"text",default:""})); };
  $("#teRead").onclick=()=>toolReadJSON(nid,idx);
  if($("#teWrite")){
    const exportJSON=btn=>toolWrite({action:"json",definition:collect()},btn,$("#teFolder").value.trim());
    $("#teWrite").onclick=e=>{if(toolDocument())exportJSON(e.target);else $("#teDest").hidden=false;};
    toolBindFolder("teFolder");$("#teWriteGo").onclick=e=>exportJSON(e.target);
  }
  $("#teFromJson").onclick=()=>{ let o; try{ o=toolJSON($("#teJson").value); }catch(e){ toast("Błąd JSON: "+e.message); return; } closeModal(); toolEditor(nid,idx,o); };
  $("#teSave").onclick=async()=>{
    const o=collect(); if(!/^[\w.-]+$/.test(o.name)){ toast("Nazwa: tylko litery, cyfry, - _ ."); return; }
    if(!o.command){ toast("Podaj program"); return; }
    if(!TOOLSETS[nid]) await loadToolsets();
    if(!TOOLSETS[nid]||TOOLSETS[nid].error){toast("Urządzenie niedostępne");return;}
    const list=(TOOLSETS[nid].tools||[]).map(stripFound);
    if(idx===null||idx===undefined){ if(list.some(x=>x.name===o.name)){ toast("Na tym urządzeniu jest już narzędzie o tej nazwie"); return; } list.push(o); } else list[idx]=o;
    try{ await saveToolset(nid,list); closeModal(); toast("Zapisano narzędzie"); }catch(e){ toast(e.message); }
  };
}
// ---------- programy (instalator) ----------
let PROG_POLL=null;
async function drawPrograms(){
  const box=$("#progBox"); if(!box) return;
  const nid=($("#tnNode")&&$("#tnNode").value)||store.get("toolNode",S.self);
  let d; try{ d=await api(`/api/node/${nid}/local/install`); }catch(e){ box.innerHTML=`<h3>Programy dla narzędzi i usług</h3><div class="small" style="color:var(--err)">${esc(nodeName(nid))}: ${esc(e.message)}</div>`; return; }
  const canInst=can("admin");
  const methodPL={pobranie:"pobierz z GitHuba",system:"menedżer pakietów systemu",winget:"winget",brew:"Homebrew"};
  box.innerHTML=`<h3>Programy dla narzędzi i usług – ${esc(nodeName(nid))}</h3>
   <p class="small muted">${d.android?"Android nie pozwala uruchamiać pobranych programów – na telefonie działają tylko silnik czatu wbudowany w aplikację i narzędzia na innych urządzeniach roju.":`Programy pobrane przez rój trafiają do folderu <code>${esc(d.dir)}</code> i nie wymagają uprawnień administratora. ${d.os==="linux"&&!d.rootHelper?"Instalacja z menedżera pakietów działa po zainstalowaniu aplikacji z paczki .deb/.rpm – inaczej użyj polecenia podanego przy programie.":""}`}</p>
   <div class="listcap">${d.packages.map(p=>{ const j=p.job; const busy=j&&j.status==="trwa";
     return `<div class="ev" style="display:block"><div><b>${esc(p.name)}</b> ${p.installed?`<span class="pill st-done">zainstalowany</span>`:`<span class="pill st-queued">brak</span>`}</div>
      <div class="small muted">${esc(p.desc)}<br>Do: ${esc(p.for)}${p.size?" · "+esc(p.size):""}</div>
      ${p.installed?`<div class="small muted">${esc(p.installed)}</div>`:""}
      ${busy?`<div class="bar"><i style="width:${(j.progress||0).toFixed(0)}%"></i></div><div class="small">${esc(j.step||"")}</div>`:""}
      ${j&&j.status==="błąd"?`<div class="small" style="color:var(--err)">${esc(j.error)}</div>`:""}
      ${j&&j.status==="gotowe"&&!busy?`<div class="small" style="color:var(--ok)">✓ ${esc(j.step)}</div>`:""}
      <div style="margin-top:5px;display:flex;flex-wrap:wrap;gap:5px">${canInst&&!busy?(p.methods||[]).map(m=>`<button class="b2" onclick="installProg('${nid}','${p.id}','${m}')">${p.installed?"↻ Zainstaluj ponownie":"⬇ Zainstaluj"} (${methodPL[m]||m})</button>`).join(""):""}</div>
      ${!(p.methods||[]).length&&!p.installed&&p.manual?`<div class="small" style="margin-top:4px">Ręcznie: <code>${esc(p.manual)}</code></div>`:""}
      ${(p.extras||[]).length?`<div style="margin-top:6px">${p.extras.map(e=>{ const ej=e.job; const eb=ej&&ej.status==="trwa"; return `<div class="small">• ${esc(e.name)} (${esc(e.size)}) ${e.have?'<span style="color:var(--ok)">✓ pobrany</span>':eb?`– ${(ej.progress||0).toFixed(0)}%`:canInst&&!d.android?`<a href="#" onclick="installProg('${nid}','${e.id}');return false">pobierz</a>`:""}${ej&&ej.status==="błąd"?` <span style="color:var(--err)">${esc(ej.error)}</span>`:""}</div>`; }).join("")}</div>`:""}
     </div>`; }).join("")}</div>`;
  const busy=d.packages.some(p=>(p.job&&p.job.status==="trwa")||(p.extras||[]).some(e=>e.job&&e.job.status==="trwa"));
  clearTimeout(PROG_POLL); if(busy&&TAB==="narzedzia") PROG_POLL=setTimeout(drawPrograms,2000);
}
async function installProg(nid,id,method){
  if(!can("admin")){ toast("Instalacja programów wymaga roli administratora"); return; }
  try{ await api(`/api/node/${nid}/local/install`,{json:{id,method:method||""}}); toast("Instalacja rozpoczęta na "+nodeName(nid)); }catch(e){ toast(e.message,9000); }
  if(TAB!=="narzedzia") goTab("narzedzia");
  if($("#tnNode")){ $("#tnNode").value=nid; store.set("toolNode",nid); }
  drawPrograms(); setTimeout(()=>loadToolsets().then(updToolsTable),3000);
}

async function editDevice(id){
  const box=$("#devEdit"); if(!box||!S.state.nodes[id]||!can("operator"))return;
  DEV_OPEN=id;
  document.querySelectorAll("#branch-urzadzenia [data-dev]").forEach(b=>b.classList.toggle("selected",b.dataset.dev===id));
  const seq=++devRequest, current=()=>seq===devRequest&&DEV_OPEN===id&&box===$("#devEdit");
  updDevList();
  function unavailable(reason){
    box.innerHTML=`<div class="card"><h3>${esc(nodeName(id))}</h3>
      <p class="small">${esc(S.state.nodes[id]?.http)} · ${esc(reason)}</p>
      <div class="row"><button class="b2" id="devRetry">Spróbuj ponownie</button>
      ${canForget(id)?'<button class="b2 danger" id="e_forget">Usuń wpis</button>':""}
      <button class="b2" onclick="closeDevice()">Zamknij</button></div></div>`;
    $("#devRetry").onclick=()=>editDevice(id);
    if($("#e_forget"))$("#e_forget").onclick=()=>forgetDevice(id);
  }
  box.innerHTML=`<div class="card">${esc(nodeName(id))} · Wczytywanie ustawień…</div>`;
  box.scrollIntoView?.({block:"start"});
  if(!alive(id)&&id!==S.self){unavailable(t("Urządzenie jest rozłączone."));return;}
  let d;
  try{
    d=await api(`/api/node/${encodeURIComponent(id)}/local/config`);
    if(!current())return;
    if((d.config.nodeId&&d.config.nodeId!==id)||(d.report?.id&&d.report.id!==id))
      throw new Error(t("Pod tym adresem odpowiada inne urządzenie."));
  }catch(e){if(current())unavailable(e.message);return;}
  const c=d.config, L=c.limits, Lm=c.llama, r=d.report;
  const isLeader=id===S.info.leaderId;
  box.innerHTML = `<div class="card" style="margin-top:14px">
   <div class="row"><h3 style="flex:3;margin:0">Zarządzanie: ${esc(c.name)}</h3><div style="flex:0 0 auto"><button class="b2" onclick="closeDevice()">Zamknij</button></div></div>
   <strong id="devCPU" data-id="${esc(id)}">${esc(deviceCPU(id))}</strong>
   <div style="display:flex;flex-wrap:wrap;gap:6px;margin:10px 0">
    <button class="b2" onclick="manage('${id}','restart')" title="model w pamięci działa dalej">↻ Uruchom ponownie aplikację</button>
    ${c.paused?`<button class="b2" onclick="manage('${id}','resume')">▶ Wznów pracę</button>`:`<button class="b2" onclick="manage('${id}','pause')">⏸ Wstrzymaj pracę</button>`}
    <button class="b2" onclick="manage('${id}','quit')">⏹ Zamknij aplikację</button>
    <button class="b2" onclick="showDevLog('${id}')">📜 Dziennik</button>
    ${isLeader?"":`<button class="b2" onclick="nodeAct('${id}','lead')">👑 Uczyń koordynatorem</button>`}
    <button class="b2" onclick="leaveDialog('${id}')">⛓ Odłącz od roju…</button>
   </div>
   <div class="grid" style="margin-top:10px">
    <div><h3>Ogólne i foldery</h3>
      <label>Nazwa urządzenia</label><input id="e_name" value="${esc(c.name)}">
      <label>Język aplikacji na tym urządzeniu (powiadomienia, dziennik, panel)</label><select id="e_lang" data-notr><option value="" ${c.lang?"":"selected"}>🌐 ${esc(t("język systemu"))}${d.systemLang?" – "+esc((I18N.LANGS.find(x=>x[0]===d.systemLang)||["",d.systemLang])[1]):""}</option>${I18N.LANGS.map(([k,n])=>`<option value="${k}" ${c.lang===k?"selected":""}>${esc(n)}</option>`).join("")}</select>
      <label>Modele</label><div class="row" style="flex-wrap:nowrap"><input id="e_dm" value="${esc(c.dirs.models)}" readonly style="flex:3;opacity:.8"><button class="b2" style="flex:0 0 auto" onclick="closeModal();goTab('ustawienia','mdirBox')">Przenieś…</button></div>
      <label>Wyniki zadań</label><input id="e_do" value="${esc(c.dirs.outputs)}">
      <label>Pobrane / zapisane z czatu</label><input id="e_dd" value="${esc(c.dirs.downloads)}">
      <label>Pamięć podręczna</label><input id="e_dc" value="${esc(c.dirs.cache)}">
      <div class="small muted" style="margin-top:6px">Wolne miejsce: ${Object.entries(d.metrics.diskFree||{}).map(([k,v])=>k+" "+fmtB(v)).join(" · ")}</div>
    </div>
    <div><h3>Zasoby i zachowanie</h3>
      <label>Tryb</label><select id="e_mode" onchange="$('#e_force').classList.toggle('hidden',this.value!=='force')"><option value="auto" ${L.mode==="auto"?"selected":""}>Automatyczny – aplikacja sama dostosowuje się do baterii, temperatury i obciążenia</option><option value="manual" ${L.mode==="manual"?"selected":""}>Ręczny – stałe wartości poniżej (wątki najwyżej tyle, ile rdzeni)</option><option value="force" ${L.mode==="force"?"selected":""}>⚠ Wymuś – dokładnie ustawione wartości, bez żadnych ograniczeń</option></select>
      <div id="e_force" class="banner warn small ${L.mode==="force"?"":"hidden"}" style="margin-top:6px"><div class="dot"></div><div>⚠ Tryb „Wymuś”: rój bierze dokładnie ustawioną liczbę wątków (także więcej niż rdzeni; 0 – wszystkie rdzenie) i pełny limit RAM – również pamięć, której używają inne programy – i nie zmniejsza pracy przy obciążeniu, oszczędzaniu baterii ani chłodzeniu. Urządzenie może zwalniać, a w skrajnych przypadkach system operacyjny może siłowo zamknąć procesy (aplikację roju, silnik modeli albo inne programy). Gdy system siłowo zamknie proces roju, urządzenie samo przechodzi na lżejsze ustawienia (wątki −1, RAM −1 GB na krok) – aż do wartości trybu automatycznego. Ustawione progi baterii i temperatury nadal działają.</div></div>
      <div class="row"><div><label>Maks. RAM dla klastra (%)</label><input id="e_ram" type="number" min="5" max="99" value="${L.maxRamPercent}"></div><div><label>Wątki (0 = auto)</label><input id="e_thr" type="number" min="0" value="${L.maxThreads}"></div></div>
      <label class="check" title="Gdy model albo narzędzie nie zmieści się w RAM żadnego urządzenia (nawet po podzieleniu), rój uruchomi je na urządzeniu, na którym zmieści się razem ze swapem (plik stronicowania w Windows, zram/swap w Linuksie i Androidzie). Działa wtedy wolniej."><input type="checkbox" id="e_swap" ${L.noSwap?"":"checked"}> Gdy zabraknie RAM – korzystaj ze swapu (wolniej)${d.metrics.swapTotal?` <span class="small muted">· wolne ${fmtB(d.metrics.swapFree)} z ${fmtB(d.metrics.swapTotal)}</span>`:` <span class="small muted">· to urządzenie nie ma swapu</span>`}</label>
      <div class="row"><div><label>Zadań naraz</label><input id="e_slots" type="number" min="1" value="${L.slots}"></div><div><label>Maks. temperatura (°C)</label><input id="e_temp" type="number" value="${L.maxTempC}"></div></div>
      <div class="row"><div><label>Min. bateria bez ładowarki (%)</label><input id="e_bat" type="number" value="${L.minBattery}"></div></div>
      <label class="check"><input type="checkbox" id="e_chg" ${L.requireCharging?"checked":""}> Pracuj tylko podczas ładowania</label>
      <label class="check"><input type="checkbox" id="e_keepScreen" ${c.keepScreenOn?"checked":""}> Pracuj przy wyłączonym ekranie</label>
      <label class="check"><input type="checkbox" id="e_rag" ${c.ragEnabled?"checked":""}> Włącz pamięć roju (RAG)</label>
      <label class="check"><input type="checkbox" id="e_ragPrivate" ${c.ragPrivate?"checked":""}> Tryb prywatny – nie zapisuj nowych rozmów w pamięci</label>
      <label>Rola w roju</label><select id="e_role">${roleOptions(L.role||(L.allowCoordinator===false?"agent":"auto"))}</select>
      <label>Po starcie lub połączeniu z Wi‑Fi</label><select id="e_aj">${[["ask","zapytaj o zgodę (tutaj albo w panelu koordynatora)"],["auto","dołącz do roju bez pytania"],["off","nie uruchamiaj się samo"]].map(([v,t])=>`<option value="${v}" ${(c.autoJoin||"ask")===v?"selected":""}>${t}</option>`).join("")}</select>
      <label>Dziennik działania</label><select id="e_log">${[["normal","zwykły – zmiany, błędy, ważne zdarzenia"],["verbose","szczegółowy – też decyzje i żądania zmieniające stan"],["debug","wszystko – każde żądanie, rozmiar, kto i jak długo (sekrety maskowane)"]].map(([v,t])=>`<option value="${v}" ${(c.logLevel||"normal")===v?"selected":""}>${t}</option>`).join("")}</select>
      <div class="small muted">„Wszystko” zapisuje bardzo dużo – przydatne do zgłaszania błędów, potem wróć do zwykłego. Dziennik obejrzysz i pobierzesz w Zarządzaj → 📜 Dziennik.</div>
      ${(S.state.settings.wakeAutoApprove||[]).includes(id)?`<div class="small muted">Koordynator zawsze zezwala temu urządzeniu · <a href="#" onclick="wakeDo('${id}','forget');return false">pytaj znowu</a></div>`:""}
      <div class="small muted">Teraz: ${r.threads} wątków, ${fmtB(r.ramBudget)} RAM${r.reason?", "+esc(r.reason):""}</div>
    </div>
    <div><h3>Silnik LLM (llama.cpp)</h3>
      <label>Ścieżka llama-server (@wbudowany = z aplikacji Android)</label><input id="e_ls" value="${esc(Lm.serverPath)}" placeholder="np. /usr/bin/llama-server lub C:\\llama.cpp\\llama-server.exe">
      <div class="row"><div><label>Kontekst (tokeny)</label><input id="e_ctx" type="number" min="0" max="2147483647" step="1" value="${Lm.ctxSize}"></div><div><label>Dodatkowe argumenty</label><input id="e_xa" value="${esc(Lm.extraArgs)}" placeholder="np. -ngl 99"></div></div>
      <label class="check"><input type="checkbox" id="e_keep" ${Lm.keepLoaded?"checked":""}> Trzymaj model w pamięci (szybsze odpowiedzi, zajmuje RAM)</label>
      <label>Pamięć kontekstu (KV cache)</label><select id="e_kv">${[["","8 bitów – szybciej, o połowę mniej pamięci (zalecane)"],["f16","16 bitów – bez kompresji"],["q4_0","4 bity – najmniej pamięci, możliwa niższa jakość"]].map(([v,t])=>`<option value="${v}" ${(Lm.kvCache||"")===v?"selected":""}>${t}</option>`).join("")}</select>
      <label class="check"><input type="checkbox" id="e_draft" ${Lm.noDraft?"":"checked"}> Przyspieszaj duże modele małym modelem pomocniczym z tej samej rodziny (dekodowanie spekulatywne)</label>
      <div class="small muted">Model pomocniczy dobiera się sam spośród pobranych modeli (np. Qwen3‑0.6B dla Qwen3‑14B), gdy starczy pamięci. Zmiany działają od następnego pytania.</div>
      <h3 style="margin-top:12px">Dzielenie dużych modeli</h3>
      <label class="check"><input type="checkbox" id="e_share" ${Lm.shareRam?"checked":""}> Udostępniaj RAM innym (rpc-server)</label>
      <div id="rpcStatus" role="status" data-node="${esc(id)}" data-enabled="${!!Lm.shareRam}" class="badge ${r?.rpc?"ok":"warn"}">${esc(rpcLabel(r,Lm.shareRam))}</div>
      <label>Ścieżka rpc-server</label><input id="e_rp" placeholder="@wbudowany" value="${esc(Lm.rpcPath)}">
      <div class="row"><div><label>Ile MB udostępnić (0 = limit)</label><input id="e_rmb" type="number" value="${Lm.shareRamMb}"></div><div><label>Port</label><input id="e_rport" type="number" min="1" max="65534" required value="${Lm.rpcPort}"></div></div>
      <label>Dodatkowe argumenty rpc-server</label><input id="e_rargs" value="${esc(Lm.rpcArgs||"")}">
      <div class="small muted">⚠ rpc-server nie ma hasła – włączaj tylko w zaufanej sieci domowej.</div>
    </div>
    <div><h3>Zewnętrzne serwery (Ollama, LM Studio…)</h3>
      <textarea id="e_ext" placeholder="nazwa = http://127.0.0.1:11434">${esc((c.externals||[]).map(x=>`${x.name} = ${x.url}`).join("\n"))}</textarea>
      <h3 style="margin-top:12px">Test wydajności</h3>
      <div id="benchBox" class="small">${c.bench?`${c.bench.gflops.toFixed(1)} GFLOPS · pamięć ${c.bench.memGBs.toFixed(1)} GB/s · wynik ${Math.round(c.bench.score)}<br>${esc(c.bench.recText)}`:"Jeszcze nie wykonano."}</div>
      <div style="margin-top:8px" class="row"><button class="b2" id="e_bench">Uruchom test (~5 s)</button><button class="b2" id="e_unload">Zwolnij model z RAM</button></div>
    </div>
   </div>
   <h3 style="margin-top:14px">Narzędzia na tym urządzeniu</h3>
   <p class="small">${(c.tools||[]).length?(c.tools||[]).map(t=>`<span class="badge">${esc(t.title||t.name)}</span>`).join(" "):'<span class="muted">brak</span>'} · <a href="#" onclick="store.set('toolNode','${id}');goTab('narzedzia');return false">Zarządzaj w zakładce Narzędzia →</a></p>
   <div class="row" style="margin-top:12px"><button class="b" id="e_save">Zapisz ustawienia urządzenia</button>
   ${canForget(id)?`<button class="b2 danger" id="e_forget">Usuń wpis</button>`:""}</div></div>`;
  $("#e_bench").onclick=async()=>{ $("#e_bench").disabled=true; $("#benchBox").textContent="Test w toku…"; try{ const b=await api(`/api/node/${id}/local/bench`,{json:{}}); if(!current())return; $("#benchBox").innerHTML=`${b.gflops.toFixed(1)} GFLOPS · pamięć ${b.memGBs.toFixed(1)} GB/s · wynik ${Math.round(b.score)}<br>${esc(b.recText)}`; }catch(e){ if(!current())return; $("#benchBox").textContent=e.message; } $("#e_bench").disabled=false; };
  $("#e_unload").onclick=async()=>{ try{ await api(`/api/node/${id}/local/unload`,{json:{}}); toast("Zwolniono"); }catch(e){ toast(e.message); } };
  if($("#e_forget")) $("#e_forget").onclick=()=>forgetDevice(id);
  const deviceValues=()=>{
    const tools=c.tools||[];
    const ext=$("#e_ext").value.split("\n").map(l=>l.split("=")).filter(p=>p.length>=2&&p[1].trim()).map(p=>({name:p[0].trim(),url:p.slice(1).join("=").trim()}));
    return { loraEnabled:c.loraEnabled,loraExact:c.loraExact,loraAdapter:c.loraAdapter,loraModel:c.loraModel,name:$("#e_name").value.trim(), lang:$("#e_lang").value,  ragEnabled:$("#e_rag").checked, ragPrivate:$("#e_ragPrivate").checked, webSearchEnabled:c.webSearchEnabled,webSearchProvider:c.webSearchProvider,searxUrl:c.searxUrl, dirs:{models:$("#e_dm").value,outputs:$("#e_do").value,downloads:$("#e_dd").value,cache:$("#e_dc").value},
      limits:{mode:$("#e_mode").value,maxRamPercent:+$("#e_ram").value,maxThreads:+$("#e_thr").value,noSwap:!$("#e_swap").checked,slots:+$("#e_slots").value,minBattery:+$("#e_bat").value,requireCharging:$("#e_chg").checked,maxTempC:+$("#e_temp").value,role:$("#e_role").value},
      llama:{serverPath:$("#e_ls").value.trim(),ctxSize:+$("#e_ctx").value,extraArgs:$("#e_xa").value,kvCache:$("#e_kv").value,noDraft:!$("#e_draft").checked,keepLoaded:$("#e_keep").checked,rpcPath:$("#e_rp").value.trim(),shareRam:$("#e_share").checked,shareRamMb:+$("#e_rmb").value,rpcPort:+$("#e_rport").value,rpcArgs:$("#e_rargs").value},
      externals:ext, tools, autoJoin:$("#e_aj").value, logLevel:$("#e_log").value };
  };
  let initial=deviceValues();
  bindAwake($("#e_keepScreen"),id,d);
  $("#e_save").disabled=!isCoordinator();
  $("#e_save").onclick=async()=>{
    if(!$("#e_ctx").reportValidity()||!$("#e_rport").reportValidity()||!validRPCInput($("#e_rp")))return;
    if($("#e_mode").value==="force" && L.mode!=="force" && !confirm(FORCE_WARN+"\n\nWłączyć tryb „Wymuś” na urządzeniu "+(c.name||"")+"?")) return;
    try{
      const current=deviceValues(),changes=changedFields(initial,current,true);
      if(!Object.keys(changes).length)return;
      await patchDevice(id,d,changes);initial=current; toast("Zapisano ustawienia urządzenia");
    }catch(e){ toast(e.message); }
  };
}

// ---------- Ustawienia klastra ----------
// ---------- Gdzie są przechowywane modele (jak w YuE2 Studio; każde urządzenie osobno) ----------
const STOR={};   // nid → {d, picked, error, asking, typing}
let STOR_T=0;
async function storLoad(nid){
  const x=STOR[nid]||(STOR[nid]={});
  try{ x.d=await api(`/api/node/${nid}/local/models/storage`); x.loadErr=null; }catch(e){ x.loadErr=e.message; }
}
async function drawModelDirs(reload=true){
  if(!$("#mdirBox")) return;
  const ns=nodes().filter(n=>alive(n.id));
  if(reload) await Promise.all(ns.map(n=>storLoad(n.id)));
  const box=$("#mdirBox"); if(!box) return;
  const off=nodes().filter(n=>!alive(n.id));
  box.innerHTML=`<h3>📁 Gdzie są przechowywane modele</h3>
   <p class="small muted">Modele mogą leżeć w wybranym przez ciebie folderze, także na innym dysku (również NTFS, exFAT i USB) albo na karcie pamięci. Pliki naprawdę tam są: aplikacja zapisuje, gdzie jest folder, i tam je czyta i zapisuje — bez żadnych dowiązań. Wyniki, pobrane pliki i ustawienia zostają tam, gdzie są.</p>
   ${ns.map(n=>storNodeHTML(n)).join("")}
   ${off.length?`<p class="small muted">Rozłączone urządzenia (${off.map(n=>esc(n.name)).join(", ")}) zmienisz, gdy wrócą do sieci.</p>`:""}`;
  clearTimeout(STOR_T);
  if(ns.some(n=>STOR[n.id]?.d?.move?.running)&&TAB==="ustawienia") STOR_T=setTimeout(()=>drawModelDirs(),1000);
}
function storNodeHTML(n){
  const x=STOR[n.id]||{}, nid=n.id;
  const head=`<div style="border-top:1px solid var(--line);margin-top:10px;padding-top:8px"><b>${esc(n.name)}</b> <span class="small muted">${platIcon(n.platform)}</span>`;
  if(x.loadErr) return head+`<div class="small" style="color:var(--warn)">${esc(x.loadErr)}</div></div>`;
  if(!x.d) return head+`<div class="small muted">Wczytywanie…</div></div>`;
  const st=x.d.storage, mv=x.d.move||{}, op=can("operator");
  let h=head+`<div class="small" style="word-break:break-all;font-family:monospace;margin-top:2px">${esc(st.directory)}</div>
    <div class="small muted">Wolne ${fmtB(st.free)} z ${fmtB(st.total)} na tym dysku · pobrane modele zajmują ${fmtB(st.used)}</div>`;
  if(mv.running){
    const pct=mv.total>0?Math.round(mv.done/mv.total*100):0;
    h+=`<div class="row" style="margin-top:6px;justify-content:space-between;flex-wrap:nowrap"><span class="small">⏳ ${mv.phase?esc(modelTransferLabel(mv.phase)):"Przenoszę modele"} · ${fmtB(mv.done)} z ${fmtB(mv.total)}</span>${op?`<button class="b2" onclick="storCancel('${nid}')">Anuluj</button>`:""}</div>
      <div class="bar"><i style="width:${pct}%"></i></div>
      <div class="small muted">Silnik jest zatrzymany na czas przenoszenia plików i uruchamia się ponownie przy następnym zadaniu.</div>`;
  } else if(x.picked){
    const p=x.picked, tight=p.free>0&&p.copy>p.free;
    h+=`<div style="margin-top:6px;border:1px solid var(--acc);border-radius:8px;padding:8px">
      <div class="small" style="overflow-wrap:anywhere">${p.copy>0?`Modele trafią do ${esc(p.directory)}: do skopiowania ${fmtB(p.copy)}, wolne tam ${fmtB(p.free)}.`:`Modele trafią do ${esc(p.directory)}: to ten sam dysk, więc nic nie jest kopiowane.`}</div>
      ${tight?`<div class="small" style="color:var(--err)">Za mało tam miejsca.</div>`:""}
      <div class="row" style="justify-content:flex-end;margin-top:6px"><button class="b2" onclick="storUnpick('${nid}')">Anuluj</button>${nid===S.self?`<button class="b2" onclick="storSetDefault('${nid}',false,true)">${esc(t("Ustaw jako domyślny"))} · ${esc(p.path)}</button>`:""}<button class="b" ${tight?"disabled":""} onclick="storStart('${nid}',STOR['${nid}'].picked.path)">Przenieś</button></div></div>`;
  } else if(x.typing){
    const d=x.d, sug=d.suggestions||[];
    h+=`<div style="margin-top:6px;border:1px solid var(--line);border-radius:8px;padding:8px">
      ${sug.length?`<div class="small muted">Inne dyski i karty pamięci:</div>${sug.map(s=>`<div><a href="#" class="small" onclick="event.preventDefault();$('#stp_${nid}').value=${esc(JSON.stringify(s.path))}">${esc(s.label)}</a> <span class="small muted">– wolne ${fmtB(s.free)} · <code>${esc(s.path)}</code></span></div>`).join("")}`:""}
      <label>Folder (pełna ścieżka)</label><input id="stp_${nid}" placeholder="${d.os==="windows"?"D:\\\\":d.android?"/storage/emulated/0":"/mnt/dysk"}">
      <div class="small muted">Modele trafią do folderu „IamTheSwarm Modele” w środku.</div>
      <div class="row" style="justify-content:flex-end;margin-top:6px"><button class="b2" onclick="storUntype('${nid}')">Anuluj</button><button class="b" onclick="storPick('${nid}',$('#stp_${nid}').value)">Dalej</button></div></div>`;
  } else if(op){
    h+=`<div class="row" style="margin-top:6px"><button class="b2" ${x.asking?"disabled":""} onclick="storChoose('${nid}')">${x.asking?"⏳":"📁"} Przenieś do innego folderu</button>
      ${st.chosen?`<button class="b2" onclick="storStart('${nid}',null)">↩ Z powrotem do folderu domyślnego</button>`:""}</div>`;
  }
  if(!mv.running && st.factory!==undefined){
    h+=`<div class="small muted" style="overflow-wrap:anywhere;margin-top:8px">
      ${esc(t("Folder domyślny"))}: ${esc(st.default)}
    </div>`;

    if(op){
      h+=`<div class="row" style="margin-top:5px">
        <button class="b2"
          data-node="${esc(nid)}"
          ${st.directory===st.default?"disabled":""}
          onclick="storSetDefault(this.dataset.node)">
          ${esc(t("Ustaw jako domyślny"))}
        </button>

        <button class="b2"
          data-node="${esc(nid)}"
          ${st.default===st.factory?"disabled":""}
          onclick="storSetDefault(this.dataset.node,true)">
          ${esc(t("Przywróć ustawienie fabryczne"))}
        </button>
      </div>`;
    }
  }

  if(!mv.running){
    const went=(mv.moved||[]).filter(f=>!f.error), stayed=(mv.moved||[]).filter(f=>f.error);
    went.forEach(f=>{ h+=`<div class="small" style="color:var(--ok);margin-top:4px">${f.note?"Folder zmieniony: "+esc(f.note)+".":`Przeniesiono: modele (${fmtB(f.bytes)}).`}</div>`; });
    stayed.forEach(f=>{ h+=`<div class="small" style="color:var(--warn);margin-top:4px;word-break:break-word">Modele zostały na miejscu: ${esc(f.error)}</div>`; });
  }
  if(x.error) h+=`<div class="small" style="color:var(--err);margin-top:4px;word-break:break-word">${esc(x.error)}</div>`;
  return h+`</div>`;
}
function storSetDefault(nid,reset=false,picked=false){
  storGuard(nid,async x=>{
    const r=await api(
      nid===S.self?"/api/local/models/storage":`/api/node/${encodeURIComponent(nid)}/local/models/storage`,
      {
        method:"POST",
        json:reset?{resetDefault:true}:{setDefault:true,directory:picked?x.picked.path:undefined}
      }
    );

    x.d.storage=r.storage;x.picked=null;

    toast(t("Zapisano"));
  });
}

function storRedraw(){ drawModelDirs(false); }
async function storGuard(nid,work){ const x=STOR[nid]; x.error=null; try{ await work(x); }catch(e){ x.error=e.message; } storRedraw(); }
function storChoose(nid){
  const x=STOR[nid];
  if(!x.d.picker){ x.typing=true; x.error=null; storRedraw(); setTimeout(()=>$("#stp_"+nid)?.focus(),50); return; }
  x.asking=true; storRedraw();
  storGuard(nid,async x=>{ try{ const r=await api(`/api/node/${nid}/local/models/pick`,{json:{}}); if(r.picked) x.picked=r; } finally{ x.asking=false; } });
}
function storPick(nid,path){
  path=(path||"").trim(); if(!path){ toast("Wpisz folder"); return; }
  storGuard(nid,async x=>{ const r=await api(`/api/node/${nid}/local/models/pick`,{json:{path}}); if(r.picked){ x.picked=r; x.typing=false; } });
}
function storUnpick(nid){ STOR[nid].picked=null; storRedraw(); }
function storUntype(nid){ STOR[nid].typing=false; storRedraw(); }
async function storStart(nid,directory){
  const state=STOR[nid];
  if(!await confirmRemoval(state.d.storage.directory,t("Przenieść cały folder wraz z zawartością?")+" → "+(directory?state.picked.directory:state.d.storage.default),t("Przenieś")))return;
  storGuard(nid,async x=>{ const r=await api(`/api/node/${nid}/local/models/storage`,{json:{directory}}); x.picked=null; x.d.move=r.move; });
  setTimeout(()=>drawModelDirs(),400);
}
function storCancel(nid){ storGuard(nid,async()=>{ await api(`/api/node/${nid}/local/models/storage`,{json:{cancel:true}}); }); }
// ---------- Tryb pracy urządzeń: Automatyczny / Ręczny / ⚠ Wymuś (każde urządzenie albo wszystkie naraz) ----------
const MODES=[["auto","Automatyczny"],["manual","Ręczny"],["force","⚠ Wymuś"]];
const MODE_PENDING={}; // zapisany tryb, zanim dotrze nowy raport z urządzenia
function modeBoxHTML(){
  const ns=nodes();
  const btns=(id,cur)=>MODES.map(([m,l])=>`<button class="${m===cur?"b":"b2"}" style="padding:5px 11px" onclick="setDevMode(${id?`'${id}'`:"null"},'${m}')">${l}</button>`).join(" ");
  return `<h3>⚙ Tryb pracy urządzeń</h3>
   <p class="small muted"><b>Automatyczny</b> – rój sam dopasowuje się do baterii, temperatury i obciążenia, bierze tylko wolną pamięć. <b>Ręczny</b> – stałe wartości z ustawień urządzenia (wątki najwyżej tyle, ile rdzeni). <b>⚠ Wymuś</b> – dokładnie ustawione wątki i pełny limit RAM, bez ograniczeń.</p>
   <div class="banner warn small" style="margin:6px 0"><div class="dot"></div><div>${esc(FORCE_WARN)}</div></div>
   <table><tr><th>Urządzenie</th><th>Tryb</th><th>Wątki / RAM dla roju</th></tr>
   ${ns.map(n=>{ const r=rep(n.id), L=r&&r.limits||{}; if(MODE_PENDING[n.id]===L.mode) delete MODE_PENDING[n.id]; const cur=MODE_PENDING[n.id]||L.mode||"auto"; return `<tr><td><b>${esc(n.name)}</b>${alive(n.id)?"":" <span class=\"muted small\">(rozłączone)</span>"}</td>
     <td>${alive(n.id)&&can("operator")?btns(n.id,cur):esc((MODES.find(x=>x[0]===cur)||MODES[0])[1])}${r&&r.forceStep?`<div class="small" style="color:var(--warn)">${forceStepText(r.forceStep)}</div>`:""}</td>
     <td class="small">${r?`${r.threads} wątków · ${fmtB(r.ramBudget)}<br><span class="muted">ustawiono: ${L.maxThreads||"auto"} wątków · ${L.maxRamPercent||"?"}% RAM – zmienisz w ustawieniach urządzenia (Urządzenia → ⚙)</span>`:"—"}</td></tr>`; }).join("")}
   ${can("operator")?`<tr><td><b>Wszystkie urządzenia</b></td><td>${btns(null,"")}</td><td></td></tr>`:""}</table>`;
}
async function setDevMode(id,mode){
  const ids=id?[id]:nodes().filter(n=>alive(n.id)).map(n=>n.id);
  if(mode==="force" && !confirm(FORCE_WARN+"\n\nWłączyć tryb „Wymuś” "+(id?"na urządzeniu "+nodeName(id):"na wszystkich urządzeniach")+"?")) return;
  let ok=0;
  for(const nid of ids){
    try{
      const d=await api(`/api/node/${nid}/local/config`);
      await patchDevice(nid,d,{limits:{mode}}); ok++; MODE_PENDING[nid]=mode;
    }catch(e){ toast(nodeName(nid)+": "+e.message,6000); }
  }
  if(ok) toast(`Tryb „${(MODES.find(x=>x[0]===mode)||[])[1]}” – ${ok} urządz.`);
  const b=$("#modeBox"); if(b) setHTML(b,modeBoxHTML());
  if(TAB==="pulpit") render(true);
}
let panelTimer, panelPeriod=0;
function timingMs(key,fallback){
  const n=S?.state?.settings?.timings?.[key];
  return Number.isSafeInteger(n)&&n>=50?n:fallback;
}
function setPanelClock(){
  const period=timingMs("panel",1500);
  if(period===panelPeriod)return;
  clearInterval(panelTimer);
  panelPeriod=period;
  panelTimer=setInterval(refresh,period);
}
async function timingMenu(base){
  const box=$("#timingMenu");
  if(!box)return;
  let specs;
  try{
    specs=await api("/api/timings");
    if(!Array.isArray(specs))throw Error("Brak ustawień czasu");
  }catch(e){box.textContent=e.message;return;}
  if(!box.isConnected)return;
  const editable=isCoordinator()&&can("admin");
  const unit=s=>s.default>=60000?60000:s.default>=1000?1000:1;
  const current=s=>base.timings?.[s.key]??s.default;
  const groups=[...new Set(specs.map(s=>s.group))];
  const row=s=>{
    const u=unit(s),label=u===1?"ms":u===1000?"s":"min";
    return `<label style="display:grid;grid-template-columns:minmax(0,1fr) minmax(84px,30%);align-items:center;gap:12px;margin:12px 0">
      <span>${esc(t(s.label))} <small>(${label})</small>
        <span class="muted small" style="display:block">${s.min/u}–${s.max/u} ${label} · ${esc(t("Domyślnie"))} ${s.default/u} ${label}</span>
      </span>
      <input id="time_${esc(s.key)}" type="number" inputmode="decimal" required min="${s.min/u}" max="${s.max/u}" step="${u===1?1:u===1000?0.001:1}" value="${current(s)/u}" ${editable?"":"disabled"}>
    </label>`;
  };
  box.innerHTML=`<h3>⏱ Czasy działania</h3>
    <p class="muted small">${editable?"Wspólne dla całego roju. Zmiany zaczną obowiązywać przy kolejnych cyklach.":"Tylko podgląd. Edytuj na urządzeniu koordynatora."}</p>
    <form id="timingForm">
     ${groups.map((g,i)=>`<details ${i===0?"open":""} style="padding:10px 0;border-top:1px solid var(--line)">
       <summary style="cursor:pointer;font-weight:600">${esc(t(g))}</summary>
       ${specs.filter(s=>s.group===g).map(row).join("")}</details>`).join("")}
     <p class="small muted">Zmiana stanu przyspiesza sygnał koordynatora. Zwolnienie modelu działa tylko przy wyłączonej opcji pozostawienia w pamięci. Limity skanowania dotyczą nowych wyszukiwań.</p>
     <div id="timingStatus" role="status" class="small"></div>
     ${editable?'<div class="row" style="margin-top:12px;flex-wrap:wrap"><button type="button" class="b2" id="timeDefaults">Przywróć domyślne czasy</button><button type="button" class="b2" id="timeCancel">Anuluj</button><button class="b" type="submit" id="timeSave">Zapisz czasy</button></div>':""}
    </form>`;
  if(!editable)return;
  const form=$("#timingForm"),msg=$("#timingStatus"),save=$("#timeSave");
  const input=s=>box.querySelector("#time_"+s.key);
  const read=s=>Math.round(input(s).valueAsNumber*unit(s));
  function check(){
    const values=Object.fromEntries(specs.map(s=>[s.key,read(s)]));
    let reason="";
    if(values.control*2>values.heartbeat)reason="Sygnał koordynatora wymaga co najmniej dwóch cykli kontroli.";
    if(values.pingTimeout>=values.ping)reason="Limit pomiaru musi być krótszy niż odstęp między pomiarami.";
    if(values.retry>values.missing)reason="Przy braku programu odczekaj co najmniej tyle, co po innym błędzie RPC.";
    const bad=specs.find(s=>!input(s).validity.valid);
    if(bad)reason=t(bad.label)+" – "+input(bad).validationMessage;
    const dirty=specs.some(s=>values[s.key]!==current(s));
    msg.textContent=reason||(dirty?t("Niezapisane zmiany"):"");
    save.disabled=!!reason||!dirty||form.saving===true;
    return !save.disabled;
  }
  form.oninput=check;
  $("#timeDefaults").onclick=()=>{for(const s of specs)input(s).value=s.default/unit(s);check()};
  $("#timeCancel").onclick=()=>timingMenu(S.state.settings);
  form.onsubmit=async e=>{
    e.preventDefault();
    if(!check())return;
    const changed=Object.fromEntries(specs.filter(s=>read(s)!==current(s)).map(s=>[s.key,read(s)]));
    form.saving=true;save.disabled=true;
    try{
      if(await saveSettings(st=>{st.timings={...st.timings,...changed}},base)){
        toast("Zapisano czasy działania");
        await timingMenu(S.state.settings);
      }
    }finally{form.saving=false;if(form.isConnected)check();}
  };
  check();
}

function vUstawienia(){
  const st=S.state.settings;
  if(!can("admin")){ $("#main").innerHTML=bannerHTML()+`<div class="grid">${accountCard()}</div>`; return; }
  $("#main").innerHTML = bannerHTML()+`<div class="grid"><div class="card" style="grid-column:1/-1"><button class="b2" onclick="goTab(\'urzadzenia\',\'modeBox\')">Urządzenia → Tryb pracy</button></div>
  <div id="timingMenu" class="card" style="grid-column:1/-1"><h3>⏱ Czasy działania</h3></div>
  <div id="updBox" style="grid-column:1/-1"></div>
  ${accountCard()}${usersCard()}${securityCard(st)}
  <div class="card" id="mdirBox" style="grid-column:1/-1"><h3>📁 Gdzie są przechowywane modele</h3><div class="muted small">Wczytywanie…</div></div>
  <div class="card"><h3>Rój</h3>
   <label>Nazwa roju</label><input id="s_name" value="${esc(st.clusterName)}">
   <label>Gdzie zapisywać pliki wynikowe (domyślnie)</label>
   <select id="s_pol"><option value="origin" ${st.outputPolicy==="origin"?"selected":""}>na urządzeniu, z którego zlecono zadanie</option><option value="worker" ${st.outputPolicy==="worker"?"selected":""}>tam, gdzie liczono (bez kopiowania)</option><option value="node" ${st.outputPolicy==="node"?"selected":""}>zawsze na wybranym urządzeniu (np. serwer)</option></select>
   <label>Wybrane urządzenie do przechowywania</label><select id="s_onode"><option value="">—</option>${nodes().map(n=>`<option value="${n.id}" ${n.id===st.outputNode?"selected":""}>${esc(n.name)}</option>`).join("")}</select>
   <div class="row"><div><label>Maks. członków rady (głosujących)</label><input id="s_mv" type="number" min="1" max="7" value="${st.maxVoters}"></div><div><label>Pamiętaj zadań</label><input id="s_keep" type="number" value="${st.keepJobs}"></div></div>
   <label class="check"><input type="checkbox" id="s_em" ${st.emergencyTakeover?"checked":""}> Przejęcie awaryjne (gdy rada niedostępna, rolę przejmuje dowolne działające urządzenie)</label>

   <h3 style="margin-top:14px">Ciągłość pracy</h3>
   <div class="row"><div><label>Czekaj na mocniejsze urządzenia (sekundy), potem mniejszy model</label><input id="s_wait" type="number" min="1" value="${st.degradeWaitSec||60}"></div>
   <div><label>Kopie pliku modelu klastra (urządzenia)</label><input id="s_copies" type="number" min="1" value="${st.modelCopies||2}"></div></div>
   <label class="check"><input type="checkbox" id="s_em_on" ${(st.emergencyModel||{}).enabled?"checked":""}> Model awaryjny na każdym urządzeniu (gdy zostaną tylko słabe urządzenia)</label>
   <div class="row"><div><label>Nazwa modelu awaryjnego</label><input id="s_em_name" value="${esc((st.emergencyModel||{}).name||"")}"></div><div><label>Adres pobierania</label><input id="s_em_url" value="${esc((st.emergencyModel||{}).url||"")}"></div></div>
   <div class="row"><div><label>Pliki w „Wyniki”, o których rój nie wie (np. po zaniku prądu)</label><select id="s_orph">${[["adopt","pokaż w panelu jako „odnalezione”"],["delete","usuwaj automatycznie"],["keep","zostaw bez zmian"]].map(([v,t])=>`<option value="${v}" ${(st.orphanFiles||"adopt")===v?"selected":""}>${t}</option>`).join("")}</select></div></div>
   <p class="muted small">Po awarii sieci każda grupa urządzeń pracuje dalej osobno. Po powrocie sieci roje łączą się same: zadania, wyniki i pliki z obu stron zostają, a podwójnie policzone wyniki są usuwane z dysków.</p>
   <button class="b" id="s_save" style="margin-top:8px">Zapisz</button></div>
  <div class="card"><h3>Wygląd</h3>
   <p class="muted small">Własne tło jest zapisywane tylko w tej przeglądarce.</p>
   <label>Obraz tła</label><input type="file" id="bgFile" accept="image/*">
   <label>Przyciemnienie tła</label><input type="range" id="bgDark" min="0" max="0.9" step="0.05" value="${store.get("bgDark",0.3)}">
   <div class="row" style="margin-top:10px"><button class="b2" id="bgReset">Przywróć tło „Rój”</button></div>
   <h3 style="margin-top:16px">Klucz roju</h3><p class="muted small">Potrzebny do dołączania urządzeń i do logowania z innych urządzeń. Inne programy mogą używać roju przez API zgodne z OpenAI: adres <code>http://${esc(location.host)}/v1</code>, klucz API = klucz roju.</p>
   <pre id="keyBox">••••••••</pre><div class="row"><button class="b2" id="keyShow">Pokaż</button><button class="b2" id="logout">Wyloguj z tej przeglądarki</button></div>
   <h3 style="margin-top:16px">Stan techniczny</h3><div class="kv small"><span>Kadencja</span><span>${S.info.term}</span><span>Wersja stanu</span><span>${S.info.version}</span><span>Rola tego urządzenia</span><span>${S.info.role}</span><span>Rada</span><span>${(S.state.voters||[]).map(nodeName).map(esc).join(", ")}</span></div>
  </div></div>`;
  timingMenu(st);
  $("#s_save").onclick=async()=>{ if(await saveSettings(next=>Object.assign(next,{clusterName:$("#s_name").value,outputPolicy:$("#s_pol").value,outputNode:$("#s_onode").value,maxVoters:+$("#s_mv").value,keepJobs:+$("#s_keep").value,emergencyTakeover:$("#s_em").checked,degradeWaitSec:+$("#s_wait").value||60,modelCopies:+$("#s_copies").value||2,orphanFiles:$("#s_orph").value,emergencyModel:{enabled:$("#s_em_on").checked,name:$("#s_em_name").value.trim(),url:$("#s_em_url").value.trim()}}),st)){toast("Zapisano");vUstawienia();} };
  $("#bgFile").onchange=e=>{ const f=e.target.files[0]; if(!f) return; const rd=new FileReader(); rd.onload=()=>{ const img=new Image(); img.onload=()=>{ const cv=document.createElement("canvas"); const sc=Math.min(1,1920/img.width); cv.width=img.width*sc; cv.height=img.height*sc; cv.getContext("2d").drawImage(img,0,0,cv.width,cv.height); store.set("bgImage",cv.toDataURL("image/jpeg",0.82)); applyBg(); toast("Ustawiono tło"); }; img.src=rd.result; }; rd.readAsDataURL(f); };
  $("#bgDark").oninput=e=>{ store.set("bgDark",+e.target.value); applyBg(); };
  $("#bgReset").onclick=()=>{ store.set("bgImage",""); applyBg(); };
  $("#keyShow").onclick=()=>{ $("#keyBox").textContent=KEY; };
  $("#logout").onclick=()=>{ store.set("swarmKey",""); location.reload(); };
  drawModelDirs(); drawUpdates();
}



// ================= klaster modelu: jeden duży model na wielu urządzeniach =================
let MC={model:null, head:null, workers:null};
const mcUnloading=new Set();
function mcMemory(id,shares){
  const r=rep(id), model=r?.loadedModel||r?.loadingModel;
  const remote=(shares[id]||[]).filter(s=>s.head && s.head!==id);
  const parts=remote.map(s=>`<span class="small muted">${esc(s.model)} · ${esc(window.t("Zwolnij na urządzeniu głównym"))} → ${esc(nodeName(s.head))}</span>`);
  if(model) parts.unshift(`<span class="small" style="overflow-wrap:anywhere">${esc(model)}</span>
    <button type="button" class="b2 mcUnload" data-node="${esc(id)}" data-model="${esc(model)}" ${mcUnloading.has(id)?"disabled":""}>Zwolnij model z RAM</button>`);
  return parts.join("");
}
async function mcUnload(button){
  const {node:id,model}=button.dataset, r=rep(id);
  if(mcUnloading.has(id)||!alive(id)||!model||model!==(r?.loadedModel||r?.loadingModel)) return;
  if(!confirm(nodeName(id)+" · "+model+"\n"+(r.rpcUse?.length?window.t("Zwolnić model z RAM? Może to przerwać zadania i zwolni też części modelu na pomocnikach."):window.t("Zwolnić model z RAM? Może to przerwać zadania.")))) return;
  mcUnloading.add(id);
  button.disabled=true;
  try{
    await api(`/api/node/${encodeURIComponent(id)}/local/unload`,{json:{}});
    toast(window.t("Zwolniono")+" · "+nodeName(id));
    await refresh();
  }catch(e){ toast(e.message); }
  finally{
    mcUnloading.delete(id);
    button.disabled=false;
    if($("#mcBox")) drawModelCluster();
  }
}
let mcRequest=0;
async function drawModelCluster(background=false){
  const box=$("#mcBox"); if(!box) return;
  const cfg=S.state.settings.modelCluster||{};
  const local=[]; for(const n of nodes()){ const r=rep(n.id); if(r) for(const m of (r.models||[])) if(m.source==="local" && !local.includes(m.name)) local.push(m.name); }
  if(!MC.model) MC.model=cfg.model||local[0]||"";
  if(MC.force===undefined)MC.force=!!cfg.force&&cfg.enabled;
  if(MC.model && !local.includes(MC.model)) local.unshift(MC.model);
  if(MC.workers===null) MC.workers=(cfg.workers&&cfg.workers.length)?cfg.workers.slice():[];
  if(MC.head===null) MC.head=cfg.head||"";
  if(background && (box.mcPending || box.mcSaving || Date.now()-box.mcChecked<timingMs("plan",3000))) return;
  const request=++mcRequest;
  box.mcPending=true;
  if(!background && $("#mcStart")) $("#mcStart").disabled=true;
  let plan=null, error="";
  try{
    if(MC.model) plan=await api(`/api/cluster/plan?model=${encodeURIComponent(MC.model)}&force=${MC.force?1:0}&head=${encodeURIComponent(MC.head)}&workers=${encodeURIComponent(MC.workers.join(","))}`);
  }catch(e){error=e.message||"Nie udało się odświeżyć planu";}
  if(request!==mcRequest || box!==$("#mcBox")) return;
  box.mcPending=false;
  box.mcChecked=Date.now();
  if(error && background && box.querySelector("#mcModel")){
    const warning=box.querySelector("#mcWarning");
    if(warning) warning.textContent=error;
    if($("#mcStart")) $("#mcStart").disabled=true;
    box.mcChecked=0;
    return;
  }
  const running=!!cfg.enabled;
  const shares=modelShares();
  const helpers=nodes().filter(n=>{ const r=rep(n.id); return r && alive(n.id); });
  setHTML(box,`<div class="row"><h3 style="flex:3;margin:0">🐝 Klaster modelu – jeden duży model na wielu urządzeniach</h3>
    <div style="flex:0 0 auto"><button class="b2" onclick="addDevice()">📷 Dodaj pomocnika (kod QR)</button></div></div>
   <p class="muted small">Urządzenie główne ma plik modelu i prowadzi czat. Pomocnicy oddają RAM i moc (nie muszą mieć modelu). Podział uwzględnia wolną pamięć i szybkość. Przy dużych modelach na Androidzie pomocnicy odciążają telefon. Wszystkie urządzenia w tej samej sieci Wi‑Fi.</p>
   <div class="row"><div><label>Model</label><select id="mcModel">${local.map(m=>`<option ${m===MC.model?"selected":""}>${esc(m)}</option>`).join("")||'<option value="">— brak plików .gguf na urządzeniach —</option>'}</select></div>
   <div><label>Urządzenie główne</label><select id="mcHead"><option value="">automatycznie</option>${nodes().map(n=>`<option value="${n.id}" ${n.id===MC.head?"selected":""}>${esc(n.name)}</option>`).join("")}</select></div></div>
   <label style="margin-top:10px">Pomocnicy (puste = wszyscy dostępni)</label>
   <div class="row" style="flex-wrap:wrap;gap:6px">${helpers.map(n=>{ const r=rep(n.id); return `<div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;min-width:0"><label class="check" style="flex:0 0 auto;margin:2px 10px 2px 0"><input type="checkbox" class="mcW" value="${n.id}" ${MC.workers.includes(n.id)?"checked":""}> ${esc(n.name)} ${r.accepting===false?"("+esc(r.reason||"nie przyjmuje zadań")+")":r.rpc?"":'<span class="small muted">(nie udostępnia RAM)</span>'}</label>${mcMemory(n.id,shares)}</div>`; }).join("")}</div>
   <button class="b2" onclick="goTab('moc')">Moc obliczeniowa</button>
   <label class="check"><input id="mcForce" type="checkbox" ${MC.force?"checked":""} ${running?"disabled":""}> Wymuś ładowanie mimo małej ilości wolnej pamięci (do limitów urządzeń)</label>
   <div id="mcWarning" class="small" role="status">${esc(error)}</div>
   ${plan?(plan.devices&&plan.devices.length?`<table style="margin-top:8px"><tr><th>Urządzenie</th><th>Dostępne dla modelu</th><th>Szacowana szybkość</th><th>Część modelu</th></tr>${plan.devices.map(d=>`<tr><td>${d.head?"👑 ":""}${esc(d.name)}</td><td>${fmtB(d.mem)}</td><td>${(d.effectiveGBs??d.speed).toFixed(1)} GB/s${d.rttMs?" · "+d.rttMs.toFixed(1)+" ms":""}</td><td style="min-width:160px"><div class="bar"><i style="width:${(d.share*100).toFixed(0)}%"></i></div><span class="small">${(d.share*100).toFixed(0)}% · ${fmtB(d.bytes)}</span></td></tr>`).join("")}</table>`:"")+
     `<div class="banner ${plan.ok?"ok":"warn"}" style="font-weight:500;margin-top:10px"><div class="dot"></div><div>${plan.reuse ? `${esc(plan.model)} · ${plan.reuse==="loading"?"trwa wczytywanie":"model jest już w pamięci"} · bieżący podział na ${plan.devices.length} urz.` :plan.ok?`Model ${esc(plan.model)} (${fmtB(plan.modelSize)}) zmieści się na ${plan.devices.length} urządzeniach · pamięć ${fmtB(plan.need)} z ${fmtB(plan.total)} · szacunkowo ~${plan.estTokS.toFixed(1)} tok/s`:esc(plan.reason)}</div></div>`:""}
   <div class="row" style="margin-top:10px">${running?`<button class="b2 danger" id="mcStop" ${isCoordinator()?"":"disabled"}>⏹ Zatrzymaj klaster</button><span class="small" style="color:var(--ok)">● Aktywny klaster – ${esc(cfg.model)}</span>`:`<button class="b" id="mcStart" ${plan&&plan.ok?"":"disabled"}>▶ Uruchom klaster</button>`}</div>`);
  if($("#mcWarning").textContent!==error) $("#mcWarning").textContent=error;
  $("#mcForce").onchange=e=>{MC.force=e.target.checked;drawModelCluster()};
  if($("#mcStart")) $("#mcStart").disabled=!isCoordinator()||!plan?.ok || !!box.mcSaving;
  $("#mcModel").onchange=e=>{ MC.model=e.target.value; drawModelCluster(); };
  $("#mcHead").onchange=e=>{ MC.head=e.target.value; drawModelCluster(); };
  box.querySelectorAll(".mcUnload").forEach(b=>b.onclick=()=>mcUnload(b));
  box.querySelectorAll(".mcW").forEach(c=>c.onchange=()=>{ MC.workers=[...box.querySelectorAll(".mcW:checked")].map(x=>x.value); drawModelCluster(); });
  if($("#mcStart")) $("#mcStart").onclick=async()=>{
    const model=MC.model, head=MC.head, workers=MC.workers.slice();
    if(MC.force&&!confirm("Może dojść do spowolnienia lub zamknięcia aplikacji przez system. Wymusić próbę ładowania?"))return;
    box.mcSaving=true;
    $("#mcStart").disabled=true;
    if(await saveSettings(st=>{ st.modelCluster={enabled:true,model,head,workers,force:!!MC.force}; })){
      toast("Zapisano plan klastra. Zlecam wczytanie modelu…");
      fetch("/v1/chat/completions",{method:"POST",headers:{"Content-Type":"application/json","Authorization":"Bearer "+KEY,"X-Swarm-Warmup":"1"},body:JSON.stringify({model,messages:[{role:"user",content:"ok"}],max_tokens:1})}).then(r=>{if(!r.ok&&S.state.settings.modelCluster?.enabled)toast("Nie udało się wczytać modelu. Sprawdź Zadania.")}).catch(e=>toast(e.message));
    }
    box.mcSaving=false;
    if(box===$("#mcBox")){
      if($("#mcStart")) $("#mcStart").disabled=!plan?.ok;
      drawModelCluster();
    }
  };
  if($("#mcStop")) $("#mcStop").onclick=async()=>{ if(await saveSettings(st=>{ if(st.modelCluster?.model!==cfg.model)throw Error("Klaster zmienił się. Odśwież widok.");st.modelCluster={...st.modelCluster,enabled:false,force:false}; })){MC.force=false;drawModelCluster();toast("Wyłączono klaster. Bieżące rozmowy mogą dokończyć pracę.");} };
}

// ================= pula mocy =================
function poolText(){
  let mem=0, gf=0;
  for(const n of nodes()){ const r=rep(n.id); if(!r||!alive(n.id)) continue; if(r.rpc) mem+=(r.rpcMemMb||0)*1048576; if(r.bench) gf+=r.bench.gflops||0; }
  return `${fmtB(mem)} · ${gf.toFixed(0)}`;
}

// ================= website and AI routines =================
function vUslugi(){
  $("#main").innerHTML = bannerHTML()+`
  <div class="card" id="routBox"></div>`;
  drawRoutines();
}
function newId(){ const a=new Uint8Array(6); (crypto.getRandomValues?crypto.getRandomValues(a):a); return [...a].map(x=>x.toString(16).padStart(2,"0")).join(""); }
const settingsVersions=new WeakMap();
function isCoordinator(){return S?.info?.role==="leader"}
function changedFields(base,next,nested=false){
  const out={};
  for(const [k,v] of Object.entries(next)){
    if(v===undefined||JSON.stringify(base?.[k])===JSON.stringify(v))continue;
    out[k]=nested&&["limits","dirs","llama","web","timings","compute","modelCluster","emergencyModel"].includes(k)?changedFields(base?.[k],v):v;
  }
  return out;
}
async function saveSettings(fn,base=S.state.settings){
 try{
   if(!isCoordinator())throw Error("Zmień ustawienia na urządzeniu koordynatora");
   const st=JSON.parse(JSON.stringify(base));fn(st);
   const changes=changedFields(base,st,true);
   if(!Object.keys(changes).length)return true;
   const version=settingsVersions.get(base);
   if(!version)throw Error("Odśwież panel koordynatora");
   const result=await api("/api/settings",{method:"PATCH",json:{version,changes}});
   if(!result.ok)throw Error("Nie potwierdzono zapisu");
   await refresh();return true;
 }catch(e){toast(e.message);return false;}
}
function drawRoutines(){
  const box=$("#routBox"); if(!box) return;
  const rs=S.state.settings.routines||[];
  box.innerHTML=`<h3>Rutyny AI</h3><p class="muted small">Zaplanowane zapytania do roju (np. poranne podsumowanie). Wynik trafia do pliku w folderze Wyniki/Rutyny.</p>
   ${rs.map(r=>`<div class="ev"><div style="flex:1"><b>${esc(r.name)}</b> <span class="small muted">${r.everyMin?("co "+r.everyMin+" min"):("o "+esc(r.at)+(r.days?" (dni "+esc(r.days)+")":""))} · ${esc(r.model||"auto")} · ${r.enabled?"włączona":"wyłączona"} · ostatnio: ${fmtT((S.state.routineRun||{})[r.id])}</span></div>
     <button class="b2" onclick="routEdit('${r.id}')">Edytuj</button><button class="b2 danger" onclick="routDel('${r.id}')">✕</button></div>`).join("")||'<div class="muted small">Brak rutyn.</div>'}
   <button class="b" style="margin-top:8px" onclick="routEdit('')">+ Nowa rutyna</button><div id="routEd"></div>`;
}
function routEdit(id){
  const r=(S.state.settings.routines||[]).find(x=>x.id===id)||{id:"",name:"Poranne podsumowanie",enabled:true,at:"07:30",everyMin:0,days:"",model:"auto",prompt:"",saveTo:""};
  $("#routEd").innerHTML=`<label>Nazwa</label><input id="rtN" value="${esc(r.name)}">
   <div class="row"><div><label>Codziennie o (GG:MM)</label><input id="rtA" value="${esc(r.at)}"></div><div><label>albo co N minut (0 = wył.)</label><input id="rtE" type="number" value="${r.everyMin||0}"></div><div><label>Dni (1=pn … 7=nd, puste = codziennie)</label><input id="rtD" value="${esc(r.days||"")}"></div></div>
   <label>Model</label><select id="rtM"><option value="auto">auto</option><option value="swarm-chat">swarm-chat</option><option value="swarm-code">swarm-code</option>${allModels().map(m=>`<option ${m.name===r.model?"selected":""}>${esc(m.name)}</option>`).join("")}</select>
   <label>Polecenie</label><textarea id="rtP">${esc(r.prompt)}</textarea>
   <label>Zapisz wynik na</label><select id="rtS">${saveOptions(r.saveTo)}</select>
   <label class="check"><input type="checkbox" id="rtOn" ${r.enabled?"checked":""}> Włączona</label>
   <button class="b" id="rtSave">Zapisz rutynę</button>`;
  if(r.model) $("#rtM").value=r.model;
  $("#rtSave").onclick=async()=>{ const o={id:id||newId(),name:$("#rtN").value,at:$("#rtA").value.trim(),everyMin:+$("#rtE").value,days:$("#rtD").value.trim(),model:$("#rtM").value,prompt:$("#rtP").value,saveTo:$("#rtS").value,enabled:$("#rtOn").checked};
    if(await saveSettings(st=>{ st.routines=(st.routines||[]).filter(x=>x.id!==o.id).concat([o]); })){ drawRoutines(); toast("Zapisano rutynę"); } };
}
async function routDel(id){ if(!confirm("Usunąć rutynę?")) return; if(await saveSettings(st=>{ st.routines=(st.routines||[]).filter(x=>x.id!==id); })) drawRoutines(); }

// ================= narzędzia sieciowe =================
function drawNetTools(){
  const box=$("#netTools"); if(!box) return;
  const opts=nodes().map(n=>`<option value="${n.id}" ${n.id===S.self?"selected":""}>${esc(n.name)}</option>`).join("");
  box.innerHTML=`<h3>Narzędzia sieciowe</h3>
   <div class="row"><div><label>Uruchom z urządzenia</label><select id="ntFrom">${opts}</select></div></div>
   <div class="grid" style="margin-top:8px">
    <div><label>Wake on LAN – adres MAC</label><div class="row"><input id="ntMac" placeholder="AA:BB:CC:DD:EE:FF"><button class="b2" style="flex:0 0 auto" onclick="netTool('wol',{mac:$('#ntMac').value})">Obudź</button></div></div>
    <div><label for="ntPing">Ping – urządzenie roju</label><div class="row"><select id="ntPing"></select><button class="b2" id="ntPingGo" type="button" style="flex:0 0 auto">Ping</button></div></div>
    <div><label>DNS / Trasa / Skan portów – host</label><div class="row"><input id="ntHost" placeholder="192.168.1.4 lub nazwa"><button class="b2" style="flex:0 0 auto" onclick="netTool('dns',{name:$('#ntHost').value})">DNS</button><button class="b2" style="flex:0 0 auto" onclick="netTool('trace',{host:$('#ntHost').value})">Trasa</button></div></div>
    <div><label>Skan portów (od–do)</label><div class="row"><input id="ntP1" type="number" value="1"><input id="ntP2" type="number" value="1024"><button class="b2" style="flex:0 0 auto" onclick="netTool('ports',{host:$('#ntHost').value,from:+$('#ntP1').value,to:+$('#ntP2').value})">Skanuj</button></div></div>
    <div><label>Test prędkości Wi‑Fi do urządzenia</label><div class="row"><select id="ntTo">${nodes().map(n=>`<option value="${n.id}">${esc(n.name)}</option>`).join("")}</select><button class="b2" style="flex:0 0 auto" onclick="netTool('speed',{target:$('#ntTo').value,mb:20})">Testuj</button></div></div>
   </div><pre id="ntOut" class="hidden"></pre>`;
  updatePingTargets();
  $("#ntPingGo").onclick=()=>{
    const host=pingHost(S.state.nodes[$("#ntPing").value]);
    if(host)netTool("ping",{host});
  };
}
function pingHost(n){
  if(!n?.http)return "";
  try{return new URL("http://"+n.http).hostname.replace(/^\[|\]$/g,"");}catch{return "";}
}
function updatePingTargets(){
  const target=$("#ntPing"),from=$("#ntFrom");if(!target||!from)return;
  const ns=nodes(),sig=JSON.stringify(ns.map(n=>[n.id,n.name,n.http,alive(n.id)]));
  if(sig===target.dataset.sig)return;
  target.dataset.sig=sig;
  const old=target.value,src=from.value||S.self;
  from.replaceChildren(...ns.filter(n=>alive(n.id)||n.id===S.self).map(n=>new Option(n.name,n.id)));
  from.value=Array.from(from.options).some(o=>o.value===src)?src:S.self;
  const choices=ns.filter(pingHost);
  target.replaceChildren(...choices.map(n=>new Option(n.name+" · "+pingHost(n)+(alive(n.id)?"":" · "+t("rozłączone")),n.id)));
  target.value=(choices.find(n=>n.id===old)||choices.find(n=>n.id!==from.value)||choices[0])?.id||"";
  $("#ntPingGo").disabled=!target.value;
}
async function netTool(t,body){
  const o=$("#ntOut"); o.classList.remove("hidden"); o.textContent="Wykonywanie…";
  try{ const r=await api(`/api/node/${$("#ntFrom").value}/local/tools/${t}`,{json:body}); o.textContent=r.text||JSON.stringify(r,null,1); }catch(e){ o.textContent="Błąd: "+e.message; }
}

// ================= API dla innych aplikacji =================
let apiKeyBase;
function vApi(){apiKeyBase=S.state.settings;
  const st=S.state.settings, host=location.host, ip=(S.state.nodes[S.self]||{}).http||host;
  const keys=st.apiKeys||[];
  $("#main").innerHTML = bannerHTML()+`<div class="grid">
  <div class="card"><h3>Podłączanie aplikacji AI</h3>
   <p class="small">Rój ma własne API. Aplikacja wysyła zapytanie do <b>dowolnego</b> urządzenia roju, a rój sam dobiera model i urządzenie – także dla bardzo dużych modeli (dzielonych między urządzenia).</p>
   <div class="kv small"><span>API zgodne z OpenAI</span><span><code>http://${esc(ip)}/v1</code></span>
   <span>API zgodne z Ollamą</span><span>${st.ollamaPort?`<code>http://${esc(ip.split(":")[0])}:${st.ollamaPort}</code>`:`<code>http://${esc(ip)}</code> (lub włącz osobny port poniżej)`}</span>
   <span>Klucz API</span><span>klucz aplikacji (poniżej) albo klucz roju</span></div>
   <h3 style="margin-top:12px">Wirtualne modele – rój dobiera właściwy</h3>
   <div class="kv small"><span><code>auto</code> / <code>swarm-chat</code></span><span>rozmowa – najlepszy dostępny model</span><span><code>swarm-code</code></span><span>kodowanie – modele do kodu (np. *coder*)</span><span><code>swarm-vision</code></span><span>obrazy na wejściu (modele VL)</span><span><code>swarm-embedding</code></span><span>wektory do wyszukiwania (RAG)</span></div>
   <h3 style="margin-top:12px">Inne rodzaje zadań</h3>
   <div class="kv small"><span>Obrazy</span><span><code>POST /v1/images/generations</code></span><span>Muzyka</span><span><code>POST /v1/music/generations</code> → <code>GET …/{id}</code></span><span>Wideo</span><span><code>POST /v1/videos</code> → <code>GET /v1/videos/{id}/content</code></span>
   <span>Mowa (TTS)</span><span><code>POST /v1/audio/speech</code></span><span>Transkrypcja</span><span><code>POST /v1/audio/transcriptions</code></span><span>Dowolne</span><span><code>POST /v1/swarm/tasks</code> {purpose|tool, params}</span><span>Co rój potrafi</span><span><code>GET /v1/swarm/capabilities</code></span></div>
   <p class="small muted">Obrazy, muzyka, wideo i mowa działają przez narzędzia z polem <code>purpose</code> (zakładka Narzędzia).</p></div>
  <div class="card"><h3>Klucze aplikacji</h3><p class="muted small">Każda aplikacja może mieć własny klucz – łatwo go odwołać.</p>
   ${keys.map((k,i)=>`<div class="ev"><div style="flex:1"><b>${esc(k.name)}</b><div class="small muted"><code>${esc(k.key)}</code> · ${fmtT(k.created)}</div>
     <label class="check small" style="margin:4px 0"><input type="checkbox" onchange="apiKeyPol(${i},'strict',this.checked)" ${k.strict?"checked":""}> tylko pełny model</label>
     <span class="small muted">czekaj</span> <input type="number" style="width:80px;padding:3px 6px" value="${k.waitSec||0}" onchange="apiKeyPol(${i},'waitSec',+this.value)"> <span class="small muted">s (0 = jak w ustawieniach)</span></div><button class="b2" onclick="navigator.clipboard&&navigator.clipboard.writeText('${esc(k.key)}').then(()=>toast('Skopiowano'))">Kopiuj</button><button class="b2 danger" onclick="apiKeyDel(${i})">✕</button></div>`).join("")||'<div class="muted small">Brak kluczy aplikacji.</div>'}
   <div class="row" style="margin-top:8px"><input id="akN" placeholder="nazwa aplikacji, np. Open WebUI"><button class="b" style="flex:0 0 auto" id="akAdd">+ Nowy klucz</button></div>
   <h3 style="margin-top:14px">Dostęp</h3>
   <label class="check"><input type="checkbox" id="apOpen" ${st.apiOpenLan?"checked":""}> Pozwól na API AI bez klucza z sieci domowej (dla aplikacji, które nie umieją wysłać klucza – np. część klientów Ollamy)</label>
   <label>Osobny port zgodny z Ollamą (0 = wyłączony; standardowo 11434 – jeśli na tym urządzeniu działa prawdziwa Ollama, użyj np. 11435)</label>
   <input id="apOl" type="number" value="${st.ollamaPort||0}">
   <button class="b" id="apSave" style="margin-top:8px">Zapisz</button></div>
  <div class="card"><h3>Przeznaczenie modeli</h3><p class="muted small">Rój rozpoznaje przeznaczenie po nazwie. Tu możesz je poprawić.</p><div id="mpBox"></div><button class="b" id="mpSave" style="margin-top:8px">Zapisz</button></div>
  <div class="card"><h3>Przykład (curl)</h3><pre>curl http://${esc(ip)}/v1/chat/completions \\
 -H "Authorization: Bearer KLUCZ" -H "Content-Type: application/json" \\
 -d '{"model":"swarm-code","messages":[{"role":"user","content":"Napisz funkcję sortującą w Pythonie"}],"stream":true}'

curl http://${esc(ip)}/v1/music/generations -H "Authorization: Bearer KLUCZ" \\
 -d '{"prompt":"spokojne lo-fi","duration":60}'</pre>
   <p class="small muted">Open WebUI, Continue, AnythingLLM, LibreChat i inne: wybierz „OpenAI-compatible”, adres <code>http://${esc(ip)}/v1</code> i klucz. Programy dla Ollamy: adres serwera Ollama = adres roju.</p></div>
  </div>`;
  const purposes=["chat","code","vision","embedding"];
  const mp=st.modelPurposes||{};
  $("#mpBox").innerHTML=`<table><tr><th>Model</th>${purposes.map(p=>`<th>${p}</th>`).join("")}</tr>${allModels().map(m=>{ const cur=mp[m.name]; return `<tr><td class="small">${esc(m.name)}</td>${purposes.map(p=>`<td><input type="checkbox" data-m="${esc(m.name)}" data-p="${p}" ${cur?(cur.includes(p)?"checked":""):""}></td>`).join("")}</tr>`; }).join("")}</table><div class="small muted">Puste wiersze = rozpoznawanie automatyczne.</div>`;
  $("#mpSave").onclick=()=>saveSettings(st=>{ const o={}; document.querySelectorAll("#mpBox input:checked").forEach(c=>{ (o[c.dataset.m]=o[c.dataset.m]||[]).push(c.dataset.p); }); st.modelPurposes=o; },st).then(ok=>{if(ok){vApi();toast("Zapisano")}});
  $("#akAdd").onclick=()=>{ const n=$("#akN").value.trim()||"Aplikacja"; const a=new Uint8Array(20); crypto.getRandomValues(a); const k="sk-swarm-"+[...a].map(x=>x.toString(16).padStart(2,"0")).join("");
    saveSettings(st=>{ st.apiKeys=(st.apiKeys||[]).concat([{name:n,key:k,created:new Date().toISOString()}]); }).then(ok=>ok&&vApi()); };
  $("#apSave").onclick=()=>saveSettings(st=>{ st.apiOpenLan=$("#apOpen").checked; st.ollamaPort=+$("#apOl").value; },st).then(ok=>{if(ok){vApi();toast("Zapisano")}});
}
async function apiKeyPol(i,k,v){ if(await saveSettings(st=>{ st.apiKeys[i][k]=v; },apiKeyBase)) toast("Zapisano");vApi(); }
async function apiKeyDel(i){ if(!confirm("Odwołać klucz? Aplikacja straci dostęp.")) return; if(await saveSettings(st=>{ st.apiKeys.splice(i,1); },apiKeyBase)) vApi(); }

// ================= skanowanie kodu QR =================
async function scanQR(onCode){
  if(window.SwarmApp && SwarmApp.scanQR){
    window.onNativeQR = code => { if((code||"").toLowerCase().startsWith("iamtheswarm://")) onCode(code); else toast("To nie jest kod roju I am THE SWARM"); };
    window.onNativeQRError = msg => toast("Skaner: "+msg, 6000);
    SwarmApp.scanQR(); return;
  }
  if(!("BarcodeDetector" in window) || !navigator.mediaDevices){
    toast("Ta przeglądarka nie skanuje kodów. Na telefonie zeskanuj kod zwykłym aparatem – otworzy się aplikacja. Na komputerze wklej kod dołączenia.", 7000); return;
  }
  let stream;
  try{ stream = await navigator.mediaDevices.getUserMedia({video:{facingMode:"environment"}}); }
  catch(e){ toast("Brak dostępu do aparatu: "+e.message, 6000); return; }
  modal(`<h3>Skanowanie kodu QR roju</h3><p class="muted small">Skieruj aparat na kod z panelu roju (Urządzenia → „+ Dodaj urządzenie”).</p>
   <video id="qrVid" autoplay playsinline muted style="width:100%;max-height:60vh;border-radius:10px;background:#000"></video>
   <div style="margin-top:10px"><button class="b2" id="qrStop">Anuluj</button></div>`);
  const v=$("#qrVid"); v.srcObject=stream;
  const det=new BarcodeDetector({formats:["qr_code"]});
  let done=false;
  const stop=()=>{ done=true; stream.getTracks().forEach(t=>t.stop()); closeModal(); };
  $("#qrStop").onclick=stop;
  const loop=async()=>{
    if(done) return;
    try{ const r=await det.detect(v); const hit=r.find(x=>(x.rawValue||"").toLowerCase().startsWith("iamtheswarm://")); if(hit){ stop(); onCode(hit.rawValue); return; } }catch(e){}
    setTimeout(loop, 250);
  };
  v.onloadedmetadata=()=>loop();
}
function parseJoinCode(code){
  try{ const q=code.slice(code.indexOf("?")+1); const p=new URLSearchParams(q); if(!code.toLowerCase().startsWith("iamtheswarm://")||!p.get("k")) return null; return {name:p.get("n")||"Rój", addrs:(p.get("a")||"").split(",").filter(Boolean), key:p.get("k")}; }catch(e){ return null; }
}

// ================= kreator pierwszego uruchomienia =================
let W = {step:0, code:"", forceCreate:false, det:null, bench:null, auto:null};
async function setupWizard(){
  $("#nav").innerHTML=""; HTML_SRC.delete($("#hdrSub")); $("#hdrSub").textContent="Pierwsze uruchomienie: "+(HELLO.name||"");
  const h=location.hash.match(/join=([^&]+)/); if(h){ try{ W.code=decodeURIComponent(h[1]); }catch(e){} }
  try{ W.det = await api("/api/setup/detect"); }catch(e){ W.det={defaults:{dirs:{},limits:{},llama:{}},hints:[]}; }
  const d=W.det.defaults;
  W.cfg = { name:HELLO.name, clusterName:"Mój rój", dirs:d.dirs, limits:Object.assign({role:"auto"},d.limits),
    llama:Object.assign({}, d.llama, {serverPath: W.det.llamaServer||d.llama.serverPath||"", rpcPath: W.det.rpcServer||d.llama.rpcPath||""}),
    externals: W.det.ollama ? [{name:"Ollama",url:W.det.ollamaUrl}] : [] };
  wizDraw();
  const poll=async()=>{ try{ W.auto=await api("/api/setup/auto"); if(W.step===0){ const b=$("#autoBox"); if(b) b.innerHTML=autoHTML(); bindAuto(); } }catch(e){} };
  poll(); setInterval(poll, 2000);
}
function decision(){
  if(W.code) return "join";
  if(W.forceCreate) return "create";
  if(W.auto && W.auto.decision==="join") return "needcode";
  if(!W.auto || W.auto.listening < 6) return "searching";
  return "create";
}
function autoHTML(){
  const dcs=decision(), jc=W.code?parseJoinCode(W.code):null;
  if(dcs==="join") return `<div class="banner ok" style="font-weight:500"><div class="dot"></div><div>Dołączysz do roju <b>„${esc(jc?jc.name:"?")}”</b> jako jego element. Rój sam zdecyduje, czy to urządzenie zostanie kiedyś koordynatorem.</div></div>
     <button class="b2" id="codeClear">Użyj innego kodu</button>`;
  if(dcs==="searching") return `<div class="banner warn" style="font-weight:500"><div class="dot"></div><div>Szukam roju w sieci Wi‑Fi…</div></div>`;
  if(dcs==="needcode"){ const c=W.auto.clusters[0];
    return `<div class="banner warn" style="font-weight:500"><div class="dot"></div><div>W sieci działa rój <b>„${esc(c.name)}”</b> (${c.nodes.map(esc).join(", ")}). To urządzenie dołączy do niego jako element – potrzebny jest kod roju.</div></div>
     <p class="small muted">Kod QR znajdziesz w panelu roju: Urządzenia → „+ Dodaj urządzenie”.</p>
     <div class="row"><button class="b" id="scanBtn">📷 Skanuj kod QR</button></div>
     <label>…albo wklej kod dołączenia</label><textarea id="codeIn" placeholder="iamtheswarm://join?…" style="min-height:56px"></textarea>
     <div class="small" style="margin-top:6px"><a href="#" id="forceCreate" style="color:var(--muted)">Mimo to załóż osobny rój</a></div>`; }
  return `<div class="banner ok" style="font-weight:500"><div class="dot"></div><div>Nie znaleziono roju w sieci – to urządzenie <b>założy nowy rój i zostanie koordynatorem</b>. Gdy dołączą kolejne, rola koordynatora sama przejdzie na najlepiej nadające się urządzenie.</div></div>
     <label>Nazwa roju</label><input id="w_cname" value="${esc(W.cfg.clusterName)}">
     <div class="small" style="margin-top:6px"><a href="#" id="haveCode" style="color:var(--muted)">Mam kod QR innego roju</a></div>`;
}
function bindAuto(){
  if($("#scanBtn")) $("#scanBtn").onclick=()=>scanQR(code=>{ W.code=code; W.forceCreate=false; wizDraw(); toast("Odczytano kod roju"); });
  if($("#codeIn")) $("#codeIn").oninput=e=>{ const v=e.target.value.trim(); if(parseJoinCode(v)){ W.code=v; wizDraw(); } };
  if($("#codeClear")) $("#codeClear").onclick=()=>{ W.code=""; wizDraw(); };
  if($("#forceCreate")) $("#forceCreate").onclick=e=>{ e.preventDefault(); W.forceCreate=true; wizDraw(); };
  if($("#haveCode")) $("#haveCode").onclick=e=>{ e.preventDefault(); W.forceCreate=false; W.auto={decision:"join",clusters:[{name:"z kodu",nodes:[]}],listening:99}; scanOrPaste(); };
  if($("#w_cname")) $("#w_cname").oninput=e=>{ W.cfg.clusterName=e.target.value; };
}
function scanOrPaste(){ const b=$("#autoBox"); if(b){ b.innerHTML=autoHTML(); bindAuto(); } }
const WSTEPS=["Start","Foldery","Zasoby","Silnik","Test"];
function wizDraw(){
  const c=W.cfg, s=W.step;
  let body="";
  if(s===0) body=`<h3>Witaj w I am THE SWARM</h3>
    <p class="muted">Ten program jest jednocześnie elementem roju (liczy) i koordynatorem (gdy trzeba, przejmuje dowodzenie). Rolę dobiera sam.</p>
    <label>Nazwa tego urządzenia</label><input id="w_name" value="${esc(c.name)}">
    <div class="small muted" style="margin-top:6px">${platIcon(HELLO.platform)} · ${esc(HELLO.arch)} · adres w sieci: ${esc(HELLO.http)}</div>
    <h3 style="margin-top:14px">Rój</h3><div id="autoBox">${autoHTML()}</div>`;
  if(s===1) body=`<h3>Gdzie zapisywać pliki</h3><p class="muted small">Foldery na tym urządzeniu.</p>
    <label>Modele (.gguf)</label><input id="w_dm" value="${esc(c.dirs.models)}">
    <label>Wyniki zadań (np. utwory z ACE-Step)</label><input id="w_do" value="${esc(c.dirs.outputs)}">
    <label>Pobrane i zapisane z czatu</label><input id="w_dd" value="${esc(c.dirs.downloads)}">
    <label>Pamięć podręczna</label><input id="w_dc" value="${esc(c.dirs.cache)}">`;
  if(s===2) body=`<h3>Ile zasobów oddać rojowi</h3>
    <label class="check"><input type="radio" name="lm" value="auto" ${c.limits.mode==="auto"?"checked":""}> <b>Automatycznie</b> (polecane) – mniej pracy przy słabej baterii, wysokiej temperaturze i gdy korzystasz z urządzenia</label>
    <label class="check"><input type="radio" name="lm" value="manual" ${c.limits.mode==="manual"?"checked":""}> Ręcznie – stałe wartości</label>
    <label class="check"><input type="radio" name="lm" value="force" ${c.limits.mode==="force"?"checked":""}> ⚠ Wymuś – dokładnie ustawione wartości, bez ograniczeń <span class="small muted" style="display:block">⚠ Tryb „Wymuś”: rój bierze dokładnie ustawioną liczbę wątków (także więcej niż rdzeni; 0 – wszystkie rdzenie) i pełny limit RAM – również pamięć, której używają inne programy – i nie zmniejsza pracy przy obciążeniu, oszczędzaniu baterii ani chłodzeniu. Urządzenie może zwalniać, a w skrajnych przypadkach system operacyjny może siłowo zamknąć procesy (aplikację roju, silnik modeli albo inne programy). Gdy system siłowo zamknie proces roju, urządzenie samo przechodzi na lżejsze ustawienia (wątki −1, RAM −1 GB na krok) – aż do wartości trybu automatycznego. Ustawione progi baterii i temperatury nadal działają.</span></label>
    <div class="row"><div><label>Maks. RAM dla roju (%)</label><input id="w_ram" type="number" value="${c.limits.maxRamPercent}"></div><div><label>Wątki (0 = auto)</label><input id="w_thr" type="number" value="${c.limits.maxThreads||0}"></div></div>
    <div class="row"><div><label>Min. bateria bez ładowarki (%)</label><input id="w_bat" type="number" value="${c.limits.minBattery}"></div><div><label>Maks. temperatura (°C)</label><input id="w_temp" type="number" value="${c.limits.maxTempC}"></div></div>
    <label class="check"><input type="checkbox" id="w_chg" ${c.limits.requireCharging?"checked":""}> Pracuj tylko podczas ładowania</label>
    <label>Rola w roju</label><select id="w_role">${roleOptions(c.limits.role)}</select>`;
  if(s===3) body=`<h3>Silnik modeli językowych</h3>
    ${(W.det.hints||[]).map(h=>`<div class="banner warn" style="font-weight:500"><div class="dot"></div>${esc(h)}</div>`).join("")}
    <label>Ścieżka llama-server ${W.det.llamaServer==="@wbudowany"?"(@wbudowany = silnik dołączony do aplikacji)":W.det.llamaServer?"(wykryto)":""}</label><input id="w_ls" value="${esc(c.llama.serverPath||W.det.llamaServer||"")}">
    <label>Kontekst (tokeny)</label><input id="w_ctx" type="number" min="0" max="2147483647" step="1" value="${c.llama.ctxSize||16384}">
    <label class="check"><input type="checkbox" id="w_share" ${c.llama.shareRam?"checked":""}> Udostępniaj RAM do dzielenia dużych modeli (rpc-server)</label>
    <label>Ścieżka rpc-server ${W.det.rpcServer==="@wbudowany"?"(wbudowany w aplikację)":W.det.rpcServer?"(wykryto)":""}</label><input id="w_rp" value="${esc(c.llama.rpcPath||W.det.rpcServer||"")}">
    <label>Zewnętrzne serwery (jeden na linię: nazwa = adres)</label><textarea id="w_ext">${esc(c.externals.map(x=>x.name+" = "+x.url).join("\n"))}</textarea>`;
  if(s===4) body=`<h3>Test wydajności i dobór modelu</h3><p class="muted small">Krótki test (ok. 5 s): rój wie, ile pracy dawać temu urządzeniu, a Ty – jaki model tu pobrać.</p>
    <div id="w_bench" class="card" style="background:var(--panel2)">${W.bench?benchTxt(W.bench):"Jeszcze nie wykonano."}</div>
    <div class="row" style="margin-top:10px"><button class="b2" id="w_runb">Uruchom test</button></div>`;
  const last = s===WSTEPS.length-1;
  $("#main").innerHTML=`<div class="card" style="max-width:760px;margin:20px auto">
   <div class="steps">${WSTEPS.map((x,i)=>`<span class="${i===s?"on":""}">${i+1}. ${x}</span>`).join("")}</div>
   ${body}
   <div class="row" style="margin-top:16px"><div>${s>0?`<button class="b2" id="w_back">← Wstecz</button>`:""}</div>
   <div style="text-align:right;display:flex;gap:8px;justify-content:flex-end;flex-wrap:wrap">
     ${s===0?`<button class="b2" id="w_next">Ustawienia zaawansowane →</button><button class="b" id="w_fin">Start</button>`:
       last?`<button class="b" id="w_fin">Zakończ</button>`:`<button class="b" id="w_next">Dalej →</button>`}</div></div></div>`;
  if($("#w_back")) $("#w_back").onclick=()=>{ wizSave(); W.step--; wizDraw(); };
  if($("#w_next")) $("#w_next").onclick=()=>{ if($("#w_ctx")&&!$("#w_ctx").reportValidity())return; wizSave(); W.step++; wizDraw(); };
  if($("#w_runb")) $("#w_runb").onclick=async()=>{ $("#w_runb").disabled=true; $("#w_bench").textContent="Test w toku…"; try{ W.bench=await api("/api/local/bench",{json:{}}); $("#w_bench").innerHTML=benchTxt(W.bench); }catch(e){ $("#w_bench").textContent=e.message; } $("#w_runb").disabled=false; };
  if($("#w_fin")) $("#w_fin").onclick=wizFinish;
  bindAuto();
}
const benchTxt=b=>`<b>${b.gflops.toFixed(1)} GFLOPS</b> · pamięć <b>${b.memGBs.toFixed(1)} GB/s</b> · wynik ${Math.round(b.score)}<br><span class="small">${esc(b.recText)}</span>`;
function roleOptions(sel){
  sel=sel||"auto";
  return [["auto","Automatycznie (polecane) – rój sam wybiera koordynatora"],["prefer","Preferuj to urządzenie jako koordynatora"],["agent","Tylko element – nigdy koordynator"]]
    .map(([v,l])=>`<option value="${v}" ${v===sel?"selected":""}>${l}</option>`).join("");
}
function wizSave(){
  const c=W.cfg, v=id=>{const e=$(id); return e?e.value:undefined;};
  if($("#w_name")) c.name=v("#w_name").trim();
  if($("#w_cname")) c.clusterName=v("#w_cname").trim();
  if($("#w_dm")) c.dirs={models:v("#w_dm"),outputs:v("#w_do"),downloads:v("#w_dd"),cache:v("#w_dc")};
  if($("#w_ram")){ const m=document.querySelector("input[name=lm]:checked"); c.limits=Object.assign({},c.limits,{mode:m?m.value:"auto",maxRamPercent:+v("#w_ram"),maxThreads:+v("#w_thr"),minBattery:+v("#w_bat"),maxTempC:+v("#w_temp"),requireCharging:$("#w_chg").checked,role:v("#w_role")}); }
  if($("#w_ls")){ c.llama=Object.assign({},c.llama,{serverPath:v("#w_ls").trim(),ctxSize:+v("#w_ctx"),shareRam:$("#w_share").checked,rpcPath:v("#w_rp").trim()});
    c.externals=v("#w_ext").split("\n").map(l=>l.split("=")).filter(p=>p.length>=2&&p[1].trim()).map(p=>({name:p[0].trim(),url:p.slice(1).join("=").trim()})); }
}
async function wizFinish(){
  if(!validRPCInput($("#w_rp")))return;
  if($("#w_ctx")&&!$("#w_ctx").reportValidity())return;
  wizSave(); const c=W.cfg, dcs=decision();
  if(dcs==="searching"){ toast("Chwila – jeszcze szukam roju w sieci…"); return; }
  if(dcs==="needcode"){ toast("W sieci jest rój – zeskanuj jego kod QR albo wklej kod dołączenia", 6000); return; }
  const btn=$("#w_fin"); btn.disabled=true; btn.textContent="Konfiguruję…";
  try{
    if(!W.bench){ try{ W.bench=await api("/api/local/bench",{json:{}}); }catch(e){} }
    if(dcs==="join"){ const jc=parseJoinCode(W.code); await api("/api/setup/join",{json:Object.assign({},c,{code:W.code})}); KEY=jc.key; }
    else { const r=await api("/api/setup/create",{json:c}); KEY=r.key; }
    store.set("swarmKey",KEY);
    toast(dcs==="join"?"Dołączono do roju!":"Rój utworzony – to urządzenie jest koordynatorem");
    setTimeout(()=>{ location.hash=""; location.reload(); }, 1300);
  }catch(e){ toast("Błąd: "+e.message, 7000); btn.disabled=false; btn.textContent="Start"; }
}

// otwarcie panelu z kodem (QR zeskanowany aparatem na urządzeniu, które już jest w roju)
window.addEventListener("hashchange", ()=>{ if(location.hash.includes("join=") && HELLO && !HELLO.setupDone) location.reload(); });

boot();
