#!/usr/bin/env python3
import json, sys, os, time, threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
a=sys.argv; port=int(a[a.index("--port")+1]); path=a[a.index("-m")+1]; model=os.path.basename(path)
ready=False
def load():
    global ready
    with open(path,"rb") as f:
        while f.read(5_000_000): time.sleep(3)   # wolna pamięć USB: ~0,5 MB/s
    ready=True
threading.Thread(target=load,daemon=True).start()
class H(BaseHTTPRequestHandler):
    def log_message(self,*x): pass
    def do_GET(self):
        if self.path.startswith("/health") and not ready:
            self.send_response(503); self.end_headers(); self.wfile.write(b'{"error":{"message":"Loading model"}}'); return
        b=json.dumps({"data":[{"id":model}],"status":"ok"}).encode()
        self.send_response(200); self.send_header("Content-Type","application/json"); self.end_headers(); self.wfile.write(b)
    def do_POST(self):
        n=int(self.headers.get("Content-Length",0)); self.rfile.read(n)
        self.send_response(200); self.send_header("Content-Type","text/event-stream"); self.end_headers()
        self.wfile.write(b'data: {"choices":[{"delta":{"reasoning_content":"Uzytkownik sie wita. "}}]}\n\ndata: {"choices":[{"delta":{"reasoning_content":"Odpowiem krotko."}}]}\n\ndata: {"choices":[{"delta":{"content":"Czesc!"},"finish_reason":"stop"}]}\n\ndata: [DONE]\n\n')
ThreadingHTTPServer(("127.0.0.1",port),H).serve_forever()
