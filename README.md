# Laravel Go Todo

A small todo app to try out **[Laravel Go](https://github.com/laravel/go)** (beta, `go.laravel.com v0.3.0`) with a
**Vue 3 + Inertia** frontend, **PostgreSQL** (or SQLite) storage and a tiny **Docker** image.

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
models/todo.go                   the Todo struct + query scopes (Ordered, Completed)
database/migrations/migrations.go  the todos table
resources/views/app.html         root HTML template (Inertia mounts Vue here)
resources/resources.go           embeds that template into the binary
resources/js/app.ts              boots Vue + Inertia
resources/js/layouts/AppLayout.vue  persistent layout with the <Link> nav (stays mounted between pages)
resources/js/pages/Todos/Index.vue  the todo page: wires composables to components
resources/js/pages/Stats/Index.vue  stats page (second page, to show client-side navigation)
resources/js/pages/Error.vue     error page (404/500)
resources/js/components/todos/   TodoForm, TodoList, TodoItem, TodoFooter
resources/js/composables/        useTodos (state + server actions), useTodoFilter, useInlineEdit
resources/js/types/todo.ts       Todo type, matching models/todo.go
tests/                           feature tests
```

Compared with the official `laravel/go` skeleton this drops users/auth, the example event/listener/command/
schedule/broadcast channel, services, seeders and factories, and the air hot-reload config. Sessions live in an
encrypted cookie, the cache in memory and jobs run inline, so the database holds only the `todos` table.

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
| GET | `/stats` | stats page |

The nav links are Inertia `<Link>`s: clicking one fetches the next page's props as JSON and swaps the Vue page
in place, without a full reload. There's no client-side router; Go's routes are the only routes.

## Run locally

Needs Go 1.27+ and Node 22+.

```sh
docker compose up -d postgres  # PostgreSQL on 127.0.0.1:5432 (or switch DATABASE_URL to SQLite in .env)
cp .env.example .env
go run . key:generate
go run . migrate
npm install && npm run build   # or `npm run dev` for Vite HMR + the Go server
go run .                       # http://localhost:8000
go test ./...                  # fast, on in-memory SQLite
# the same tests on PostgreSQL (the user needs CREATEDB: tests use todo_test_1, todo_test_2, ...)
TEST_DATABASE_URL='postgres://todo:todo@127.0.0.1/todo?sslmode=disable' go test ./...
```

## Docker

```sh
docker compose up --build      # http://localhost:8000
```

That starts a `postgres:17-alpine` container (data in the `postgres-data` volume, published on 127.0.0.1:5432, or `DB_PORT`), waits for its
healthcheck, then the app, which migrates on start. Nothing to configure: compose ships a fixed development `APP_KEY`.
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
