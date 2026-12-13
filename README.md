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

Open **http://localhost:8000**.

The first start takes a few minutes, while the embedding model (~470 MB) downloads. Until it's ready, search uses
plain text matching. Tables, sample todos and the app key are created automatically. The first `--build` also
compiles the speech-to-text server (about a minute).

- Stop: `docker compose down` · delete all data too: `docker compose down -v`
- Port in use? `APP_PORT=8001`, `DB_PORT=5433`, `EMBEDDING_PORT=8081` or `TRANSCRIPTION_PORT=8091` before
  `docker compose up`.

## Dictating todos

Click the microphone next to the new-todo field, say the todo, and click again. The text lands in the field, so you can
correct it before you add it. Pick the language next to the button (NL, EN or Auto). Naming it works better than Auto
for a clip of a few words.

Speech is turned into text by [whisper.cpp](https://github.com/ggml-org/whisper.cpp) in its own container
(`transcription`, built from `docker/transcription`), so no audio leaves your machine. It uses the multilingual Whisper
base model (~80 MB, downloaded on first start), which takes about a second for a short clip on a CPU.

- Better Dutch: `WHISPER_MODEL=small-q8_0 docker compose up -d` (~250 MB, 2–3× slower).
- The browser only allows the microphone on `localhost` or over HTTPS, not on a plain `http://` LAN address.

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
