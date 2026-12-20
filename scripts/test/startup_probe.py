"""Run an isolated SWARM core and verify its embedded panel and HTTP API."""
from pathlib import Path
import json
import os
import socket
import subprocess
import sys
import tempfile
import time
import urllib.request

def run(binary, arch, runner):
    with tempfile.TemporaryDirectory(prefix="swarm-start-") as home:
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = sock.getsockname()[1]
        env = dict(os.environ, HOME=home, USERPROFILE=home, APPDATA=home, LOCALAPPDATA=home,
                   SWARM_TEST="1", SWARM_LOOPBACK="1", SWARM_DATA=home)
        cmd = [*runner, str(Path(binary).resolve()), "-data", home, "-port", str(port),
               "-advertise", "127.0.0.1", "-name", "StartupProbe"]
        client = urllib.request.build_opener(urllib.request.ProxyHandler({}))
        def get(path):
            with client.open("http://127.0.0.1:%s%s" % (port, path),timeout=4) as response:
                return response.read()
        proc = subprocess.Popen(cmd, cwd=home, env=env)
        try:
            deadline = time.monotonic()+80
            while time.monotonic()<deadline:
                if proc.poll() is not None:
                    raise RuntimeError("Core exited with code %s" % proc.returncode)
                try:
                    first=json.loads(get("/api/hello"))
                    break
                except OSError:
                    time.sleep(.4)
            else:
                raise TimeoutError("Core did not respond")
            assert first["app"]=="I am THE SWARM" and first["arch"]==arch, first.get("arch")
            assert not first["setupDone"] and first["name"]=="StartupProbe"
            assert b"timingMenu" in get("/app.js")
            time.sleep(10)
            again=json.loads(get("/api/hello"))
            assert proc.poll() is None and first["self"]==again["self"]
            print("PASS",first["version"],first["platform"],arch,"/api/hello twice, /app.js")
        finally:
            if proc.poll() is None:
                proc.terminate()
                try:
                    proc.wait(10)
                except subprocess.TimeoutExpired:
                    proc.kill()
                    proc.wait()

if __name__=="__main__":
    run(sys.argv[1], sys.argv[2], sys.argv[3:])
