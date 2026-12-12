# Laravel Go Todo

A small todo app to try out **[Laravel Go](https://github.com/laravel/go)** (beta, `go.laravel.com v0.3.0`) with a
**Vue 3 + Inertia** frontend, **PostgreSQL + pgvector** (or SQLite) storage, text + semantic search with a reranker, and a tiny **Docker** image.

![screenshot](screenshot.png)

## What's in it

The whole app is a handful of small, hand-written files:

```
main.go                          entry point (+ MIGRATE_ON_START for Docker)
bootstrap/app.go                 wires routes, Inertia, SQLite + PostgreSQL drivers, migrations
routes/web.go                    URL → handler
handlers/todos/todos.go          Get/Post/Patch/Delete handlers: render the Vue page (Inertia), redirect back after changes
handlers/todos/dtos.go           validated input (todoPostDto, todoPatchDto)
handlers/stats/stats.go          Get: counts for the stats page
handlers/search/search.go        Get: the search page (text, semantic or hybrid, then reranked; falls back to text)
handlers/search/dtos.go          its query string (searchGetDto)
services/embedder.go             calls the embedding model (OpenAI-compatible /v1/embeddings)
services/reranker.go             calls the reranker model (text-embeddings-inference /rerank)
services/services.go             Services, built once at startup: holds the Reranker
models/todo.go                   the Todo struct, its search tags + query scopes (Ordered, Completed)
database/migrations/migrations.go  the todos table, and its pgvector embedding column
resources/views/app.html         root HTML template (Inertia mounts Vue here)
resources/resources.go           embeds that template into the binary
resources/js/app.ts              boots Vue + Inertia
resources/js/layouts/AppLayout.vue  persistent layout with the <Link> nav (stays mounted between pages)
resources/js/pages/Todos/Index.vue  the todo page: wires composables to components
resources/js/pages/Stats/Index.vue  stats page (second page, to show client-side navigation)
resources/js/pages/Search/Index.vue search page: search-as-you-type, mode switch, results you can tick/edit
resources/js/pages/Error.vue     error page (404/500)
resources/js/components/todos/   TodoForm, TodoList, TodoItem, TodoFooter
resources/js/composables/        useTodos (state + server actions), useTodoFilter, useInlineEdit
resources/js/types/todo.ts       Todo type, matching models/todo.go
tests/                           feature tests
```

Compared with the official `laravel/go` skeleton this drops users/auth, the example event/listener/command/
schedule/broadcast channel, seeders and factories, and the air hot-reload config. Sessions live in an
encrypted cookie, the cache in memory and jobs run inline, so the database holds only the `todos` table.

### Search

`/search` searches todo titles three ways, with Laravel Go's `search` package on its `database` engine (no
search service: it queries the `todos` table):

| Mode | How | "groceries" finds "Buy milk"? |
| --- | --- | --- |
| **Text** | case-insensitive substring match on the title (`search:"text"`) | no |
| **Semantic** | cosine similarity between the query's embedding and each title's, in pgvector (HNSW index) | yes |
| **Hybrid** (default) | both rankings fused (reciprocal rank fusion) | yes, and exact words still rank high |

Then, unless you untick **Rerank**, the candidates (at most 50) are reordered by a **reranker**: a cross-encoder
model (`BAAI/bge-reranker-base`, the `reranker` compose service, `RERANK_URL`) that reads the query and each title
together and scores how well the title answers it. That's more accurate than comparing two separately computed
embeddings, but costs a model call per search, which is why it only reorders what the search already found: it
changes the order, never which todos match. With `RERANK_URL` empty, reranking is off; if the reranker is
unreachable, the page says so and keeps the search's own order.

Whenever a todo's title is created or changed, Laravel embeds it through `services.Embedder` and stores the vector
in `todos.embedding` (`vector(384)`). The embedder calls any OpenAI-compatible `/v1/embeddings` endpoint
(`EMBEDDING_URL`, `EMBEDDING_MODEL`, optional `EMBEDDING_API_KEY`); docker compose runs one, the `embeddings`
service: Hugging Face's text-embeddings-inference with `BAAI/bge-small-en-v1.5` (384 dimensions, ~130 MB, CPU).

- Todos created before the embedding column existed (or while the model was down) have no embedding yet:
  `go run . search:import Todo` (or `docker compose run --rm app search:import Todo`) embeds them all.
- If the embeddings service is unreachable, or the database is SQLite (no vectors), the page says so and shows
  text matches instead.
- Semantic matches need a cosine similarity of at least `SEARCH_MIN_SIMILARITY` (0.6). Every model spreads its
  scores differently: raise it if unrelated todos show up, lower it if related ones don't.
- `eval/search/` measures all this on 40 labelled todos and 31 queries with the real models. Hybrid search at 0.6
  turned out best; no reranker improved it (small or large), so reranking is worth it only if your data differs.
- Another embedding model must return 384 dimensions, or change `models.EmbeddingDimensions` and the migration
  (then `migrate:fresh` and `search:import Todo`).

### SQLite or PostgreSQL

PostgreSQL is the default. Both drivers are compiled in and the `DATABASE_URL` scheme picks one:
`postgres://todo:todo@127.0.0.1:5432/todo?sslmode=disable` (in `.env.example`) or `sqlite:database/database.sqlite`
for a file with no server. The migration and queries are the same for both.

