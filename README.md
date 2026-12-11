# Laravel Go Todo

A small todo app to try out **[Laravel Go](https://github.com/laravel/go)** (beta, `go.laravel.com v0.3.0`) with a
**Vue 3 + Inertia** frontend, **SQLite** storage and a tiny **Docker** image.

![screenshot](screenshot.png)

## What's in it

The whole app is a handful of small, hand-written files:

```
main.go                          entry point (+ MIGRATE_ON_START for Docker)
bootstrap/app.go                 wires routes, Inertia, SQLite driver, migrations
routes/web.go, routes/api.go     URL → handler
handlers/todos/todos.go          web handlers: render the Vue page (Inertia), redirect back after changes
handlers/api/todos/todos.go      JSON API handlers under /api
requests/todos.go                validated input (StoreTodo, UpdateTodo), shared by both
models/todo.go                   the Todo struct + query scopes (Ordered, Completed)
database/migrations/migrations.go  the todos table
resources/views/app.html         root HTML template (Inertia mounts Vue here)
resources/resources.go           embeds that template into the binary
resources/js/app.ts              boots Vue + Inertia
resources/js/pages/Todos/Index.vue  the page: wires composables to components
resources/js/pages/Error.vue     error page (404/500)
resources/js/components/todos/   TodoForm, TodoList, TodoItem, TodoFooter
resources/js/composables/        useTodos (state + server actions), useTodoFilter, useInlineEdit
resources/js/types/todo.ts       Todo type, matching models/todo.go
tests/                           feature tests
```

Compared with the official `laravel/go` skeleton this drops users/auth, the example event/listener/command/
schedule/broadcast channel, services, seeders and factories, and the air hot-reload config. Sessions live in an
encrypted cookie, the cache in memory and jobs run inline, so SQLite holds only the `todos` table.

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
npm install && npm run build   # or `npm run dev` for Vite HMR + the Go server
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
