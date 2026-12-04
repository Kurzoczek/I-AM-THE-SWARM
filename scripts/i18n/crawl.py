# Przechodzi przez wszystkie zakładki w danym języku, zbiera teksty, które zostały po polsku.
import asyncio, sys, re, json
from playwright.async_api import async_playwright
LANG=sys.argv[1]; SHOT=len(sys.argv)>2
TABS="pulpit czat zadania pliki modele narzedzia uslugi urzadzenia siec api zdarzenia ustawienia pomoc samouczki informacje".split()
PL=re.compile(r'[ąćęłńóśźżĄĆĘŁŃÓŚŹŻ]|\b(nie|się|jest|lub|dla|przez|oraz|urządzeni\w*|Brak|brak|Zapisz|Usuń|Dodaj|Pobierz|Wczyt\w*|Zadani\w*|Model\w*|Ustawieni\w*)\b')
async def main():
    async with async_playwright() as p:
        b=await p.chromium.launch(); pg=await b.new_page(viewport={'width':1300,'height':900})
        await pg.goto('http://127.0.0.1:7802/pulpit'); await pg.evaluate(f"localStorage.setItem('swarm:lang','{LANG}')")
        left={}
        for t in TABS:
            await pg.goto('http://127.0.0.1:7802/'+t); await pg.wait_for_timeout(1800)
            await pg.evaluate("document.querySelectorAll('.card.sect.closed').forEach(c=>c.classList.remove('closed'));document.querySelectorAll('details').forEach(d=>d.open=true)")
            await pg.wait_for_timeout(300)
            txt=await pg.evaluate("""()=>{const out=[];const w=document.createTreeWalker(document.body,NodeFilter.SHOW_TEXT);let n;while(n=w.nextNode()){const p=n.parentElement;if(!p||p.closest('script,style,textarea,pre,code,[data-notr]'))continue;const v=n.nodeValue.trim();if(v&&p.offsetParent!==null)out.push(v)}
              document.querySelectorAll('[title],[placeholder]').forEach(e=>{for(const a of ['title','placeholder']){const v=e.getAttribute(a);if(v)out.push(v)}});return out}""")
            for v in txt:
                if PL.search(v): left.setdefault(v,t)
            if SHOT: await pg.screenshot(path=f'/tmp/shots/{LANG}-{t}.png')
        await b.close()
        json.dump(left,open(f'/tmp/i18n/left-{LANG}.json','w'),ensure_ascii=False,indent=0)
        print(len(left),'nieprzetłumaczonych')
        for k,v in list(left.items())[:80]: print(v,'|',k[:140])
asyncio.run(main())
