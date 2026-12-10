#!/usr/bin/env python3
# 50 failure scenarios against a 3-device swarm on one machine (SWARM_TEST=1).
import json, os, shutil, signal, subprocess, sys, threading, time, urllib.request, urllib.error, traceback, concurrent.futures as cf

BIN = sys.argv[1] if len(sys.argv) > 1 else '/tmp/swarm-sim'
ROOT = '/tmp/sim/run'
RESULTS = []

def http(port, method, path, body=None, key=None, raw=None, headers=None, timeout=60):
    h = {'Content-Type': 'application/json'}
    if key: h['Authorization'] = 'Bearer ' + key
    h.update(headers or {})
    data = raw if raw is not None else (json.dumps(body).encode() if body is not None else None)
    r = urllib.request.Request(f'http://127.0.0.1:{port}{path}', method=method, headers=h, data=data)
    try:
        with urllib.request.urlopen(r, timeout=timeout) as x:
            b = x.read().decode(errors='replace'); return x.status, b
    except urllib.error.HTTPError as e:
        return e.code, e.read().decode(errors='replace')
    except Exception as e:
        return -1, str(e)

def J(b):
    try: return json.loads(b)
    except Exception: return {}

class Node:
    def __init__(s, name, port):
        s.name, s.port, s.dir, s.proc = name, port, f'{ROOT}/{name}', None
    def start(s):
        os.makedirs(s.dir, exist_ok=True)
        env = dict(os.environ, SWARM_TEST='1')
        s.log = open(f'{s.dir}/out.log', 'a')
        s.proc = subprocess.Popen([BIN, '-data', s.dir, '-port', str(s.port), '-name', s.name, '-advertise', '127.0.0.1'],
                                  stdout=s.log, stderr=subprocess.STDOUT, env=env)
        for _ in range(80):
            if http(s.port, 'GET', '/api/hello', timeout=2)[0] == 200: return True
            time.sleep(0.25)
        return False
    def stop(s, kill=False):
        if s.proc and s.proc.poll() is None:
            s.proc.send_signal(signal.SIGKILL if kill else signal.SIGTERM)
            try: s.proc.wait(10)
            except Exception: s.proc.kill()
        # the engine is detached – kill engines started from this node's folders
        subprocess.run(['pkill', '-f', f'{s.dir}/models'], stderr=subprocess.DEVNULL)
    def alive(s):
        return s.proc and s.proc.poll() is None and http(s.port, 'GET', '/api/hello', timeout=3)[0] == 200
    def req(s, m, p, body=None, **kw):
        return http(s.port, m, p, body, key=KEY, **kw)
    def cfg(s):
        return J(s.req('GET', '/api/local/config')[1]).get('config', {})

def node_setup_cfg(n):
    st, b = http(n.port, 'GET', '/api/local/config')
    c = J(b).get('config', {})
    d = n.dir
    c['dirs'] = {'models': d + '/models', 'outputs': d + '/out', 'downloads': d + '/dl', 'cache': d + '/cache'}
    c['llama'] = dict(c.get('llama', {}), serverPath='/tmp/sim/llama.py', ctxSize=4096)
    c['tools'] = [{'name': 'sim', 'title': 'Sim', 'command': '/tmp/sim/tool.sh', 'args': ['{tryb}', '{out}'], 'outputGlob': '*',
                   'purpose': 'other', 'timeoutMin': 1, 'params': [{'name': 'tryb', 'type': 'text', 'default': 'ok'}]}]
    os.makedirs(d + '/models', exist_ok=True)
    with open(f'{d}/models/model-{n.name.lower()}.gguf', 'wb') as f: f.write(b'GGUF' + b'\0' * 2000)
    return c

KEY = ''
N = {}

def leader():
    st = J(N['A'].req('GET', '/api/state')[1]) or J(N['B'].req('GET', '/api/state')[1])
    return st.get('state', st).get('leader')

def state(n='A'):
    for x in [N[n]] + list(N.values()):
        if x.alive():
            st = J(x.req('GET', '/api/state')[1])
            return st.get('state', st)
    return {}

def wait(fn, t=30, step=0.5):
    end = time.time() + t
    while time.time() < end:
        try:
            v = fn()
            if v: return v
        except Exception: pass
        time.sleep(step)
    return None

def chat(n, model='auto', timeout=90, msg='Hej'):
    return N[n].req('POST', '/v1/chat/completions', {'model': model, 'messages': [{'role': 'user', 'content': msg}]}, timeout=timeout)

