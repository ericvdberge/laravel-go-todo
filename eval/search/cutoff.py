"""Candidates from the app (hybrid, loose similarity), then a reranker score cutoff: recall vs junk."""
import json, os, sys, urllib.request
sys.path.insert(0, os.path.dirname(__file__))
import run
D = run.D
ports = dict(a.split("=") for a in sys.argv[1:])
p = run.start("", 0.5)
cands = {q: run.search(q, "hybrid", False)[0] for q in D["queries"]}
p.terminate(); p.wait()

def rerank(port, q, ids):
    if not ids: return {}
    req = urllib.request.Request(f"http://127.0.0.1:{port}/rerank", json.dumps({"query": q, "texts": [D["todos"][int(i)-1] for i in ids]}).encode(), {"Content-Type": "application/json"})
    return {ids[h["index"]]: h["score"] for h in json.load(urllib.request.urlopen(req))}

for label, port in ports.items():
    scores = {q: rerank(port, q, ids) for q, ids in cands.items()}
    for cut in [0.0, 0.001, 0.01, 0.05, 0.1, 0.3, 0.5]:
        n = len(D["queries"]); rec = junk = nd = mrr = 0
        for q, rel in D["queries"].items():
            ranked = [d for d in sorted(cands[q], key=lambda d: -scores[q][d]) if scores[q][d] >= cut]
            rec += sum(1 for d in rel if d in ranked) / len(rel)
            junk += sum(1 for d in ranked if not rel.get(d))
            nd += run.ndcg(ranked, rel)
            first = next((i for i, d in enumerate(ranked) if rel.get(d)), None)
            mrr += 1 / (first + 1) if first is not None else 0
        print(f"{label:<12} cutoff={cut:<6} recall={rec/n:.3f} junk/q={junk/n:.1f} ndcg@5={nd/n:.3f} mrr={mrr/n:.3f}", flush=True)
