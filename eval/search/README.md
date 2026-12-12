# Search evaluation

Does a reranker make search better? Measured on 40 realistic todos and 31 queries (`dataset.json`), each labelled
with which todos should match (2 = clearly relevant, 1 = partly relevant) before any results were seen. The
queries are what people type into a todo search: single words and short topics ("groceries", "car maintenance",
"things to renew"), not questions. `run.py` sends them through the real `/search` page and scores the rankings.

## Results (December 2026)

Embeddings: `BAAI/bge-small-en-v1.5`. Rerankers on CPU (2 threads), latency is the median of the whole request.

| Cutoff | Mode | Reranker | nDCG@5 | MRR | P@1 | Recall | Irrelevant shown | Latency |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| 0.6 | text | – | 0.210 | 0.258 | 0.258 | 0.184 | 0.0 | 1 ms |
| 0.6 | semantic | – | 0.702 | 0.806 | 0.806 | 0.662 | 0.5 | 13 ms |
| **0.6** | **hybrid** | **–** | **0.762** | **0.871** | **0.871** | **0.710** | **0.5** | **12 ms** |
| 0.6 | hybrid | ms-marco-TinyBERT-L-2-v2 (4M) | 0.727 | 0.806 | 0.742 | 0.710 | 0.5 | 16 ms |
| 0.6 | hybrid | ms-marco-MiniLM-L-2-v2 (16M) | 0.753 | 0.855 | 0.839 | 0.710 | 0.5 | 16 ms |
| 0.6 | hybrid | ms-marco-MiniLM-L-6-v2 (22M) | 0.757 | 0.855 | 0.839 | 0.710 | 0.5 | 20 ms |
| 0.6 | hybrid | bge-reranker-v2-m3 (568M) | 0.764 | 0.871 | 0.871 | 0.710 | 0.5 | 157 ms |
| 0.5 | hybrid | – | 0.855 | 0.933 | 0.903 | 0.918 | 6.3 | 13 ms |
| 0.5 | hybrid | ms-marco-MiniLM-L-6-v2 | 0.877 | 0.923 | 0.871 | 0.918 | 6.3 | 30 ms |
| 0.5 | hybrid | bge-reranker-v2-m3 | 0.838 | 0.871 | 0.774 | 0.918 | 6.3 | 322 ms |

Recall: the share of relevant todos shown at all. Irrelevant shown: per query. A reranker only reorders, so it
doesn't change those two.

**Reranking doesn't make this search better.** At the default cutoff, no reranker beats hybrid search on its own:
the small ones are slightly worse, and the large one ties at 13× the latency. They mostly reshuffle todos that were
already relevant ("car" → "Wash the car" vs "Change car oil" first), with wins and losses cancelling out.

**Nor as a filter.** Instead of reordering, a reranker could drop low-scoring candidates found with a looser
cutoff (`cutoff.py`: candidates at 0.5, then a reranker score cutoff). The `ms-marco` models can't do it: trained
on web question → passage pairs, they give topical matches near-zero scores ("groceries" → "Buy milk": 0.0003), so
even a 0.001 cutoff loses half the relevant todos. `bge-reranker-v2-m3` at 0.001 gives recall 0.83 with 1.4
irrelevant per query, a little better than the embedding cutoff alone (0.55: recall 0.76, 1.9 irrelevant), but
not for a 2.2 GB model and 160–320 ms per search.

**What matters is the similarity cutoff** (`SEARCH_MIN_SIMILARITY`), which trades recall against irrelevant
results:

| Cutoff | Recall (hybrid) | Irrelevant shown |
| --- | --- | --- |
| 0.5 | 0.92 | 6.3 |
| 0.55 | 0.76 | 1.9 |
| 0.6 (default) | 0.71 | 0.5 |
| 0.65 | 0.49 | 0.2 |
| 0.7 | 0.41 | 0.0 |

Not measured: `BAAI/bge-reranker-base`, the reranker in docker-compose.yml, which couldn't be downloaded where
this ran; `bge-reranker-v2-m3`, the larger model from the same family, is the closest stand-in. Rerankers may do
better with longer todo text (descriptions, notes) or question-like queries; rerun this when the data changes.

## Running it

`serve.py` serves real models with the API of text-embeddings-inference (`/v1/embeddings` on 8080, `/rerank` on one
port per reranker). It needs Python with `torch` and `sentence-transformers`, and model folders under `/models`
(any Hugging Face or sentence-transformers download; e.g. the `semitechnologies/reranker-transformers` images on
Docker Hub contain them in `/app/models/model`):

```sh
python serve.py 8081=ms-marco-MiniLM-L-6-v2 8082=bge-reranker-v2-m3   # bge-small-en-v1.5 must be /models/bge-small
```

Then load the todos into a fresh database and embed them, and run the queries against the app:

```sh
go build -o app . && ./app migrate:fresh --force
python eval/search/load.py | psql "$DATABASE_URL"
./app search:import Todo
MIN_SIMS=0.5,0.6 MODES=text,semantic,hybrid python eval/search/run.py none= minilm=http://127.0.0.1:8081
python eval/search/cutoff.py minilm=8081   # reranker as a filter
```

Each line of output is one configuration's averages; `OUT=results.json` also saves the top 3 of every query.

The app no longer reranks (because of these results), so `run.py` applies a reranker itself: it reorders each
results page by the reranker's scores, as the app's reranking step did; the latency then includes that call.
