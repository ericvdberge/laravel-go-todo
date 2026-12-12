# Laravel Go Todo

A small todo app to try out **[Laravel Go](https://github.com/laravel/go)** (beta, `go.laravel.com v0.3.0`) with a
**Vue 3 + Inertia** frontend, **PostgreSQL + pgvector** (or SQLite) storage, text + semantic search, and a tiny **Docker** image.

![screenshot](screenshot.png)

## Quick start

All you need is **[Docker](https://docs.docker.com/get-docker/)** with Compose v2 (Docker Desktop on macOS/Windows,
or Docker Engine + the compose plugin on Linux). No Go, Node, `.env` file or database to install.

```sh
git clone https://github.com/ericvdberge/laravel-go-todo.git
cd laravel-go-todo
docker compose up -d --build
```

Then open **http://localhost:8000**.

That's it. On the first start the app creates its tables, adds a few sample todos and generates its own encryption
key. Data and key live in Docker volumes, so they survive restarts.

**First start takes a few minutes.** Docker builds the app and downloads PostgreSQL and the embedding model
(~470 MB, for semantic search). The todo list works as soon as the app is up. Until the model has loaded, `/search`
shows a notice and returns plain text matches. After that it switches to semantic search by itself, with no restart.

Works on Intel/AMD and ARM (Apple Silicon) machines.

### Everyday commands

| | |
| --- | --- |
| `docker compose ps` | what's running |
| `docker compose logs -f app` | follow the app's logs (`embeddings` to watch the model download) |
| `docker compose down` | stop everything (your todos are kept) |
| `docker compose down -v` | stop and **delete all data**: todos, key, downloaded model |
| `git pull && docker compose up -d --build` | update to the latest version |

### Troubleshooting

- **`port is already allocated` / `address already in use`**: something on your machine already uses one of the
  ports compose publishes. Pick other ones (on Windows PowerShell, set them with `$env:APP_PORT=8001` first):

  | Port | What | Change with |
  | --- | --- | --- |
  | 8000 | the app | `APP_PORT=8001 docker compose up -d` (then open http://localhost:8001) |
  | 5432 | PostgreSQL (localhost only), e.g. clashes with a local Postgres | `DB_PORT=5433 docker compose up -d` |
  | 8080 | the embedding model (localhost only) | `EMBEDDING_PORT=8081 docker compose up -d` |

  Or put them in a `.env` file next to `docker-compose.yml` (e.g. `DB_PORT=5433`) so you don't have to repeat them.
- **`docker-compose: command not found`, or errors about `--chmod`**: use `docker compose` (with a space).
  The old Python `docker-compose` v1 is no longer supported by Docker and can't build this image.
- **Search says semantic search is unavailable**: the model is still downloading or loading. Check with
  `docker compose logs embeddings`. It's ready once that log says `Ready`.
- **Start over with a clean database**: `docker compose down -v && docker compose up -d --build`.

### Running it publicly

The defaults are for your own machine. For anything reachable by others, set your own database password (in a
`.env` file or the shell). The app key is already random per install.

```sh
DB_PASSWORD=something-long docker compose up -d --build
```

Set it before the first start. PostgreSQL only reads it when it creates the `postgres-data` volume.

## What's in it

The whole app is a handful of small, hand-written files:

```
main.go, startup.go              entry point, and the Docker start-up steps (key, migrate, seed, embed)
bootstrap/app.go                 wires routes, Inertia, SQLite + PostgreSQL drivers, migrations
routes/web.go                    URL → handler
handlers/todos/todos.go          Get/Post/Patch/Delete handlers: render the Vue page (Inertia), redirect back after changes
handlers/todos/dtos.go           validated input (todoPostDto, todoPatchDto)
handlers/stats/stats.go          Get: counts for the stats page
handlers/search/search.go        Get: the search page (text, semantic or hybrid; falls back to text)
handlers/search/dtos.go          its query string (searchGetDto)
services/embedder.go             embeds titles and queries with the OpenAI Go SDK (any OpenAI-compatible server)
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
docker/embeddings/Dockerfile     picks the embedding model image for your CPU (amd64/arm64)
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

Whenever a todo's title is created or changed, Laravel embeds it through `services.Embedder` and stores the vector
in `todos.embedding` (`vector(384)`). Laravel Go doesn't call embedding providers itself, so the embedder uses the
official OpenAI Go SDK, which talks to any OpenAI-compatible server (`EMBEDDING_URL`, `EMBEDDING_MODEL`, optional
`EMBEDDING_API_KEY`). Docker compose runs one, the `embeddings` service: Hugging Face's text-embeddings-inference
with `sentence-transformers/paraphrase-multilingual-MiniLM-L12-v2` (384 dimensions, ~470 MB, CPU), which is multilingual: a Dutch
query finds English todos and the other way around. Ollama or OpenAI itself work too.

- Todos created before the embedding column existed (or while the model was down) have no embedding yet:
  the app embeds them in the background on start (`EMBED_ON_START`, in Docker), or run
  `go run . search:import Todo` (or `docker compose run --rm app search:import Todo`) to embed them all.
- If the embeddings service is unreachable, or the database is SQLite (no vectors), the page says so and shows
  text matches instead.
- Semantic matches need a cosine similarity of at least `minSimilarity` (0.6, in `handlers/search/search.go`).
  Every model spreads its scores differently: raise it if unrelated todos show up, lower it if related ones don't.
  Measured on 31 labelled queries with this model, 0.6 with hybrid search worked best; cross-encoder rerankers on
  top (small and large) didn't improve the results, so the app doesn't rerank.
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
| GET | `/search?q=…&mode=hybrid\|semantic\|text` | search page |
| GET | `/stats` | stats page |

The nav links are Inertia `<Link>`s: clicking one fetches the next page's props as JSON and swaps the Vue page
in place, without a full reload. There's no client-side router; Go's routes are the only routes.

## Develop locally (Go and Node on your machine)

For working on the code: Go and Vite on your machine, PostgreSQL and the model from compose. Needs Go 1.27+ and Node 22+.

```sh
docker compose up -d postgres embeddings  # PostgreSQL + pgvector on :5432, the embedding model on :8080
                                          # (or set DATABASE_URL to SQLite in .env: no semantic search)
cp .env.example .env                      # optional: the first `go run .` creates it and fills in APP_KEY
go run . migrate
npm install && npm run build   # or `npm run dev` for Vite HMR + the Go server
go run .                       # http://localhost:8000
go test ./...                  # fast, on in-memory SQLite (semantic search tests skip)
# the same tests on PostgreSQL + pgvector, semantic search included (the user needs CREATEDB: tests use
# todo_test_1, todo_test_2, ...). Tests never call the real model: tests/embeddings.go is a fake embedder.
TEST_DATABASE_URL='postgres://todo:todo@127.0.0.1/todo?sslmode=disable' go test ./...
```

## How the Docker setup works

`docker compose up` starts three containers:

| Service | What | Data |
| --- | --- | --- |
| `app` | this app, built from `Dockerfile` | the generated `APP_KEY` in the `app-storage` volume |
| `postgres` | `pgvector/pgvector:pg17` (PostgreSQL 17 + pgvector) | `postgres-data` volume |
| `embeddings` | Hugging Face text-embeddings-inference (see [Search](#search)) | the model, in the `embeddings-models` volume |

The app waits for Postgres's healthcheck, then (because the image has no shell to run a start script) `main.go` and
`startup.go` do the setup in-process: `MIGRATE_ON_START` runs migrations, `SEED_ON_START` adds sample todos to an
empty table, `EMBED_ON_START` embeds todos without an embedding in the background, retrying until the model is up,
and `APP_KEY_FILE` creates a random key on first start. An `APP_KEY` in the environment (or `.env`) wins over that.

The text-embeddings-inference CPU image isn't multi-arch (amd64 and arm64 are separate tags), so the `embeddings`
service builds `docker/embeddings/Dockerfile`, which does nothing but pick the tag for your machine's CPU.

Without compose, the image also runs on its own, on SQLite (no semantic search):

```sh
docker build -t laravel-go-todo .
docker run -p 8000:8000 -e DATABASE_URL=sqlite:database/database.sqlite \
  -v todo-data:/app/database -v todo-storage:/app/storage laravel-go-todo
```

The app's `Dockerfile` has three stages: Node builds the assets, Go builds a static stripped binary (`CGO_ENABLED=0 -ldflags="-s -w"`), and the
final image is `FROM scratch` with only the binary, `public/`, and empty `database/` (for SQLite) and `storage/` (for
the key) folders to mount volumes on. It runs as a non-root user.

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
