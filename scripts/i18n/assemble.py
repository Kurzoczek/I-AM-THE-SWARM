# Składa tłumaczenia (tlumaczenia/<lang>/NN.txt: "idx<TAB>tekst") w core/web/i18n/<lang>.json i sprawdza {n}.
# Użycie: python3 scripts/i18n/assemble.py   (z katalogu głównego repozytorium)
import json, glob, os, re
HERE = os.path.dirname(os.path.abspath(__file__))
ROOT = os.path.dirname(os.path.dirname(HERE))
keys = json.load(open(os.path.join(HERE, 'keys.json')))
H = re.compile(r'\{\d+\}')
base = os.path.join(HERE, 'tlumaczenia')
for lang in sorted(os.listdir(base)):
    d = os.path.join(base, lang)
    if not os.path.isdir(d): continue
    out, bad = {}, []
    for f in sorted(glob.glob(d + '/*.txt')):
        for line in open(f, encoding='utf-8'):
            line = line.rstrip('\n')
            if '\t' not in line: continue
            i, t = line.split('\t', 1)
            if not i.strip().isdigit(): continue
            i = int(i); t = t.replace('\\n', '\n')
            if i >= len(keys): bad.append((i, 'poza zakresem')); continue
            k = keys[i]
            if sorted(H.findall(k)) != sorted(H.findall(t)): bad.append((i, k[:50], t[:50])); continue
            out[k] = t
    json.dump(out, open(os.path.join(ROOT, 'core/web/i18n', lang + '.json'), 'w'), ensure_ascii=False, indent=0, sort_keys=True)
    print(lang, len(out), '/', len(keys), 'błędy:', len(bad))
    for b in bad[:10]: print('  ', b)