def job(n, mode='ok', title='sim'):
    st, b = N[n].req('POST', '/api/jobs', {'kind': 'tool', 'tool': 'sim', 'title': title, 'params': {'tryb': mode}})
    return J(b).get('id', ''), st, b

def job_state(jid):
    return state().get('jobs', {}).get(jid, {})

def wait_job(jid, t=60, final=('done', 'failed', 'cancelled')):
    return wait(lambda: job_state(jid).get('status') in final and job_state(jid), t)

def setmode(m):
    open('/tmp/sim/mode', 'w').write(m)

def scenario(title):
    def deco(fn):
        fn.title = title; SCEN.append(fn); return fn
    return deco
SCEN = []

def health():
    bad = [x.name for x in N.values() if x.proc and not x.alive()]
    pan = []
    for x in N.values():
        p = f'{x.dir}/out.log'
        if os.path.exists(p) and 'panic:' in open(p, errors='replace').read(): pan.append(x.name)
    return bad, pan

# ---------------------------------------------------------------- setup
def boot():
    global KEY
    setmode('normal'); subprocess.run(['pkill', '-f', '/tmp/sim/llama.py'], stderr=subprocess.DEVNULL)
    shutil.rmtree(ROOT, ignore_errors=True); os.makedirs(ROOT)
    cfgs = {}
    for i, nm in enumerate('ABC'):
        N[nm] = Node(nm, 7960 + i * 5); assert N[nm].start(), nm + ' did not start'
        cfgs[nm] = node_setup_cfg(N[nm]); http(N[nm].port, 'PUT', '/api/local/config', cfgs[nm])
    st, b = http(N['A'].port, 'POST', '/api/setup/create', dict(cfgs['A'], clusterName='SIM')); KEY = J(b)['key']
    time.sleep(3)
    code = J(N['A'].req('GET', '/api/join-info')[1])['code']
    for nm in 'BC':
        st, b = http(N[nm].port, 'POST', '/api/setup/join', dict(cfgs[nm], code=code, name=nm))
        assert st == 200, b
    assert wait(lambda: len([x for x in state().get('nodes', {}).values()]) == 3, 40), 'nodes did not join'
    time.sleep(5)

# ---------------------------------------------------------------- scenarios
@scenario('Czat w normalnych warunkach')
def s01():
    st, b = chat('A'); return st == 200 and 'Odpowiedz' in b, b[:120]

@scenario('Silnik pada w trakcie odpowiedzi (crash)')
def s02():
    setmode('crash'); st, b = chat('A', timeout=120); setmode('normal')
    return st in (200, 500, 502, 503) and N['A'].alive(), f'{st} {b[:150]}'

@scenario('Silnik zwraca HTTP 500')
def s03():
    setmode('http500'); st, b = chat('B', timeout=120); setmode('normal')
    return st != -1 and N['B'].alive(), f'{st} {b[:150]}'

@scenario('Silnik zwraca śmieci zamiast strumienia')
def s04():
    setmode('garbage'); st, b = chat('A', timeout=90); setmode('normal')
    return st != -1, f'{st} {b[:120]}'

@scenario('Silnik wysyła 20 MB w jednym wierszu')
def s05():
    setmode('hugeline'); st, b = chat('A', timeout=120); setmode('normal')
    return st != -1 and N['A'].alive(), f'{st} {b[:150]}'

@scenario('Silnik nie startuje (nieznana architektura)')
def s06():
    for x in N.values(): x.req('POST', '/api/local/unload', {})
    setmode('exit'); st, b = chat('C', timeout=120); setmode('normal')
    return st != 200 and 'architektur' in b, f'{st} {b[:200]}'

@scenario('Nieznany model w zapytaniu')
def s07():
    st, b = chat('A', model='nie-ma-takiego-modelu', timeout=60)
    return st in (200, 400, 404, 503) and N['A'].alive(), f'{st} {b[:150]}'

@scenario('Pusta lista wiadomości w czacie')
def s08():
    st, b = N['A'].req('POST', '/v1/chat/completions', {'model': 'auto', 'messages': []}, timeout=60)
    return st != -1 and N['A'].alive(), f'{st} {b[:120]}'

