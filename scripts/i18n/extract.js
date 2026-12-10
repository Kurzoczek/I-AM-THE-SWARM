// Wyciąga teksty z kodu panelu: literały i szablony (z {0},{1} w miejsce wyrażeń), dzielone na znacznikach HTML.
const acorn=require('acorn'), walk=require('acorn-walk'), fs=require('fs');
const out=new Map();
const PL=/[ąćęłńóśźżĄĆĘŁŃÓŚŹŻ]|\b(i|w|z|na|do|nie|się|jest|lub|oraz|dla|po|od|przez|jak|że|to|aby|już|tylko|bez|Zapisz|Anuluj|Zamknij|Usuń|Dodaj|Brak|Urządzeni|Model|Zadani|Plik|Usług|Ustawie|Pomoc|Czat|Pulpit|Sieć|Narzędzi|Zdarzeni|Wersj|Klaster|Rój|roju|Tak|Nie)\b/;
function add(s,src){
  s=s.replace(/\s+/g,' ').trim();
  if(s.length<2||!/[A-Za-zĄĆĘŁŃÓŚŹŻąćęłńóśźż]{2}/.test(s)) return;
  const EN=/\b(the|and|of|is|for|with|this|that|you|your|are|from|not|or)\b/i;
  const PLEND=/[a-ząćęłńóśźż]{2,}(ych|ami|ach|anie|enie|ości|ów|ego|emu|nych|owe|owy|owa|owe|ne|ny|na|nie|ki|ka|ko|ia|ie|ują|ać|eć|ić|yć)\b/;
  if(!PL.test(s)&&!/^[A-ZŁŚŻ][a-ząćęłńóśźż]{3,}$/.test(s)&&!(/ /.test(s)&&PLEND.test(s)&&!EN.test(s))&&!(/^[a-ząćęłńóśźż]{5,}$/.test(s)&&PLEND.test(s))) return;
  if(/^[\w.#\-\[\]=:"' ]+$/.test(s)&&!/ /.test(s)) { if(!/[ąćęłńóśźżĄĆĘŁŃÓŚŹŻ]/.test(s) && !/^[A-ZŁŚŻ][a-ząćęłńóśźż]+$/.test(s) && !/^[a-z]{5,}(ych|ami|ach|anie|enie|ości|ego|emu|nych|owe|owy|owa|cznie|nie|ane|one)$/.test(s)) return; }
  if(/^(function|const|let|var|return|if)\b|=>|[{};]\s*$|\(\)\s*\{|document\.|\$\(/.test(s)) return;
  if(!out.has(s)) out.set(s,src);
}
function splitHTML(t,src){
  // usuwa znaczniki i atrybuty, ale wyciąga title/placeholder/aria-label/alt/value tekstowe
  for(const m of t.matchAll(/\b(?:title|placeholder|aria-label|alt|data-tip)="([^"]*)"/g)) add(m[1],src);
  const noTags=t.replace(/<[^>]*>/g,'\u0000');
  for(const part of noTags.split('\u0000')) add(part.replace(/&nbsp;/g,' ').replace(/&amp;/g,'&').replace(/&lt;/g,'<').replace(/&gt;/g,'>').replace(/&quot;/g,'"'),src);
}
function run(code,file){
  let ast; try{ ast=acorn.parse(code,{ecmaVersion:'latest',sourceType:'script',locations:true,allowReturnOutsideFunction:true}); }catch(e){ console.error(file,e.message); return; }
  walk.full(ast,n=>{
    const src=file+':'+(n.loc&&n.loc.start.line);
    if(n.type==='Literal'&&typeof n.value==='string'){ if(/<[a-z]/i.test(n.value)) splitHTML(n.value,src); else add(n.value,src); }
    if(n.type==='BinaryExpression'&&n.operator==='+'&&!n.__seen){
      const parts=[]; const flat=e=>{ if(e.type==='BinaryExpression'&&e.operator==='+'){ e.__seen=true; flat(e.left); flat(e.right);} else parts.push(e); };
      flat(n); let s='',k=0,lit=false;
      for(const p of parts){ if(p.type==='Literal'&&typeof p.value==='string'){ s+=p.value; lit=true; } else if(p.type==='TemplateLiteral'&&p.expressions.length===0){ s+=p.quasis[0].value.cooked; lit=true; } else s+='{'+(k++)+'}'; }
      if(lit&&k>0) splitHTML(s,src);
    }
    if(n.type==='TemplateLiteral'){
      let s=''; n.quasis.forEach((q,i)=>{ s+=q.value.cooked; if(i<n.expressions.length) s+='{'+i+'}'; });
      // numerujemy wyrażenia w każdym kawałku od 0
      splitHTML(s,src);
      if(n.expressions.length) n.quasis.forEach(q=>splitHTML(q.value.cooked,src));
    }
  });
}
const path=require('path');
const indexPath=process.argv[2];
const html=fs.readFileSync(indexPath,'utf8');
for(const m of html.matchAll(/<script>([\s\S]*?)<\/script>/g)) run(m[1],'index.html');
// statyczny HTML poza skryptami
splitHTML(html.replace(/<script>[\s\S]*?<\/script>/g,'').replace(/<style>[\s\S]*?<\/style>/g,''),'index.html');
// główny skrypt panelu jest w osobnym pliku app.js (obok index.html)
const appJs=path.join(path.dirname(indexPath),'app.js');
if(fs.existsSync(appJs)) run(fs.readFileSync(appJs,'utf8'),'app.js');
run(fs.readFileSync(process.argv[3],'utf8'),'help.js');
// renumeracja {n} w obrębie każdego kawałka
const res={};
for(const [s,src] of out){ let k=0; const map={}; const r=s.replace(/\{(\d+)\}/g,(_,d)=>{ if(!(d in map)) map[d]=k++; return '{'+map[d]+'}'; }); if(r.replace(/\{\d+\}/g,'').trim().length<2) continue; res[r]=src; }
fs.writeFileSync(process.argv[4],JSON.stringify(res,null,1));
console.log(Object.keys(res).length,'tekstów; znaków:',Object.keys(res).join('').length);
