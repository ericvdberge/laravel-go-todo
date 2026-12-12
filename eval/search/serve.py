# Serves real models with text-embeddings-inference's API, for evaluation:
# POST /v1/embeddings (OpenAI format) on 8080, POST /rerank on one port per reranker.
import json, os, sys, threading
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import torch
from sentence_transformers import SentenceTransformer, CrossEncoder
torch.set_num_threads(2)
M = "/models"
embedder = SentenceTransformer(f"{M}/bge-small", device="cpu")
rerankers = {int(p): CrossEncoder(f"{M}/{name}", device="cpu") for p, name in (a.split("=") for a in sys.argv[1:])}
lock = threading.Lock()

def handler(port):
    class H(BaseHTTPRequestHandler):
        def log_message(self, *a): pass
        def reply(self, obj):
            out = json.dumps(obj).encode()
            self.send_response(200); self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(out))); self.end_headers(); self.wfile.write(out)
        def do_POST(self):
            b = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
            with lock:
                if port == 8080:
                    vecs = embedder.encode(b["input"], normalize_embeddings=True)
                    return self.reply({"data": [{"index": i, "embedding": v.tolist()} for i, v in enumerate(vecs)]})
                scores = rerankers[port].predict([(b["query"], t) for t in b["texts"]], activation_fn=torch.nn.Sigmoid())
                hits = sorted(({"index": i, "score": float(s)} for i, s in enumerate(scores)), key=lambda h: -h["score"])
                return self.reply(hits)
    return H

for port in [8080, *rerankers]:
    threading.Thread(target=ThreadingHTTPServer(("0.0.0.0", port), handler(port)).serve_forever, daemon=True).start()
print("ready", flush=True)
threading.Event().wait()