@scenario('Uszkodzony JSON do wszystkich tras POST')
def s09():
    bad = []
    for p in ['/api/jobs', '/api/users', '/api/settings', '/api/local/config', '/api/login', '/v1/chat/completions', '/api/updates',
              '/api/models/delete', '/api/local/download', '/api/local/rag', '/api/wake', '/api/local/downloads/keep', '/api/local/models/pick']:
        st, b = N['A'].req('POST', p, raw=b'{"a": [1, 2, ', timeout=20)
        if st == -1 or st >= 500 and st != 503: bad.append(f'{p}:{st}')
    return not bad and N['A'].alive(), ', '.join(bad) or 'wszystkie 4xx'

@scenario('Bardzo duże zapytanie (20 MB) z kluczem')
def s10():
    big = json.dumps({'model': 'auto', 'messages': [{'role': 'user', 'content': 'x' * (20 << 20)}]}).encode()
    st, b = N['A'].req('POST', '/v1/chat/completions', raw=big, timeout=120)
    return st != -1 and N['A'].alive(), f'{st} {b[:100]}'

@scenario('50 równoczesnych pytań do czatu')
def s11():
    with cf.ThreadPoolExecutor(50) as ex:
        res = list(ex.map(lambda i: chat('ABC'[i % 3], timeout=180)[0], range(50)))
    ok = sum(1 for r in res if r == 200)
    return ok >= 45 and all(x.alive() for x in N.values()), f'{ok}/50 odpowiedzi'

@scenario('Narzędzie kończy się poprawnie')
def s12():
    jid, st, b = job('A', 'ok'); j = wait_job(jid, 60)
    return bool(j) and j.get('status') == 'done', f"{(j or {}).get('status')} {(j or {}).get('error','')[:80]}"

@scenario('Narzędzie kończy się kodem błędu')
def s13():
    jid, _, _ = job('A', 'fail'); j = wait_job(jid, 90)
    return bool(j) and j.get('status') == 'failed' and 'źle' in (j.get('error', '') + j.get('log', '')), f"{(j or {}).get('status')} {(j or {}).get('error','')[:100]}"

@scenario('Narzędzie przekracza limit czasu (1 min)')
def s14():
    jid, _, _ = job('B', 'slow'); j = wait_job(jid, 200)
    return bool(j) and j.get('status') in ('failed', 'done', 'cancelled'), f"{(j or {}).get('status')} {(j or {}).get('error','')[:100]}"

@scenario('Narzędzie wypisuje 30 MB tekstu')
def s15():
    jid, _, _ = job('A', 'spam'); j = wait_job(jid, 120)
    rss = int(open(f'/proc/{N["A"].proc.pid}/status').read().split('VmRSS:')[1].split()[0]) // 1024 if N['A'].alive() else -1
    return bool(j) and rss < 400, f"{(j or {}).get('status')}, pamięć rdzenia {rss} MB"

@scenario('Narzędzie zapisuje plik z nietypową nazwą (polskie znaki, nawiasy)')
def s16():
    jid, _, _ = job('A', 'weird'); j = wait_job(jid, 60)
    fs = [f for f in state().get('files', {}).values() if 'gęślą' in f.get('name', '')]
    return bool(j) and j.get('status') == 'done' and bool(fs), f"{(j or {}).get('status')} plików: {len(fs)}"

@scenario('Narzędzie tworzy 300 plików wynikowych')
def s17():
    jid, _, _ = job('C', 'many'); j = wait_job(jid, 120)
    return bool(j) and j.get('status') == 'done' and N['C'].alive(), f"{(j or {}).get('status')} plików {len((j or {}).get('files') or [])}"

@scenario('Anulowanie trwającego zadania zatrzymuje program')
def s18():
    jid, _, _ = job('A', 'slow'); wait(lambda: job_state(jid).get('status') == 'running', 30)
    time.sleep(3); N['A'].req('POST', f'/api/jobs/{jid}/cancel', {})
    j = wait_job(jid, 30); time.sleep(3)
    still = subprocess.run(['pgrep', '-f', 'tool.sh slow'], capture_output=True).stdout.strip()
    return bool(j) and j.get('status') == 'cancelled' and not still, f"{(j or {}).get('status')} proces został: {bool(still)}"

@scenario('Brak programu narzędzia na dysku')
def s19():
    c = N['C'].cfg(); c['tools'] = [dict(c['tools'][0], command='/nie/ma/programu')]
    N['C'].req('PUT', '/api/local/config', c); time.sleep(4)
    jid, _, _ = job('A', 'ok', 'brak programu'); j = wait_job(jid, 60, final=('done', 'failed', 'cancelled', 'paused'))
    c['tools'] = [dict(c['tools'][0], command='/tmp/sim/tool.sh')]; N['C'].req('PUT', '/api/local/config', c)
    return bool(j), f"{(j or {}).get('status')} na {(j or {}).get('node','')[:6]} {(j or {}).get('error','')[:80]}"

