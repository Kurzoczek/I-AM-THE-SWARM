#!/usr/bin/env python3
# Fake llama-server. Behaviour from /tmp/sim/mode (read on every request):
# normal | crash | http500 | garbage | slow | hugeline | noready | exit (exit at start)
import json, sys, time, os
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
mode=lambda: (open('/tmp/sim/mode').read().strip() if os.path.exists('/tmp/sim/mode') else 'normal')
if mode()=='exit': print('error: unknown model architecture: \'fakearch\''); sys.exit(1)
a=sys.argv; port=int(a[a.index("--port")+1]); model=os.path.basename(a[a.index("-m")+1])
class H(BaseHTTPRequestHandler):
    def log_message(self,*x): pass
    def do_GET(self):
        if self.path.startswith('/health') and mode()=='noready':
            self.send_response(503); self.end_headers(); return
        b=json.dumps({"status":"ok","data":[{"id":model}]}).encode()
        self.send_response(200); self.send_header("Content-Type","application/json"); self.end_headers(); self.wfile.write(b)
    def do_POST(self):
        n=int(self.headers.get("Content-Length",0)); self.rfile.read(n); m=mode()
        if m=='http500':
            self.send_response(500); self.end_headers(); self.wfile.write(b'{"error":{"message":"boom"}}'); return
        self.send_response(200); self.send_header("Content-Type","text/event-stream"); self.end_headers()
        if m=='garbage':
            self.wfile.write(b'data: {not json\n\n\x00\xff\xfe garbage\n\ndata: [DONE]\n\n'); return
        if m=='hugeline':
            self.wfile.write(b'data: '+b'x'*(20<<20)); return
        for w in ["Odpowiedz","z",model]:
            self.wfile.write(f"data: {json.dumps({'choices':[{'delta':{'content':w+' '},'finish_reason':None}]})}\n\n".encode()); self.wfile.flush()
            time.sleep(3 if m=='slow' else 0.05)
            if m=='crash': os._exit(3)
        self.wfile.write(b'data: {"choices":[{"delta":{},"finish_reason":"stop"}],"timings":{"prompt_n":3,"predicted_n":3,"predicted_per_second":10.0}}\n\ndata: [DONE]\n\n')
ThreadingHTTPServer(("127.0.0.1",port),H).serve_forever()
