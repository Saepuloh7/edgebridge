import json, time
from http.server import BaseHTTPRequestHandler, HTTPServer
from urllib.parse import urlparse, parse_qs

class H(BaseHTTPRequestHandler):
    def do_GET(self):
        u = urlparse(self.path)
        q = parse_qs(u.query)
        if u.path == "/health":
            return self._send(200, {"ok": True})
        key = {"nopol": "nopol", "noka": "rangka", "nosin": "mesin", "nik": "nik", "nama": "nama"}.get(u.path.lstrip("/"))
        if not key:
            return self._send(404, {"ok": False, "error": "no such endpoint"})
        val = (q.get(key) or [""])[0]
        if not val:
            return self._send(400, {"ok": False, "error": "missing param " + key})
        self._send(200, {"ok": True, "reply": f"mock {u.path} {val}"})

    def _send(self, code, obj):
        b = json.dumps(obj).encode()
        self.send_response(code)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(b)))
        self.end_headers()
        self.wfile.write(b)

    def log_message(self, *a):
        pass

HTTPServer(("127.0.0.1", 8765), H).serve_forever()