@scenario('Wyłączenie urządzenia w trakcie zadania (przeniesienie)')
def s20():
    lid = leader(); L = [x for x in N.values() if J(x.req('GET', '/api/hello')[1]).get('self') == lid][0]
    c = L.cfg(); good = c['tools'][0]['command']
    c['tools'] = [dict(c['tools'][0], command='/nie/ma')]; L.req('PUT', '/api/local/config', c); time.sleep(4)
    jid, _, _ = job(L.name, 'slow', 'przeniesienie')
    j = wait(lambda: job_state(jid).get('status') == 'running' and job_state(jid), 40)
    nid = (j or {}).get('node'); victim = [x for x in N.values() if J(x.req('GET', '/api/hello')[1]).get('self') == nid]
    if not victim:
        return False, f'zadanie nie ruszyło: {job_state(jid).get("status")} {job_state(jid).get("note","")[:80]}'
    v = victim[0]; v.stop(kill=True)
    moved = wait(lambda: job_state(jid).get('node') not in ('', nid) and job_state(jid).get('status') == 'running', 150)
    note = f'z {v.name} na {[x.name for x in N.values() if J(x.req("GET","/api/hello")[1]).get("self") == job_state(jid).get("node")]}'
    v.start(); L.req('POST', f'/api/jobs/{jid}/cancel', {})
    c['tools'] = [dict(c['tools'][0], command=good)]; L.req('PUT', '/api/local/config', c)
    return bool(moved), f'przeniesione: {bool(moved)} {note}'

@scenario('Awaria koordynatora – wybór nowego')
def s21():
    lid = leader(); old = [x for x in N.values() if J(x.req('GET', '/api/hello')[1]).get('self') == lid][0]
    old.stop(kill=True)
    other = [x for x in N.values() if x is not old][0]
    new = wait(lambda: (lambda st: st.get('leader') not in ('', lid) and st.get('leader'))(J(other.req('GET', '/api/state')[1]).get('state', {})), 60)
    st, b = http(other.port, 'POST', '/v1/chat/completions', {'model': 'auto', 'messages': [{'role': 'user', 'content': 'x'}]}, key=KEY, timeout=120)
    old.start(); back = wait(lambda: old.alive() and len(state().get('nodes', {})) == 3, 60)
    return bool(new) and st == 200 and bool(back), f'nowy koordynator: {bool(new)}, czat {st}, stary wrócił: {bool(back)}'

@scenario('Odcięcie sieci jednego urządzenia i powrót')
def s22():
    http(N['C'].port, 'GET', '/api/local/test-isolate?on=1')
    time.sleep(20)
    st, b = chat('A', timeout=120)
    http(N['C'].port, 'GET', '/api/local/test-isolate?on=0')
    ok2 = wait(lambda: chat('C', timeout=60)[0] == 200, 90)
    return st == 200 and bool(ok2), f'czat podczas odcięcia {st}, C po powrocie: {bool(ok2)}'

@scenario('Odcięcie koordynatora (podział sieci) – bez dwóch koordynatorów')
def s23():
    lid = leader(); L = [x for x in N.values() if J(x.req('GET', '/api/hello')[1]).get('self') == lid][0]
    http(L.port, 'GET', '/api/local/test-isolate?on=1'); time.sleep(25)
    others = [x for x in N.values() if x is not L]
    leaders = {J(x.req('GET', '/api/state')[1]).get('state', {}).get('leader') for x in others}
    http(L.port, 'GET', '/api/local/test-isolate?on=0')
    agree = wait(lambda: len({J(x.req('GET', '/api/state')[1]).get('state', {}).get('leader') for x in N.values()}) == 1, 60)
    return len(leaders) == 1 and lid not in leaders and bool(agree), f'pozostali wybrali: {len(leaders)} koordynatora, po powrocie zgodni: {bool(agree)}'

@scenario('Restart wszystkich urządzeń – stan zachowany')
def s24():
    before = len(state().get('jobs', {}))
    for x in N.values(): x.stop()
    for x in N.values(): x.start()
    ok = wait(lambda: len(state().get('nodes', {})) == 3 and state().get('leader'), 60)
    after = len(state().get('jobs', {}))
    st, _ = chat('B', timeout=120)
    return bool(ok) and after >= before - 1 and st == 200, f'zadania przed {before} po {after}, czat {st}'

