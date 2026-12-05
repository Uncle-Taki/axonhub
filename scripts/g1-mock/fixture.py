#!/usr/bin/env python3
"""In-memory G1 development simulator. All identities and controls are synthetic."""
import argparse
import json
import threading
import time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer

lock = threading.RLock()
events = []
slots = {
    f"{project}-{channel}-{model}": {
        "project": project, "channel": channel, "model": model,
        "credential_ref": f"mock://{project}/{channel}/{model}/v1",
        "active": True, "revision": 1,
    }
    for project in ("P1", "P2")
    for channel in ("C1", "C2")
    for model in ("M1", "M2")
}
behaviors = {"C1": "success", "C2": "success"}


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_args):
        pass

    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        with lock:
            if self.path == "/health":
                self.reply(200, {"mode": "MOCK_ONLY", "collection_healthy": True})
            elif self.path == "/slots":
                self.reply(200, {"mode": "MOCK_ONLY", "slots": slots})
            elif self.path == "/events":
                self.reply(200, {"mode": "MOCK_ONLY", "events": events})
            else:
                self.reply(404, {"error": "unknown endpoint"})

    def do_POST(self):
        try:
            length = int(self.headers.get("Content-Length", "0"))
            if length < 1 or length > 16384:
                raise ValueError("invalid content length")
            body = json.loads(self.rfile.read(length))
            if not isinstance(body, dict):
                raise ValueError("object required")
        except (ValueError, json.JSONDecodeError):
            self.reply(400, {"error": "invalid JSON request"})
            return
        with lock:
            self.handle_request(body)

    def handle_request(self, body):
        if self.path == "/behavior":
            channel, behavior = body.get("channel"), body.get("behavior")
            if channel not in behaviors or behavior not in ("success", "failure", "timeout"):
                return self.reply(400, {"error": "invalid behavior"})
            behaviors[channel] = behavior
            return self.reply(200, {"mode": "MOCK_ONLY", "channel": channel, "behavior": behavior})
        slot = slots.get(body.get("slot"))
        if slot is None:
            return self.reply(404, {"error": "unknown slot"})
        if self.path == "/suspend":
            slot["active"] = False
            return self.reply(200, {"mode": "MOCK_ONLY", "slot": slot})
        if self.path == "/resume":
            slot["active"] = True
            return self.reply(200, {"mode": "MOCK_ONLY", "slot": slot})
        if self.path == "/rotate":
            if slot["active"]:
                return self.reply(409, {"error": "suspend slot first"})
            slot["revision"] += 1
            slot["credential_ref"] = f"mock://{slot['project']}/{slot['channel']}/{slot['model']}/v{slot['revision']}"
            return self.reply(200, {"mode": "MOCK_ONLY", "slot": slot})
        if self.path != "/request":
            return self.reply(404, {"error": "unknown endpoint"})
        marker = body.get("marker")
        if not isinstance(marker, str) or not marker or len(marker) > 100:
            return self.reply(400, {"error": "synthetic marker required"})
        if body.get("vantage") != "gateway" or not slot["active"]:
            return self.reply(403, {"error": "mock access denied"})
        if body.get("credential_ref") != slot["credential_ref"] or body.get("project") != slot["project"] or body.get("model") != slot["model"]:
            return self.reply(403, {"error": "mock policy denied"})
        behavior = behaviors[slot["channel"]]
        actual_model = "provider-M1" if slot["model"] == "M1" else "provider-M2"
        events.append({"channel": slot["channel"], "actual_model": actual_model,
                       "marker": marker, "attempt": 1, "behavior": behavior,
                       "timestamp": time.time()})
        if behavior == "timeout":
            return self.reply(504, {"error": "simulated timeout", "mode": "MOCK_ONLY"})
        if behavior == "failure":
            return self.reply(502, {"error": "simulated provider failure", "mode": "MOCK_ONLY"})
        return self.reply(200, {"mode": "MOCK_ONLY", "channel": slot["channel"], "model": slot["model"]})


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--port", type=int, default=18091)
    args = parser.parse_args()
    server = ThreadingHTTPServer(("127.0.0.1", args.port), Handler)
    print(f"MOCK_ONLY listening on 127.0.0.1:{server.server_port}", flush=True)
    server.serve_forever()
