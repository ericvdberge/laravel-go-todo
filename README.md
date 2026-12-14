# Laravel Go Todo

A small todo app built with **[Laravel Go](https://github.com/laravel/go)** (beta), Vue 3 + Inertia, PostgreSQL +
pgvector and semantic search.

![screenshot](screenshot.png)

▶️ **[Watch the demo video](demo.mp4)** (73 s, with sound): adding todos by typing and by voice, completing them by
voice, text, semantic and voice search, and the stats page.

## Voice

Tap the mic on the todo page and talk (Chrome, Edge and Safari; the browser does the speech recognition):

| Say | Does |
| --- | --- |
| “Buy milk”, “Remind me to call mom”, “I need to …” | Adds the todo |
| “Complete buy milk”, “Mark the dentist as done”, “Check off …” | Completes the open todo that means the same |
| “I checked my email”, “I paid the electricity bill”, “I did …” | Completes it too: it finds “Check my email” by meaning |
| “Reopen …”, “Mark … as not done” · “Delete …” | Reopens · deletes it |

The server (`handlers/voice`) parses the sentence and finds the todo by its embedding, or by shared words when
semantic search is unavailable. The mic on the search page searches by voice.

## Setup

You only need **[Docker](https://docs.docker.com/get-docker/)** (Docker Desktop, or Docker Engine with the compose plugin).

```sh
git clone https://github.com/ericvdberge/laravel-go-todo.git
cd laravel-go-todo
docker compose up -d --build
```

Open **http://localhost:8000**.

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