@scenario('Twarde zabicie urządzenia (SIGKILL) i ponowny start')
def s25():
    N['B'].stop(kill=True); ok = N['B'].start()
    back = wait(lambda: chat('B', timeout=60)[0] == 200, 90)
    return ok and bool(back), f'wróciło: {bool(back)}'

@scenario('Uszkodzony plik konfiguracji przy starcie')
def s26():
    x = N['C']; x.stop(); p = f'{x.dir}/config.json'
    if not os.path.exists(p): return False, 'brak config.json'
    keep = open(p).read(); open(p, 'w').write('{"name": "C", "clusterKey": ')
    ok = x.start(); hello = J(http(x.port, 'GET', '/api/hello')[1]) if ok else {}
    x.stop(); open(p, 'w').write(keep); x.start()
    return ok, f"start: {ok}, setupDone po awarii: {hello.get('setupDone')}"

@scenario('Uszkodzony plik stanu roju przy starcie')
def s27():
    x = N['C']; x.stop()
    files = [os.path.join(dp, f) for dp, _, fs in os.walk(x.dir) for f in fs if f.endswith('.json') and ('state' in f or 'raft' in f or 'log' in f)]
    saved = {f: open(f, 'rb').read() for f in files}
    for f in files: open(f, 'wb').write(b'\x00garbage{')
    ok = x.start(); back = wait(lambda: x.alive() and len(J(x.req('GET', '/api/state')[1]).get('state', {}).get('nodes', {})) == 3, 60) if ok else None
    if not back:
        x.stop(); [open(f, 'wb').write(b) for f, b in saved.items()]; x.start()
    return ok and bool(back), f"pliki: {[os.path.basename(f) for f in files]}, wrócił do roju: {bool(back)}"

@scenario('Uszkodzona lista pobrań (downloads.json)')
def s28():
    x = N['B']; x.stop(); p = f'{x.dir}/cache/downloads.json'; os.makedirs(os.path.dirname(p), exist_ok=True)
    open(p, 'w').write('[[[{{{'); ok = x.start()
    st, b = x.req('GET', '/api/local/downloads')
    return ok and st == 200, f'{st} {b[:60]}'

@scenario('Port panelu zajęty przy starcie')
def s29():
    import socket
    s = socket.socket(); s.bind(('0.0.0.0', 7999 - 10)); s.listen(1)
    d = f'{ROOT}/portbusy'; os.makedirs(d, exist_ok=True)
    p = subprocess.run([BIN, '-data', d, '-port', str(7989), '-name', 'X'], capture_output=True, text=True, timeout=30, env=dict(os.environ, SWARM_TEST='1'))
    s.close()
    msg = (p.stdout + p.stderr).strip().splitlines()[-1:] if (p.stdout + p.stderr).strip() else []
    return p.returncode != 0 and msg, f'kod {p.returncode}: {msg}'

@scenario('Folder danych tylko do odczytu')
def s30():
    d = f'{ROOT}/ro'; os.makedirs(d, exist_ok=True); os.chmod(d, 0o555)
    try:
        p = subprocess.Popen(['su', 'nobody', '-s', '/bin/sh', '-c', f'{BIN} -data {d} -port 7987 -name RO'], stdout=subprocess.PIPE, stderr=subprocess.STDOUT, text=True)
        try: out = p.communicate(timeout=8)[0]; rc = p.returncode
        except subprocess.TimeoutExpired:
            p.kill(); out = p.communicate()[0]; rc = 'działa'
    finally: os.chmod(d, 0o755)
    return rc != -11, f'{rc}: {out.strip().splitlines()[-1:] if out.strip() else ""}'

@scenario('Pobieranie: serwer zwraca 404')
def s31():
    st, b = N['A'].req('POST', '/api/local/download', {'url': 'http://127.0.0.1:7999/brak.gguf', 'dir': 'models'})
    did = J(b).get('id'); d = wait(lambda: [x for x in J(N['A'].req('GET', '/api/local/downloads')[1]) if x['id'] == did and x['status'] != 'pobieranie'], 30)
    return bool(d) and d[0]['status'] == 'błąd', f"{d[0]['status'] if d else '?'} {d[0].get('error','') if d else ''}"

