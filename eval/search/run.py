"""Runs the labelled queries through the real app's /search page and scores the rankings.

With a reranker URL, it then reorders each page's results by the reranker's scores (text-embeddings-inference's
POST /rerank), as the app did when it had a reranker: see README.md."""
import json, math, os, re, subprocess, sys, time, urllib.parse, urllib.request, html
HERE = os.path.dirname(os.path.abspath(__file__))
REPO = os.path.dirname(os.path.dirname(HERE))
APP = os.environ.get("APP_BIN", os.path.join(REPO, "app"))  # go build -o app .
D = json.load(open(os.path.join(HERE, "dataset.json")))
TITLE_ID = {t: str(i + 1) for i, t in enumerate(D["todos"])}

def start(min_sim):
    env = dict(os.environ, SEARCH_MIN_SIMILARITY=str(min_sim))
    p = subprocess.Popen([APP], cwd=REPO, env=env, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
    for _ in range(50):
        try: urllib.request.urlopen("http://127.0.0.1:8000/up"); return p
        except Exception: time.sleep(0.1)
    raise SystemExit("app did not start")

def search(q, mode, rerank_url=""):
    url = "http://127.0.0.1:8000/search?" + urllib.parse.urlencode({"q": q, "mode": mode})
    t = time.perf_counter()
    body = urllib.request.urlopen(url).read().decode()
    page = json.loads(html.unescape(re.search(r'data-page="app" type="application/json">(.*?)</script>', body, re.S).group(1)))
    ids = [TITLE_ID[r["title"]] for r in page["props"]["results"]]
    if rerank_url and ids:
        req = urllib.request.Request(rerank_url.rstrip("/") + "/rerank",
            json.dumps({"query": q, "texts": [D["todos"][int(i) - 1] for i in ids], "truncate": True}).encode(),
            {"Content-Type": "application/json"})
        score = {ids[h["index"]]: h["score"] for h in json.load(urllib.request.urlopen(req))}
        ids.sort(key=lambda i: -score[i])  # stable: ties keep the search's order
    ms = (time.perf_counter() - t) * 1000
    return ids, page["props"]["notices"], ms

def ndcg(ranked, rel, k=5):
    dcg = sum((2 ** rel.get(d, 0) - 1) / math.log2(i + 2) for i, d in enumerate(ranked[:k]))
    ideal = sorted(rel.values(), reverse=True)[:k]
    idcg = sum((2 ** g - 1) / math.log2(i + 2) for i, g in enumerate(ideal))
    return dcg / idcg

def score(mode, rerank_url):
    m = {"ndcg@5": 0, "mrr": 0, "p@1": 0, "recall": 0, "junk": 0, "ms": []}
    per = {}
    for q, rel in D["queries"].items():
        ranked, notices, ms = search(q, mode, rerank_url)
        assert not notices, (q, notices)
        m["ms"].append(ms)
        first = next((i for i, d in enumerate(ranked) if rel.get(d)), None)
        m["ndcg@5"] += ndcg(ranked, rel)
        m["mrr"] += 1 / (first + 1) if first is not None else 0
        m["p@1"] += 1 if ranked and rel.get(ranked[0]) else 0
        m["recall"] += sum(1 for d in rel if d in ranked) / len(rel)
        m["junk"] += sum(1 for d in ranked if not rel.get(d))
        per[q] = [D["todos"][int(d) - 1] for d in ranked[:3]]
    n = len(D["queries"])
    ms = sorted(m.pop("ms"))
    out = {k: round(v / n, 3) for k, v in m.items()}
    out["median_ms"] = round(ms[len(ms) // 2], 1)
    return out, per

if __name__ == "__main__":
    # args: label=rerank_url ... (an empty url: no reranking); env MIN_SIMS, MODES, OUT
    configs = [a.split("=", 1) for a in sys.argv[1:]]
    results = []
    for min_sim in [float(x) for x in os.environ.get("MIN_SIMS", "0.6").split(",")]:
        p = start(min_sim)
        try:
            for label, url in configs:
                for mode in os.environ.get("MODES", "text,semantic,hybrid").split(","):
                    m, per = score(mode, url)
                    results.append({"min_sim": min_sim, "mode": mode, "reranker": label, **m, "top3": per})
                    print(json.dumps({k: v for k, v in results[-1].items() if k != "top3"}), flush=True)
        finally:
            p.terminate(); p.wait()
    if os.environ.get("OUT"):
        json.dump(results, open(os.environ["OUT"], "w"), indent=1)
