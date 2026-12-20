#!/usr/bin/env python3
"""Independent, loopback-only integration check. Real llama.cpp, artificial weights.
Uses no SWARM source libraries or enrolled devices. Python 3.10+ and curl required.
"""
import argparse, array, concurrent.futures, ctypes, hashlib, json, os, random, secrets
import socket, struct, subprocess, sys, tempfile, time, urllib.error, urllib.request
from pathlib import Path


def check(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def make_fixture(dest):
    """Write a small valid Llama GGUF from scratch. No downloaded model or useful text."""
    dims, hidden, layers = 512, 1024, 14
    def text(s):
        data = s.encode()
        return struct.pack("<Q", len(data)) + data
    def number(n):
        return struct.pack("<I", n)
    tokens = ["<unk>", "<s>", "</s>"] + ["<0x%02X>" % n for n in range(256)]
    tokens += list("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789.!?") + ["▁"]
    meta = {
        "general.architecture":"llama", "general.name":"SwarmProbe", "general.file_type":0,
        "llama.context_length":1024, "llama.embedding_length":dims, "llama.block_count":layers,
        "llama.feed_forward_length":hidden, "llama.rope.dimension_count":64,
        "llama.attention.head_count":8, "llama.attention.head_count_kv":8,
        "llama.attention.layer_norm_rms_epsilon":1e-5,
        "tokenizer.ggml.model":"llama", "tokenizer.ggml.tokens":tokens,
        "tokenizer.ggml.scores":[0.0]*len(tokens),
        "tokenizer.ggml.token_type":[2,3,3]+[6]*256+[1]*(len(tokens)-259),
        "tokenizer.ggml.bos_token_id":1, "tokenizer.ggml.eos_token_id":2,
        "tokenizer.ggml.unknown_token_id":0,
        "tokenizer.chat_template":"{% for message in messages %}{{ message['content'] }}{% endfor %}"
    }
    weights = {"token_embd.weight":(dims,len(tokens)), "output_norm.weight":(dims,),
               "output.weight":(dims,len(tokens))}
    for i in range(layers):
        for key, shape in {"attn_norm":(dims,), "attn_q":(dims,dims), "attn_k":(dims,dims),
                           "attn_v":(dims,dims), "attn_output":(dims,dims), "ffn_norm":(dims,),
                           "ffn_gate":(dims,hidden), "ffn_up":(dims,hidden), "ffn_down":(hidden,dims)}.items():
            weights[f"blk.{i}.{key}.weight"] = shape
    def value(x):
        if isinstance(x,str):
            return 8,text(x)
        if isinstance(x,list):
            return 9,number(5 if isinstance(x[0],int) else value(x[0])[0])+struct.pack("<Q",len(x))+b"".join(value(y)[1] for y in x)
        if isinstance(x,float):
            return 6,struct.pack("<f",x)
        return 4,number(x)
    rng = random.Random(901)
    def rand(count):
        a = array.array("f",(rng.uniform(-0.006,0.006) for _ in range(count)))
        if sys.byteorder != "little":
            a.byteswap()
        return a.tobytes()
    with dest.open("xb") as f:
        f.write(struct.pack("<4sIQQ",b"GGUF",3,len(weights),len(meta)))
        for key,x in meta.items():
            kind,data=value(x)
            f.write(text(key)+number(kind)+data)
        offset=0
        for key,shape in weights.items():
            f.write(text(key)+number(len(shape))+b"".join(struct.pack("<Q",n) for n in shape))
            f.write(number(0)+struct.pack("<Q",offset))
            offset += 4*shape[0]*(shape[1] if len(shape)>1 else 1)
        f.write(b"\0"*(-f.tell()%32))
        block=array.array('f',(rng.uniform(-0.001,0.001) for _ in range(262144))).tobytes()
        for key,shape in weights.items():
            if len(shape)==1:
                f.write(struct.pack("<f",1)*dims)
            elif key=="output.weight":
                # Keep the generated test string printable. Only printable tokens have output weights.
                f.write(bytes(259*dims*4)+rand((len(tokens)-259)*dims))
            elif key=="token_embd.weight":
                f.write(rand(dims*len(tokens)))
            else:
                i=rng.randrange(262144)*4
                f.write((block[i:]+block[:i])*(shape[0]*shape[1]//262144))


def port():
    with socket.socket() as sock:
        sock.bind(("127.0.0.1",0))
        return sock.getsockname()[1]


def api(p, path, body=None, key="", method=None, timeout=10):
    data=None if body is None else json.dumps(body).encode()
    headers={"Content-Type":"application/json"}
    if key:
        headers["Authorization"]="Bearer "+key
    req=urllib.request.Request(f"http://127.0.0.1:{p}{path}",data,headers,method=method)
    try:
        with urllib.request.build_opener(urllib.request.ProxyHandler({})).open(req, timeout=timeout) as r:
            return json.load(r) if "json" in r.headers.get("Content-Type","") else r.read().decode()
    except urllib.error.HTTPError as ex:
        raise RuntimeError(f"{path} HTTP {ex.code} {ex.read()[:240]}") from ex


def wait(fn, seconds=45):
    deadline=time.monotonic()+seconds
    last=None
    while time.monotonic()<deadline:
        try:
            result=fn()
            if result:
                return result
        except (OSError,ValueError,RuntimeError) as e:
            last=e
        time.sleep(.25)
    raise RuntimeError(f"Deadline exceeded: {last}")


def curl_chat(p, payload, key=""):
    cmd=["curl.exe" if os.name=="nt" else "curl","-q","--noproxy","*","-fsS","--max-time","120",
         "-H","Content-Type: application/json","--data-binary","@-"]
    if key:
        cmd+=["-H","Authorization: Bearer "+key]
    cmd+=[f"http://127.0.0.1:{p}/v1/chat/completions"]
    try:
        result=subprocess.run(cmd,input=json.dumps(payload).encode(),capture_output=True,timeout=125)
    except subprocess.TimeoutExpired:
        raise RuntimeError("local chat timed out") from None
    check(result.returncode==0,"curl: "+result.stderr.decode(errors="replace")[:200])
    return json.loads(result.stdout)["choices"][0]["message"]["content"]


def reference(root, server, model, payload):
    p=port()
    with (root/"direct.log").open("wb") as log:
        proc=subprocess.Popen([str(server),"-m",str(model),"--host","127.0.0.1","--port",str(p),
                               "-c","1024","-t","1","--no-warmup","--parallel","1"],
                              stdout=log,stderr=subprocess.STDOUT)
        try:
            wait(lambda: api(p,"/health") if proc.poll() is None else {"exited":True})
            check(proc.poll() is None,"direct server failed; see direct.log")
            answer=curl_chat(p,payload)
            check(len(answer)>4,"empty response from direct server")
            return answer
        finally:
            proc.terminate()
            proc.wait(timeout=15)


def prompt(seed):
    return {"model":"SwarmProbe","messages":[{"role":"user","content":"Verify "+seed}],
            "max_tokens":24,"temperature":0,"seed":117,"stream":False,"ignore_eos":True}


def native_children(parent):
    """Enumerate our own inference workers via the OS, independently of SWARM reports."""
    if os.name!="nt":
        for name in Path("/proc").glob("[0-9]*/stat"):
            try:
                line=name.read_text()
                if int(line.rsplit(")",1)[1].split()[1])==parent:
                    yield int(name.parent.name),os.path.basename(os.readlink(name.parent/"exe"))
            except (OSError,ValueError):
                continue
        return
    from ctypes import wintypes as W
    class Entry(ctypes.Structure):
        _fields_=[("size",W.DWORD),("use",W.DWORD),("pid",W.DWORD),("heap",ctypes.c_size_t),
                  ("module",W.DWORD),("threads",W.DWORD),("parent",W.DWORD),("priority",W.LONG),
                  ("flags",W.DWORD),("name",W.WCHAR*260)]
    lib=ctypes.windll.kernel32
    lib.CreateToolhelp32Snapshot.restype=W.HANDLE
    handle=W.HANDLE(lib.CreateToolhelp32Snapshot(2,0))
    e=Entry()
    e.size=ctypes.sizeof(e)
    try:
        ok=lib.Process32FirstW(handle,ctypes.byref(e))
        while ok:
            if e.parent==parent:
                yield e.pid,e.name
            ok=lib.Process32NextW(handle,ctypes.byref(e))
    finally:
        lib.CloseHandle(handle)


def cpu_time(pid):
    if os.name!="nt":
        fields=Path(f"/proc/{pid}/stat").read_text().rsplit(")",1)[1].split()
        return (int(fields[11])+int(fields[12]))/os.sysconf("SC_CLK_TCK")
    from ctypes import wintypes as W
    lib=ctypes.windll.kernel32
    lib.OpenProcess.restype=W.HANDLE
    handle=W.HANDLE(lib.OpenProcess(0x1000,0,pid))
    try:
        times=[ctypes.c_uint64() for _ in range(4)]
        check(lib.GetProcessTimes(handle,*(ctypes.byref(t) for t in times)),"GetProcessTimes failed")
        return (times[2].value+times[3].value)/1e7
    finally:
        lib.CloseHandle(handle)


def host_clock():
    if os.name!="nt":
        fields=[int(v) for v in Path("/proc/stat").read_text().splitlines()[0].split()[1:9]]
        return fields[3]+fields[4],sum(fields)
    values=[ctypes.c_uint64() for _ in range(3)]
    check(ctypes.windll.kernel32.GetSystemTimes(*(ctypes.byref(t) for t in values)),"no system counter")
    return values[0].value,values[1].value+values[2].value


def test(args, root):
    ext=".exe" if os.name=="nt" else ""
    server=args.llama/("llama-server"+ext)
    rpc=args.llama/("ggml-rpc-server"+ext)
    if not rpc.is_file():
        rpc=args.llama/("rpc-server"+ext)
    for f in (args.core,server,rpc):
        check(f.is_file(),str(f))
    out=args.out
    out.mkdir(parents=True,exist_ok=False)
    models=root/"A"/"models"
    models.mkdir(parents=True)
    file=models/"SwarmProbe.gguf"
    make_fixture(file)
    payloads=[prompt(ch) for ch in ("First","Marble","Computer")]
    expected=[reference(out,server,file,p) for p in payloads]
    print("Direct llama.cpp",expected,flush=True)
    procs=[]
    ports=[]
    logs=[]
    trace=[]
    key=""
    try:
        for i,name in enumerate(("A","B")):
            home=root/name
            home.mkdir(exist_ok=True)
            p=port()
            ports.append(p)
            log=(out/f"{name}.log").open("wb")
            logs.append(log)
            env=dict(os.environ,SWARM_TEST="1",SWARM_LOOPBACK="1",SWARM_DATA=str(home),
                     HOME=str(home),
                     USERPROFILE=str(home),APPDATA=str(home),LOCALAPPDATA=str(home),
                     SWARM_LLAMA_SERVER=str(server),SWARM_RPC_SERVER=str(rpc))
            dirs={n:str(home/n) for n in ("models","outputs","downloads","cache")}
            config={"name":name,"dirs":dirs,"httpPort":p,"advertise":"127.0.0.1",
                    "llama":{"serverPath":str(server),"rpcPath":str(rpc),"shareRam":True,
                             "rpcPort":port(),"ctxSize":1024,"noDraft":True,"rpcArgs":"-t 1",
                             "kvCache":"f16","extraArgs":"--parallel 1 --no-warmup"},
                    "limits":{"mode":"manual","maxRamPercent":60,"maxThreads":1,"slots":1,
                              "role":"prefer" if i==0 else "agent","allowCoordinator":not i}}
            (home/"config.json").write_text(json.dumps(config),encoding="utf-8")
            proc=subprocess.Popen([str(args.core),"-data",str(home),"-port",str(p),
                                   "-name",name,"-advertise","127.0.0.1"],
                                  cwd=home,env=env,stdout=log,stderr=subprocess.STDOUT)
            procs.append(proc)
            hello=wait(lambda:api(p,"/api/hello"))
            check(not hello.get("setupDone") and proc.poll() is None,"expected a fresh node")
            if i==0:
                key=api(p,"/api/setup/create",dict(config,clusterName="Local verification"))["key"]
            else:
                # The TLS listener starts only after the leader has initialized its CA.
                wait(lambda: socket.create_connection(("127.0.0.1",ports[0]+3),1)).close()
                code=wait(lambda:api(ports[0],"/api/join-info",key=key).get("code"))
                api(p,"/api/setup/join",dict(config,code=code),timeout=45)
            print("Started",name,proc.pid,p,flush=True)
        a=ports[0]
        def state():
            return api(a,"/api/state",key=key)
        def ready():
            s=state()
            reports=s.get("reports") or {}
            return len(reports)==2 and all(r.get("rpc") and r["accepting"] for r in reports.values()) and s
        s=wait(ready,60)
        ids={n["name"]:n["id"] for n in s["state"]["nodes"].values()}
        check(set(ids)=={"A","B"},"unexpected test membership")
        workers=[]
        for proc in procs:
            pid=next((pid for pid,name in native_children(proc.pid) if "rpc-server" in name),None)
            check(pid,"OS does not see RPC worker")
            workers.append(pid)
        settings={}
        settings.update(modelCopies=1,compute={"mode":"manual","percent":{n:50 for n in ids.values()}},
                        modelCluster={"enabled":True,"model":"SwarmProbe","head":ids["A"],"workers":list(ids.values())})
        api(a,"/api/settings",{"version":s["settingsVersion"],"changes":settings},key,"PATCH")
        print("Workers",workers,flush=True)
        start=time.perf_counter()
        def sample():
            values=[cpu_time(pid) for pid in workers]
            for pid,v in zip(workers,values):
                trace.append({"ph":"C","name":"CPU milliseconds","pid":pid,"tid":1,
                              "ts":int((time.perf_counter()-start)*1e6),"args":{"cpu_ms":1000*v}})
            return values
        # The first call loads the weights. Only subsequent requests count as evidence
        # of computation on the two RPC workers.
        answers=[]
        samples=[]
        before_host=host_clock()
        with concurrent.futures.ThreadPoolExecutor(max_workers=1) as pool:
            for index,payload in enumerate(payloads):
                before=sample()
                task=pool.submit(curl_chat,a,payload,key)
                deadline=time.monotonic()+85
                while not task.done():
                    sample()
                    if time.monotonic()>deadline:
                        raise RuntimeError("no response from distributed model")
                    time.sleep(.15)
                answer=task.result()
                after=sample()
                answers.append(answer)
                delta=[round(y-x,6) for x,y in zip(before,after)]
                samples.append(delta)
                print("SWARM",index,answer,"CPU seconds",delta,flush=True)
        after_host=host_clock()
        s=state()
        report=s["reports"][ids["A"]]
        jobs=[j for j in s["state"]["jobs"].values() if j.get("runModel")=="SwarmProbe"]
        check(len(jobs)==len(payloads),"wrong job count")
        diff=after_host[1]-before_host[1]
        host_cpu=100*(1-(after_host[0]-before_host[0])/diff) if diff else None
        # Compare adjacent samples with the OS. A periodic agent tick may also
        # sample between these requests. Retain every measurement for inspection.
        pairs=[]
        for _ in range(3):
            api(a,"/api/local/config",key=key)
            start_host=host_clock()
            time.sleep(1.25)
            end_host=host_clock()
            measured=api(a,"/api/local/config",key=key)["metrics"]["cpuPercent"]
            elapsed=end_host[1]-start_host[1]
            check(elapsed>0,"invalid system counter interval")
            actual=100*(1-(end_host[0]-start_host[0])/elapsed)
            pairs.append({"os":actual,"core":measured,"absolute_error_pp":abs(actual-measured)})
        print("CPU samples",pairs,flush=True)
        raw={"paired_cpu":pairs,"inputs":payloads,"direct":expected,"swarm":answers,"rpc_pids":workers,
             "cpu_seconds":samples,"host_percent_window":host_cpu,
             "reported_percent_latest":report["metrics"]["cpuPercent"],
             "assignments":[{"parts":j.get("split"),"nodes":j.get("rpcNodes")} for j in jobs],
             "nodes":ids,"weights_sha256":hashlib.sha256(file.read_bytes()).hexdigest()}
        (out/"results.json").write_text(json.dumps(raw,indent=2))
        check(len(set(expected))>1,"inconclusive: all test results identical")
        check(answers==expected,"direct and distributed outputs differ")
        check(all(set(j.get("rpcNodes",[]))==set(ids.values()) and j.get("split")==[.5,.5] for j in jobs),
              "assignment mismatch")
        check(all(sum(x[i] for x in samples[1:])>0 for i in (0,1)),"missing CPU time on at least one worker")
        check(sum(1 for pair in pairs if 0<=pair["core"]<=100 and pair["absolute_error_pp"]<=5)>=2,
              "OS vs core CPU deviation over 5 percentage points in at least two of three intervals")
        print("PASS: direct response match, assignments, OS time on both workers, CPU comparison")
    finally:
        (out/"trace.json").write_text(json.dumps({"traceEvents":trace}))
        for home in (root/"A",root/"B"):
            for name in ("llama-server.log","rpc-server.log"):
                log=home/"cache"/name
                if log.exists():
                    (out/(home.name+"-"+name)).write_bytes(log.read_bytes()[-20000:])
        for p,proc in reversed(list(zip(ports,procs))):
            if proc.poll() is None:
                try:
                    api(p,"/api/local/manage",{"action":"quit"},key)
                    proc.wait(12)
                except (OSError,RuntimeError,subprocess.TimeoutExpired):
                    if proc.poll() is None:
                        proc.terminate()
                        proc.wait(10)
        for log in logs:
            log.close()
        time.sleep(2)


if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--core",required=True,type=Path)
    parser.add_argument("--llama",required=True,type=Path)
    parser.add_argument("--out",required=True,type=Path)
    args=parser.parse_args()
    args.core=args.core.resolve()
    args.llama=args.llama.resolve()
    with tempfile.TemporaryDirectory(prefix="swarm-verification-",ignore_cleanup_errors=True) as tmp:
        test(args,Path(tmp))
