# Laravel Go Todo

A small todo app built with **[Laravel Go](https://github.com/laravel/go)** (beta), Vue 3 + Inertia, PostgreSQL +
pgvector and semantic search.

![screenshot](screenshot.png)

## Setup

You only need **[Docker](https://docs.docker.com/get-docker/)** (Docker Desktop, or Docker Engine with the compose plugin).

```sh
git clone https://github.com/ericvdberge/laravel-go-todo.git
cd laravel-go-todo
docker compose up -d --build
```

Open **http://localhost:8000**. Works on Intel/AMD and Apple Silicon.

The first start takes a few minutes, while the embedding model (~470 MB) downloads. Until it's ready, search uses
plain text matching. Tables, sample todos and the app key are created automatically.

- Stop: `docker compose down` · delete all data too: `docker compose down -v`
- Port in use? `APP_PORT=8001`, `DB_PORT=5433` or `EMBEDDING_PORT=8081` before `docker compose up`.

## Image size

| | |
| --- | --- |
| Image, compressed (what gets pushed/pulled) | **13.6 MB** |
| Image, on disk | 50.2 MB |
| Go binary (stripped) | 36.3 MB |
| Frontend assets | 0.26 MB |
| Memory at idle / after 5,000 requests | ~5 MiB / ~10 MiB |

The final image is `FROM scratch`: just a static Go binary and the built frontend. A typical PHP Laravel image
(`php-fpm` + nginx) is a few hundred MB.
