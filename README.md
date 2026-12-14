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

The first start takes a few minutes, while the embedding model (~470 MB) and the speech-to-text model (~2.4 GB)
download into `models/`. Until they're ready, search uses plain text matching and dictating says to try again in a
minute. Tables, sample todos and the app key are created automatically.

After that, the models run offline: they load from `models/` and the model servers never go online. To set up another
machine without downloading, copy the `models/` folder into its clone (it's not in git: ~3 GB).

- Stop: `docker compose down` · delete all data too: `docker compose down -v` (the models stay in `models/`)
- Port in use? `APP_PORT=8001`, `DB_PORT=5433`, `EMBEDDING_PORT=8081` or `TRANSCRIPTION_PORT=8091` before
  `docker compose up`.

## Dictating todos

Click the microphone next to the new-todo field, say the todo, and click again. The text lands in the field, so you can
correct it before you add it. The search page has the same button. Dutch, English and 23 other European languages are recognised without picking one.

<img src="docs/screenshots/dictate-todo.png" alt="A dictated todo in the new-todo field" width="450"> <img src="docs/screenshots/dictate-search.png" alt="A dictated search" width="450">

Speech is turned into text in its own container, like the embeddings: NVIDIA's
[Parakeet TDT 0.6B v3](https://huggingface.co/nvidia/parakeet-tdt-0.6b-v3) (as
[ONNX](https://huggingface.co/istupakov/parakeet-tdt-0.6b-v3-onnx)) behind
[speaches](https://github.com/speaches-ai/speaches), an OpenAI-compatible API. No audio leaves your machine.

On 150 Dutch test clips (4-core server CPU), Parakeet got 85% of the words of short todo phrases right and 90% of
real recorded speech, in about 0.3 s a phrase. Whisper base, which it replaced, got 54% and 61% in 0.6 s; Whisper
large-v3-turbo got 86% and 92%, but took 3.6 s.

- Any [speaches model](https://speaches.ai) works: `TRANSCRIPTION_MODEL=deepdml/faster-whisper-large-v3-turbo-ct2`
  for Whisper large-v3-turbo, say. A new model is downloaded into `models/` on the next `docker compose up`.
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
