// Panel languages. Source texts are Polish; /i18n/<lang>.json maps "Polish text or pattern" → translation.
// A pattern has {0}, {1}… for variable parts ("Zadanie „{0}” zakończone na {1}"); variable parts that are
// themselves messages (e.g. a wrapped error) are translated too.
// The rendered page is translated in place (text nodes and title/placeholder/aria-label attributes), so
// texts coming from the core (events, errors, job notes) are translated the same way as the panel's own.
// Elements marked data-notr (chat messages, file names, logs, user input) are never touched.
(function(){
  const LANGS=[["pl","Polski"],["en","English"],["zh","中文"],["hi","हिन्दी"],["es","Español"],["fr","Français"],["uk","Українська"]];
  const SUPPORTED=LANGS.map(x=>x[0]);
  const norm=s=>{ s=String(s||"").toLowerCase().split(/[-_.@]/)[0]; if(s==="ua") s="uk"; return SUPPORTED.includes(s)?s:""; };
  let lang="pl", exact=new Map(), patterns=[], cache=new Map();

  // language: chosen in this browser → chosen on the device → system/browser language → English
  function pick(deviceLang){
    let saved=""; try{ saved=localStorage.getItem("swarm:lang")||""; }catch(e){}
    if(norm(saved)) return norm(saved);
    if(norm(deviceLang)) return norm(deviceLang);
    for(const l of (navigator.languages||[navigator.language])) if(norm(l)) return norm(l);
    return "en";
  }
  function compile(dict){
    exact=new Map(); patterns=[]; cache=new Map();
    const keys=Object.keys(dict).sort((a,b)=>b.length-a.length);
    for(const k of keys){
      const v=dict[k]; if(!v) continue;
      if(!/\{\d+\}/.test(k)){ exact.set(k,v); continue; }
      const parts=k.split(/\{\d+\}/), holes=[...k.matchAll(/\{(\d+)\}/g)].map(m=>+m[1]);
      let lit=""; for(const p of parts) if(p.length>lit.length) lit=p;
      const re=new RegExp("^"+parts.map(p=>p.replace(/[.*+?^${}()|[\]\\]/g,"\\$&")).join("([\\s\\S]*?)")+"$");
      patterns.push({re,lit,holes,out:v});
    }
  }
  function tr(s,depth){
    if(lang==="pl"||s==null) return s;
    s=String(s); depth=depth||0;
    if(depth>3||!/[^\s\d.,:;%()\-–+/×·•→←↑↓|]/.test(s)) return s;
    if(cache.has(s)) return cache.get(s);
    const core=s.trim(), i=s.indexOf(core), lead=s.slice(0,i), trail=s.slice(i+core.length);
    let res=s;
    if(exact.has(core)) res=lead+exact.get(core)+trail;
    else for(const p of patterns){
      if(p.lit&&!core.includes(p.lit)) continue;
      const m=p.re.exec(core); if(!m) continue;
      const vals={}; p.holes.forEach((n,j)=>vals[n]=tr(m[j+1],depth+1));
      res=lead+p.out.replace(/\{(\d+)\}/g,(_,n)=>vals[n]!=null?vals[n]:"")+trail; break;
    }
    if(res===s&&depth<3){
      // „▾ Nagłówek”, „• Pozycja (148 MB)”, „Tekst:” – symbol z przodu albo dopisek z tyłu nie przeszkadza
      const m=/^([^\p{L}\d„"(]+)([\s\S]*?)$/u.exec(core);
      if(m&&m[2]){ const x=tr(m[2],depth+1); if(x!==m[2]) res=lead+m[1]+x+trail; }
      if(res===s){ const m2=/^([\s\S]*?\S)(\s*[:.…;,·]|\s+\([^()]*\))$/u.exec(core);
        if(m2){ const x=tr(m2[1],depth+1); if(x!==m2[1]) res=lead+x+tr(m2[2],depth+1)+trail; } }
    }
    if(s.length<3000) cache.set(s,res);
    return res;
  }
  // tr with explicit parts: t("Zapisano {0} plików", n)
  function t(s,...args){ const out=tr(s); return args.length?out.replace(/\{(\d+)\}/g,(_,n)=>args[n]!=null?args[n]:""):out; }

  const SKIP="script,style,textarea,pre,code,[data-notr],[contenteditable]";
  const ATTRS=["title","placeholder","aria-label","data-tip"];
  function trNode(n){
    if(n.nodeType===3){
      const p=n.parentElement; if(!p||p.closest(SKIP)) return;
      const v=n.nodeValue; if(!v||!v.trim()) return;
      if(n.__trOut===v) return; // already translated
      const out=tr(v); if(out!==v){ n.__trOut=out; n.nodeValue=out; }
      return;
    }
    if(n.nodeType!==1) return;
    if(n.matches("textarea,input")&&!n.closest("[data-notr]")) for(const a of ATTRS){ const v=n.getAttribute(a); if(v){ const o=tr(v); if(o!==v) n.setAttribute(a,o); } }
    if(n.closest(SKIP)) return;
    for(const a of ATTRS){ const v=n.getAttribute(a); if(v){ const o=tr(v); if(o!==v) n.setAttribute(a,o); } }
    if(n.tagName==="INPUT"&&(n.type==="button"||n.type==="submit")&&n.value){ const o=tr(n.value); if(o!==n.value) n.value=o; }
    if(n.tagName==="OPTION"||n.tagName==="OPTGROUP"){ if(n.label&&n.tagName==="OPTGROUP") n.label=tr(n.label); }
    const w=document.createTreeWalker(n,NodeFilter.SHOW_TEXT|NodeFilter.SHOW_ELEMENT,{acceptNode:x=>{ if(x.nodeType===1&&x.matches(SKIP)){ if(x.matches("textarea")&&!x.closest("[data-notr]")) for(const a of ATTRS){ const v=x.getAttribute(a); if(v){ const o=tr(v); if(o!==v) x.setAttribute(a,o); } } return NodeFilter.FILTER_REJECT; } return NodeFilter.FILTER_ACCEPT; }});
    let x; while((x=w.nextNode())){
      if(x.nodeType===3) trNode(x);
      else if(!x.matches("textarea")||!x.closest("[data-notr]")) for(const a of ATTRS){ const v=x.getAttribute(a); if(v){ const o=tr(v); if(o!==v) x.setAttribute(a,o); } }
    }
  }
  let observer=null;
  function watch(){
    if(observer) observer.disconnect();
    if(lang==="pl") return;
    trNode(document.body); document.title=tr(document.title);
    observer=new MutationObserver(ms=>{
      for(const m of ms){
        if(m.type==="characterData") trNode(m.target);
        else if(m.type==="attributes") trNode(m.target);
        else m.addedNodes.forEach(trNode);
      }
    });
    observer.observe(document.body,{childList:true,subtree:true,characterData:true,attributes:true,attributeFilter:ATTRS});
  }
  // browser dialogs and the confirm/prompt texts
  const _c=window.confirm.bind(window), _a=window.alert.bind(window), _p=window.prompt.bind(window);
  window.confirm=m=>_c(tr(m)); window.alert=m=>_a(tr(m)); window.prompt=(m,d)=>_p(tr(m),d);

  async function load(deviceLang){
    lang=pick(deviceLang);
    document.documentElement.lang=lang;
    if(lang!=="pl"){
      try{ const r=await fetch("/i18n/"+lang+".json",{cache:"no-cache"}); compile(r.ok?await r.json():{}); }catch(e){ compile({}); }
    }
    watch();
    return lang;
  }
  function set(l){ try{ if(l) localStorage.setItem("swarm:lang",l); else localStorage.removeItem("swarm:lang"); }catch(e){} location.reload(); }
  window.I18N={load,set,tr,t,LANGS,get lang(){ return lang; },saved(){ try{ return localStorage.getItem("swarm:lang")||""; }catch(e){ return ""; } }};
  window.t=t;
})();