@scenario('Pobieranie przerwane w połowie i wznowione')
def s32():
    srv = subprocess.Popen(['python3', '/tmp/sim/flaky.py'], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL); time.sleep(1)
    st, b = N['B'].req('POST', '/api/local/download', {'url': 'http://127.0.0.1:7998/duzy.gguf', 'dir': 'models'})
    did = J(b).get('id')
    d = wait(lambda: [x for x in J(N['B'].req('GET', '/api/local/downloads')[1]) if x['id'] == did and x['status'] != 'pobieranie'], 120, 2)
    srv.kill()
    f = f"{N['B'].dir}/models/duzy.gguf"; size = os.path.getsize(f) if os.path.exists(f) else 0
    return bool(d) and d[0]['status'] == 'gotowe' and size == 8_000_000, f"{d[0]['status'] if d else 'trwa'}, rozmiar {size}"

@scenario('Ten sam plik zlecony do pobrania 5 razy naraz')
def s33():
    ids = set()
    for _ in range(5):
        st, b = N['C'].req('POST', '/api/local/download', {'url': 'http://127.0.0.1:7999/maly-model.gguf', 'dir': 'models', 'name': 'raz.gguf'})
        ids.add(J(b).get('id'))
    return len(ids) == 1, f'{len(ids)} osobnych pobierań'

@scenario('Usunięcie wpisu pobierania w trakcie czekania rdzenia na plik')
def s34():
    # many entries (list shows 10) + removing finished ones must not hang anything
    for i in range(12): N['A'].req('POST', '/api/local/download', {'url': f'http://127.0.0.1:7999/brak{i}.gguf', 'dir': 'downloads'})
    time.sleep(3); st, b = N['A'].req('POST', '/api/local/downloads/clear', {'file': False})
    return st == 200 and N['A'].alive(), b[:80]

@scenario('Usunięcie pobranego modelu razem z plikiem')
def s35():
    st, b = N['A'].req('POST', '/api/local/download', {'url': 'http://127.0.0.1:7999/maly-model.gguf', 'dir': 'models', 'name': 'do-usuniecia.gguf'})
    did = J(b).get('id'); wait(lambda: [x for x in J(N['A'].req('GET', '/api/local/downloads')[1]) if x['id'] == did and x['status'] == 'gotowe'], 30)
    st, b = N['A'].req('POST', f'/api/local/download/{did}/remove', {'file': True})
    return J(b).get('freed', 0) > 0 and not os.path.exists(f"{N['A'].dir}/models/do-usuniecia.gguf"), b[:80]

@scenario('Wgranie pliku: pusty, bez nazwy, z ../, 300 znaków')
def s36():
    out = []
    for name in ['', '../../etc/passwd', 'a' * 300 + '.txt', '..', 'zero.bin']:
        st, b = N['A'].req('POST', '/api/upload?name=' + urllib.request.quote(name), raw=b'' if name == 'zero.bin' else b'abc',
                           headers={'Content-Type': 'application/octet-stream'})
        out.append((st, J(b).get('name', '')[:20]))
    esc = any('/' in n or n in ('..', '.') for _, n in out)
    return all(s == 200 for s, _ in out) and not esc and not os.path.exists('/etc/passwd.1'), str(out)

@scenario('Pobranie pliku, którego kopia zniknęła z dysku')
def s37():
    st, b = N['A'].req('POST', '/api/upload?name=znika.txt', raw=b'hej', headers={'Content-Type': 'application/octet-stream'})
    fid = J(b).get('id'); time.sleep(1)
    for dp, _, fs in os.walk(N['A'].dir + '/dl'):
        for f in fs:
            if f.startswith('znika'): os.remove(os.path.join(dp, f))
    st, b = N['A'].req('GET', f'/api/files/{fid}/download')
    return st in (404, 503, 200) and N['A'].alive(), f'{st} {b[:100]}'

@scenario('Usunięcie pliku z roju w trakcie pobierania przez innego')
def s38():
    st, b = N['A'].req('POST', '/api/upload?name=duzy.bin', raw=os.urandom(5_000_000), headers={'Content-Type': 'application/octet-stream'})
    fid = J(b).get('id'); time.sleep(1)
    th = threading.Thread(target=lambda: N['B'].req('GET', f'/api/files/{fid}/download')); th.start()
    N['A'].req('DELETE', f'/api/files/{fid}'); th.join(30)
    return N['A'].alive() and N['B'].alive(), 'oba działają'

