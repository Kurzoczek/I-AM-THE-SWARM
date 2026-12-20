"""Two real core processes, isolated on loopback. No existing profile or model required."""
from verify_swarm import api, port, wait
from concurrent.futures import ThreadPoolExecutor
from pathlib import Path
import argparse
import hashlib
import json
import os
import subprocess
import tempfile
import time, socket, random


def test(exe, base, processes, logs):
    ports = []
    for i, name in enumerate(["Coordinator", "Worker"]):
        home = base / name
        home.mkdir()
        for p in random.sample(range(15500,39500,10),100):
            try:
                with socket.socket() as x, socket.socket() as y:
                    x.bind(("127.0.0.1",p))
                    y.bind(("127.0.0.1",p+3))
                break
            except OSError:
                continue
        else:
            raise RuntimeError("No free loopback ports")
        ports.append(p)
        log = (home / "process.log").open("wb")
        logs.append(log)
        env = dict(os.environ, SWARM_TEST="1", SWARM_LOOPBACK="1", SWARM_DATA=str(home),
                   HOME=str(home), USERPROFILE=str(home), APPDATA=str(home), LOCALAPPDATA=str(home))
        dirs = {n: str(home/n) for n in ("models","outputs","downloads","cache")}
        cfg = dict(name=name, dirs=dirs, httpPort=p, advertise="127.0.0.1",
                   llama=dict(shareRam=False, ctxSize=1024, rpcPort=port()),
                   limits=dict(mode="manual",maxRamPercent=30,maxThreads=1,slots=1,
                               role="prefer" if i==0 else "agent",allowCoordinator=not i))
        (home/"config.json").write_text(json.dumps(cfg),encoding="utf-8")
        proc = subprocess.Popen([str(exe),"-data",str(home),"-port",str(p),"-name",name,
                                 "-advertise","127.0.0.1"],cwd=home,env=env,stdout=log,stderr=subprocess.STDOUT)
        processes.append(proc)
        hello = wait(lambda: api(p,"/api/hello"))
        assert not hello.get("setupDone") and proc.poll() is None
        if not i:
            key = api(p,"/api/setup/create",dict(cfg,clusterName="Isolated"))["key"]
        else:
            wait(lambda: socket.create_connection(("127.0.0.1",ports[0]+3),1)).close()
            code = wait(lambda: api(ports[0],"/api/join-info",key=key).get("code"))
            api(p,"/api/setup/join",dict(cfg,code=code),timeout=45)
    a,b = ports
    def state():
        return api(a,"/api/state",key=key)
    wait(lambda: len(state()["reports"])==2 and api(b,"/api/state",key=key)["info"]["role"]=="follower")
    print("Two nodes connected",flush=True)
    s = state()
    def patch(p,path,ver,changes):
        try:
            result = api(p,path,dict(version=ver,changes=changes),key,"PATCH")
            assert result["ok"]
            return 200
        except RuntimeError as err:
            for status in (403,409):
                if "HTTP "+str(status) in str(err):
                    return status
            raise
    def change(n):
        return patch(a,"/api/settings",s["settingsVersion"],dict(clusterName="Swarm"+str(n)))
    assert patch(b,"/api/settings",s["settingsVersion"],dict(clusterName="worker"))==403
    with ThreadPoolExecutor(max_workers=6) as pool:
        result = sorted(pool.map(change,range(6)))
    assert result==[200]+[409]*5,result
    print("Concurrent PATCH",result,flush=True)
    def measure_reports(target):
        from datetime import datetime
        from statistics import median
        node=api(b,"/api/state",key=key)["self"]
        samples=[]
        start=time.monotonic()
        while len(samples)<7 and time.monotonic()-start<25:
            sample = state()["reports"][node]["receivedAt"]
            if not samples or samples[-1]!=sample:
                samples.append(sample)
            time.sleep(.25)
        assert len(samples)>=5, samples
        times=[datetime.fromisoformat(x.replace("Z","+00:00")).timestamp() for x in samples]
        ms=round(1000*median(y-x for x,y in zip(times[1:],times[2:])))
        print("Worker report interval",target,"ms, measured median",ms,"ms",flush=True)
        return ms
    spec = api(a,"/api/timings",key=key)
    assert len(spec)==22
    assert patch(a,"/api/settings",state()["settingsVersion"],dict(timings={"report":750,"panel":1200}))==200
    wait(lambda: api(b,"/api/state",key=key)["state"]["settings"].get("timings",{}).get("report")==750)
    fast = measure_reports(750)
    assert patch(a,"/api/settings",state()["settingsVersion"],dict(timings={"report":1500,"panel":1500}))==200
    wait(lambda: api(b,"/api/state",key=key)["state"]["settings"].get("timings",{}).get("report")==1500)
    normal = measure_reports(1500)
    assert fast < normal, (fast,normal)
    print("Timing settings replicated",flush=True)
    for p in ports:
        node = api(p,"/api/state",key=key)["self"]
        path = "/api/node/"+node+"/local/config"
        d = api(a,path,key=key,timeout=35)
        if p==b:
            assert patch(b,"/api/local/config",d["version"],dict(ragEnabled=True))==403
        value = not d["config"]["ragEnabled"]
        assert patch(a,path,d["version"],dict(ragEnabled=value))==200
        assert api(p,"/api/local/config",key=key)["config"]["ragEnabled"]==value
        assert patch(a,path,d["version"],dict(ragEnabled=not value))==409
        print("Device configuration verified",d["config"]["name"],flush=True)
        folder = base/("Źródło"+node)
        folder.mkdir()
        source = folder/"probe.onnx"
        block = bytes(range(256))*4096
        with source.open("wb") as file:
            for _ in range(32):
                file.write(block)
        url = "/api/local/model-library"
        item = api(p,url,dict(action="scan",path=str(folder)),key)["items"][0]
        with ThreadPoolExecutor(max_workers=1) as pool:
            future = pool.submit(api,p,url,dict(action="import",id=item["id"]),key,"POST",90)
            while not future.done():
                assert len(state()["reports"])==2
                time.sleep(.2)
            dest = Path(future.result()["imported"])
        assert hashlib.sha256(source.read_bytes()).digest()==hashlib.sha256(dest.read_bytes()).digest()
        time.sleep(2)
        assert not any("rozłączone" in str(e) for e in state()["state"]["events"])
        print("Verified 32 MiB import",d["config"]["name"],flush=True)


if __name__=="__main__":
    parser=argparse.ArgumentParser()
    parser.add_argument("--core",required=True,type=Path)
    exe=parser.parse_args().core.resolve(strict=True)
    processes,logs=[],[]
    with tempfile.TemporaryDirectory(prefix="swarm-config-",ignore_cleanup_errors=True) as tmp:
        try:
            test(exe,Path(tmp),processes,logs)
        finally:
            for proc in processes:
                if proc.poll() is None:
                    proc.terminate()
                proc.wait(timeout=15)
            for log in logs:
                log.close()
