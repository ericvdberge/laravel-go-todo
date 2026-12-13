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

The first start takes a few minutes, while the embedding model (~470 MB) and the speech-to-text model (~145 MB)
download. Until they're ready, search uses plain text matching and dictating says to try again in a minute. Tables,
sample todos and the app key are created automatically.

- Stop: `docker compose down` · delete all data too: `docker compose down -v`
- Port in use? `APP_PORT=8001`, `DB_PORT=5433`, `EMBEDDING_PORT=8081` or `TRANSCRIPTION_PORT=8091` before
  `docker compose up`.

## Dictating todos

Click the microphone next to the new-todo field, say the todo, and click again. The text lands in the field, so you can
correct it before you add it. Pick the language next to the button (NL, EN or Auto). Naming it works better than Auto
for a clip of a few words.

Speech is turned into text in its own container, like the embeddings: the multilingual Whisper base model
(`Systran/faster-whisper-base`, ~145 MB, about a second for a short clip on a CPU) behind
[speaches](https://github.com/speaches-ai/speaches), an OpenAI-compatible API. No audio leaves your machine.

- Better Dutch: `TRANSCRIPTION_MODEL=Systran/faster-whisper-small docker compose up -d` (~480 MB, 2–3× slower).
- OpenAI instead of the container: set `TRANSCRIPTION_URL`, `TRANSCRIPTION_MODEL=whisper-1` and
  `TRANSCRIPTION_API_KEY` (see `.env.example`).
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