@scenario('Konto usunięte w trakcie sesji')
def s39():
    sett = state().get('settings', {}); N['A'].req('PUT', '/api/settings', dict(sett, localAccess='login')); time.sleep(2)
    N['A'].req('POST', '/api/users', {'name': 'tymczasowy', 'password': 'haslo12345', 'role': 'user'})
    tok = J(http(N['A'].port, 'POST', '/api/login', {'name': 'tymczasowy', 'password': 'haslo12345'})[1]).get('token')
    st1 = http(N['A'].port, 'GET', '/api/state', key=tok)[0]
    N['A'].req('DELETE', '/api/users/tymczasowy'); time.sleep(2)
    st2 = wait(lambda: http(N['B'].port, 'GET', '/api/state', key=tok)[0] == 401 and http(N['A'].port, 'GET', '/api/state', key=tok)[0] == 401 and 401, 10) or 200
    N['A'].req('PUT', '/api/settings', dict(state().get('settings', {}), localAccess=''))
    return st1 == 200 and st2 == 401, f'przed {st1}, po usunięciu {st2}'

@scenario('Dołączenie z błędnym kluczem')
def s40():
    d = f'{ROOT}/obcy'; x = Node('obcy', 7985); x.start()
    code = J(N['A'].req('GET', '/api/join-info')[1])['code'].replace(KEY, 'swarm-zly-klucz-123456')
    st, b = http(x.port, 'POST', '/api/setup/join', {'code': code, 'name': 'obcy'}, timeout=60)
    n = len(state().get('nodes', {})); x.stop()
    return st != 200 and n == 3, f'{st} {b[:120]}, urządzeń w roju: {n}'

@scenario('Zniekształcony kod dołączenia')
def s41():
    x = Node('obcy2', 7983); x.start()
    res = [http(x.port, 'POST', '/api/setup/join', {'code': c}, timeout=30)[0] for c in ['iamtheswarm://join?', 'iamtheswarm://join?a=%%%&k=', 'zupelnie nie kod', 'iamtheswarm://join?a=1.2.3.4:1&k=x' * 50]]
    alive = x.alive(); x.stop()
    return all(s in (400, 403, 502, 503) for s in res) and alive, str(res)

@scenario('Ustawienia: ujemne wątki, RAM 500 %, port 0')
def s42():
    c = N['B'].cfg(); c['limits'] = dict(c['limits'], mode='manual', maxThreads=-5, maxRamPercent=500); c['httpPort'] = 0
    st, b = N['B'].req('PUT', '/api/local/config', c)
    c2 = N['B'].cfg()
    return st in (200, 400) and N['B'].alive() and c2['limits'].get('maxRamPercent', 0) <= 100 and c2['limits'].get('maxThreads', 0) >= 0, f"{st} → RAM {c2['limits'].get('maxRamPercent')} %, wątki {c2['limits'].get('maxThreads')}"

@scenario('Równoczesny zapis ustawień 30 razy')
def s43():
    c = N['C'].cfg()
    def put(i):
        cc = dict(c, name=f'C{i}'); return N['C'].req('PUT', '/api/local/config', cc)[0]
    with cf.ThreadPoolExecutor(30) as ex: res = list(ex.map(put, range(30)))
    final = N['C'].cfg(); N['C'].req('PUT', '/api/local/config', dict(c, name='C'))
    return all(r == 200 for r in res) and final.get('name', '').startswith('C') and json.load(open(f"{N['C'].dir}/config.json")), f"ostatnia nazwa {final.get('name')}"

@scenario('Sprawdzenie aktualizacji bez dostępu do GitHuba')
def s44():
    st, b = N['A'].req('POST', '/api/updates', {'action': 'check'}, timeout=60)
    return st != -1 and N['A'].alive(), f'{st} {b[:120]}'

@scenario('Wyszukiwarka internetowa niedostępna')
def s45():
    c = N['A'].cfg(); c2 = dict(c, webSearchEnabled=True, webSearchProvider='searxng', searxUrl='http://127.0.0.1:1')
    N['A'].req('PUT', '/api/local/config', c2)
    st, b = N['A'].req('POST', '/api/local/web-search', {'q': 'test'}, timeout=90)
    N['A'].req('PUT', '/api/local/config', c)
    return st != -1 and st != 409 and N['A'].alive(), f'{st} {b[:140]}'

@scenario('Pamięć roju: 5 MB tekstu')
def s46():
    c = N['A'].cfg(); N['A'].req('PUT', '/api/local/config', dict(c, ragEnabled=True))
    st, b = N['A'].req('POST', '/api/local/rag', {'text': 'zdanie. ' * 650000, 'source': 'test'}, timeout=180)
    return st != -1 and N['A'].alive(), f'{st} {b[:100]}'

