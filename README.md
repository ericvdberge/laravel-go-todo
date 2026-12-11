# Laravel Go Todo

A small todo app to try out **[Laravel Go](https://github.com/laravel/go)** (beta, `go.laravel.com v0.3.0`) with a
**Vue 3 + Inertia** frontend, **SQLite** storage and a tiny **Docker** image.

![screenshot](screenshot.png)

## What's in it

| Piece | Where |
| --- | --- |
| Migration (`todos` table) | `database/migrations/2026_12_11_000000_create_todos_table.go` |
| Model | `models/todo.go` |
| Validation (form structs + rules) | `handlers/todos/forms.go` |
| Handlers (Inertia pages + JSON API) | `handlers/todos/todos.go` |
| Routes | `routes/web.go`, `routes/api.go` |
| Vue page | `resources/js/pages/Todos/Index.vue` |
| Feature tests | `tests/feature/todos_test.go` |

Started from the official `laravel/go` skeleton, with two swaps:

- **Postgres → SQLite**: `bootstrap/app.go` registers `sqlite.Driver` (pure Go, `modernc.org/sqlite`, no CGO) and
  `DATABASE_URL=sqlite:storage/database.sqlite`.
- **React → Vue 3**: `@inertiajs/vue3`, `@vitejs/plugin-vue`, and plain Vite 8 instead of Vite+.

### Routes

Web (Inertia, session + CSRF):

| Method | Path | |
| --- | --- | --- |
| GET | `/` | list page |
| POST | `/todos` | create |
| PATCH | `/todos/{todo}` | update title and/or `completed` |
| DELETE | `/todos/{todo}` | delete |
| DELETE | `/todos` | clear completed |

JSON API: `GET/POST /api/todos`, `GET/PATCH/DELETE /api/todos/{todo}`.

```sh
curl -X POST localhost:8000/api/todos -H 'content-type: application/json' -d '{"title":"Hi"}'
curl -X PATCH localhost:8000/api/todos/1 -H 'content-type: application/json' -d '{"completed":true}'
```

## Run locally

Needs Go 1.27+ and Node 22+.

```sh
cp .env.example .env
go run . key:generate
go run . migrate
npm install && npm run build   # or `npm run dev` for Vite HMR + air
go run .                       # http://localhost:8000
go test ./...
```

## Docker

```sh
docker build -t laravel-go-todo .
KEY=$(docker run --rm laravel-go-todo key:generate --show)
docker run -p 8000:8000 -e APP_KEY="$KEY" -v todo-storage:/app/storage laravel-go-todo
# or: APP_KEY=$KEY docker compose up --build
```

Three stages: Node builds the assets, Go builds a static stripped binary (`CGO_ENABLED=0 -ldflags="-s -w"`), and the
final image is `FROM scratch` with only the binary, `public/` and an empty `storage/`. It runs as a non-root user,
and `MIGRATE_ON_START=true` (a few lines in `main.go`) runs migrations before serving, because there's no shell.

### How small is it?

| | |
| --- | --- |
| Image, compressed (what gets pushed/pulled) | **13.7 MB** |
| Image, on disk | 50.9 MB |
| Go binary (stripped) | 36.9 MB |
| Frontend assets (`public/`) | 0.24 MB |
| Memory at idle | ~5 MiB |

Most of the binary is the framework's batteries (queues, mail, OpenTelemetry, Redis, Postgres and gRPC clients, etc.)
plus the pure-Go SQLite engine. For comparison, a typical `php:8.x-fpm` + nginx Laravel image is a few hundred MB.