### Routes

There is no separate JSON API: the Vue page talks to Go through Inertia (session + CSRF).

| Method | Path | |
| --- | --- | --- |
| GET | `/` | list page |
| POST | `/todos` | create |
| PATCH | `/todos/{todo}` | update title and/or `completed` |
| DELETE | `/todos/{todo}` | delete |
| DELETE | `/todos` | clear completed |
| GET | `/search?q=…&mode=hybrid\|semantic\|text&rerank=1\|0` | search page |
| GET | `/stats` | stats page |

The nav links are Inertia `<Link>`s: clicking one fetches the next page's props as JSON and swaps the Vue page
in place, without a full reload. There's no client-side router; Go's routes are the only routes.

## Run locally

Needs Go 1.27+ and Node 22+.

```sh
docker compose up -d postgres embeddings reranker  # PostgreSQL + pgvector on :5432, the models on :8080 and :8081
                                          # (or switch DATABASE_URL to SQLite in .env: no semantic search)
cp .env.example .env
go run . key:generate
go run . migrate
npm install && npm run build   # or `npm run dev` for Vite HMR + the Go server
go run .                       # http://localhost:8000
go test ./...                  # fast, on in-memory SQLite (semantic search tests skip)
# the same tests on PostgreSQL + pgvector, semantic search included (the user needs CREATEDB: tests use
# todo_test_1, todo_test_2, ...). Tests never call the real models: tests/embeddings.go fakes them.
TEST_DATABASE_URL='postgres://todo:todo@127.0.0.1/todo?sslmode=disable' go test ./...
```

## Docker

```sh
docker compose up --build      # http://localhost:8000
```

That starts a `pgvector/pgvector:pg17` container (PostgreSQL 17 with pgvector; data in the `postgres-data` volume,
published on 127.0.0.1:5432, or `DB_PORT`), the `embeddings` container (the model is downloaded on first start into
the `embeddings-models` volume; published on 127.0.0.1:8080, or `EMBEDDING_PORT`), the `reranker` container
(likewise, `reranker-models`, 127.0.0.1:8081 or `RERANK_PORT`), waits for Postgres's healthcheck, then the app,
which migrates on start. Until the models have loaded, search falls back to text and to no reranking.

Upgrading from the earlier `postgres:17-alpine` setup keeps the `postgres-data` volume (same major version). If
Postgres complains about it (e.g. a collation version warning, alpine vs. Debian), the simplest fix for dev data is
`docker compose down -v`. Then embed the existing todos once: `docker compose run --rm app search:import Todo`. Nothing to configure: compose ships a fixed development `APP_KEY`.
For anything public, set your own `APP_KEY` (in `.env` or the shell) and `DB_PASSWORD`:

```sh
APP_KEY=$(docker compose run --rm --no-deps app key:generate --show) DB_PASSWORD=... docker compose up -d
```

Without compose, the image still runs on SQLite:

```sh
docker build -t laravel-go-todo .
KEY=$(docker run --rm laravel-go-todo key:generate --show)
docker run -p 8000:8000 -e APP_KEY="$KEY" -e DATABASE_URL=sqlite:database/database.sqlite \
  -v todo-data:/app/database laravel-go-todo
```

Three stages: Node builds the assets, Go builds a static stripped binary (`CGO_ENABLED=0 -ldflags="-s -w"`), and the
final image is `FROM scratch` with only the binary, `public/` and an empty `database/` folder for when you run it on SQLite (mount a volume there). It runs as a non-root user,
and `MIGRATE_ON_START=true` (a few lines in `main.go`) runs migrations before serving, because there's no shell.

### How small is it?

| | |
| --- | --- |
| Image, compressed (what gets pushed/pulled) | **13.6 MB** |
| Image, on disk | 50.2 MB |
| Go binary (stripped) | 36.3 MB |
| Frontend assets (`public/`) | 0.26 MB |
| Memory at idle / after 5,000 requests | ~5 MiB / ~10 MiB |

#### Why no UPX or zstd?

Both were measured in Docker against this image:

| | Plain (this Dockerfile) | zstd layers | UPX-packed binary |
| --- | --- | --- | --- |
| Download | 13.6 MB | 12.1 MB | 9.8 MB |
| On disk | 50.2 MB | 48.7 MB | 19.9 MB |
| `docker run` until ready | ~0.3–0.45 s | ~0.25 s | ~1.5–1.8 s |
| Memory idle / under load | 5 / 10 MiB | 5 / 10 MiB | 39 / 45 MiB |

UPX unpacks the whole binary into memory on every start, so it can't be loaded lazily from disk or shared
between containers: ~35 MiB more per container and over a second slower to start. zstd only shrinks the
download by ~1.5 MB, because Docker's zstd encoder tops out around zstd level 11 and registries gzip layers anyway.

Most of the binary is the framework's batteries (queues, mail, OpenTelemetry, Redis, Postgres and gRPC clients, etc.)
plus the pure-Go SQLite engine. For comparison, a typical `php:8.x-fpm` + nginx Laravel image is a few hundred MB.