@scenario('Usunięcie urządzenia z roju (wróci samo, bo działa)')
def s47():
    lid = leader(); others = [x for x in N.values() if J(x.req('GET', '/api/hello')[1]).get('self') != lid]
    v = others[-1]; vid = J(v.req('GET', '/api/hello')[1]).get('self')
    st, b = N['A'].req('DELETE', f'/api/nodes/{vid}')
    gone = wait(lambda: vid not in state().get('nodes', {}), 20)
    back = wait(lambda: vid in state().get('nodes', {}), 90)
    return st == 200 and all(x.alive() for x in N.values()), f'usunięcie {st}, zniknęło: {bool(gone)}, wróciło samo: {bool(back)}'

@scenario('Opuszczenie roju i ponowne dołączenie')
def s48():
    x = N['C']; st, b = x.req('POST', '/api/local/leave', {'then': 'continue'}, timeout=60)
    # "continue" restarts the app (the system service / Android service starts it again) – here by hand
    wait(lambda: x.proc.poll() is not None, 30); x.start()
    alone = wait(lambda: J(http(x.port, 'GET', '/api/hello')[1]).get('setupDone'), 30)
    gone = wait(lambda: len(state('A').get('nodes', {})) == 2, 30)
    code = J(N['A'].req('GET', '/api/join-info')[1])['code']
    st2, b2 = http(x.port, 'POST', '/api/setup/join', {'code': code, 'name': 'C'}, timeout=60)
    if st2 == -1: wait(lambda: x.proc.poll() is not None, 20); x.start()
    back = wait(lambda: len(state('A').get('nodes', {})) == 3 and chat('C', timeout=60)[0] == 200, 120)
    return bool(back), f'opuszczenie {st}, osobny rój po restarcie: {bool(alone)}, ubyło z roju: {bool(gone)}, ponowne dołączenie {st2} {b2[:80]}, działa: {bool(back)}'

@scenario('Panel: 200 równoczesnych odczytów stanu')
def s49():
    with cf.ThreadPoolExecutor(100) as ex: res = list(ex.map(lambda i: N['ABC'[i % 3]].req('GET', '/api/state', timeout=60)[0], range(200)))
    return all(r == 200 for r in res), f"{sum(r == 200 for r in res)}/200"

@scenario('Model usunięty z dysku w trakcie, gdy jest wczytany')
def s50():
    chat('A', model='model-a'); f = f"{N['A'].dir}/models/model-a.gguf"; data = open(f, 'rb').read(); os.remove(f)
    st, b = chat('A', model='model-a', timeout=90)
    open(f, 'wb').write(data)
    return N['A'].alive() and st != -1, f'{st} {b[:100]}'

# ---------------------------------------------------------------- run
def main():
    open('/tmp/sim/flaky.py', 'w').write('''
import http.server, os
data = b"z" * 8_000_000
class H(http.server.BaseHTTPRequestHandler):
    n = 0
    def log_message(self, *a): pass
    def do_GET(self):
        start = 0; rg = self.headers.get("Range")
        if rg: start = int(rg.split("=")[1].split("-")[0])
        H.n += 1
        self.send_response(206 if rg else 200)
        self.send_header("Content-Length", str(len(data) - start))
        if rg: self.send_header("Content-Range", f"bytes {start}-{len(data)-1}/{len(data)}")
        self.end_headers()
        chunk = data[start:]
        if H.n <= 2: chunk = chunk[:len(chunk)//3]   # the first two connections break off
        try: self.wfile.write(chunk)
        except Exception: pass
http.server.ThreadingHTTPServer(("127.0.0.1", 7998), H).serve_forever()
''')
    boot()
    only = set(sys.argv[2:])
    for i, fn in enumerate(SCEN, 1):
        if only and str(i) not in only: continue
        t = time.time()
        try: ok, note = fn()
        except Exception as e: ok, note = False, 'WYJĄTEK: ' + repr(e)[:200]
        bad, pan = health()
        for x in N.values():
            if x.proc and x.proc.poll() is not None: x.start()
        if bad or pan: ok, note = False, note + f' | nie działa: {bad} panika: {pan}'
        RESULTS.append((i, fn.title, ok, str(note)[:220], round(time.time() - t, 1)))
        print(f'{i:2d} {"OK " if ok else "BŁĄD"} {fn.title} – {str(note)[:200]} ({time.time()-t:.0f}s)', flush=True)
    json.dump(RESULTS, open('/tmp/sim/results.json', 'w'), ensure_ascii=False, indent=1)
    for x in N.values(): x.stop()

if __name__ == '__main__':
    main()
