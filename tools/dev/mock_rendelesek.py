"""Kis Rendelések-utánzat helyi teszthez: python3 mock_rendelesek.py [closed|open] [port]
Mellé a weboldal: PORT=8099 ORDER_URL=http://127.0.0.1:8091 DATA_DIR=/tmp/vvdata ./weboldal"""
import json, sys
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import os
adv = json.load(open(os.path.join(os.path.dirname(os.path.abspath(__file__)), '../../src/rendelesek/advent.json')))
closed = sys.argv[1] == 'closed' if len(sys.argv) > 1 else True
pub = {"active": True, "id": adv["id"], "today": "2026-12-20", "draw_min": adv["draw_min"], "draw_close": adv["draw_close"],
       "draw_closed": closed, "valid_days": adv["valid_days"], "prize": adv.get("prize", {}), "prize_until": adv["prize_until"], "choices": [],
       "days": [{"date": d["date"], "draw": d.get("draw", False), "art": d.get("art"), "gift": d.get("gift"), "cond": d.get("cond")} for d in adv["days"]]}
class H(BaseHTTPRequestHandler):
    def log_message(self, *a): pass
    def send(self, code, obj):
        b = json.dumps(obj).encode(); self.send_response(code); self.send_header('Content-Type', 'application/json'); self.send_header('Content-Length', str(len(b))); self.end_headers(); self.wfile.write(b)
    def do_GET(self):
        p = self.path.split('?')[0]
        if p == '/healthz': return self.send(200, {"ok": True})
        if p == '/api/public/advent': return self.send(200, pub)
        if p.startswith('/api/public/'): return self.send(200, {"active": False, "open": False})
        if p.startswith('/api/'): return self.send(404, {})
        self.send(404, {})
    def do_POST(self): self.send(200, {})
ThreadingHTTPServer(('127.0.0.1', int(sys.argv[2]) if len(sys.argv) > 2 else 8091), H).serve_forever()
