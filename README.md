# Laravel Go Todo

A small todo app built with **[Laravel Go](https://github.com/laravel/go)** (beta), Vue 3 + Inertia, PostgreSQL +
pgvector and semantic search.

![screenshot](screenshot.png)

▶️ **[Watch the demo video](demo.mp4)** (with sound): adding todos by typing and by voice, completing and reopening
them by voice, text, semantic and voice search, and the stats page.

## Setup

You only need **[Docker](https://docs.docker.com/get-docker/)** (Docker Desktop, or Docker Engine with the compose plugin).

```sh
git clone https://github.com/ericvdberge/laravel-go-todo.git
cd laravel-go-todo
docker compose up -d --build
```

Open **http://localhost:8000**.

The first start takes a few minutes, while the embedding model (~470 MB) and the assistant model (~2.5 GB) download.
Until they're ready, search uses plain text matching and voice commands say the assistant is unavailable. Tables,
sample todos and the app key are created automatically.

- Stop: `docker compose down` · delete all data too: `docker compose down -v`
- Port in use? `APP_PORT=8001`, `DB_PORT=5433`, `EMBEDDING_PORT=8081` or `ASSISTANT_PORT=8083` before
  `docker compose up`.

## Voice

Tap the mic on the todo page and say what you want: “remind me to check my email”, “I checked my email”, “oops, I didn't
call the dentist after all”, “forget about the pottery class”. The browser turns speech into text (Chrome, Edge,
Safari). Then:

1. The todos closest in meaning to what you said are looked up by their embeddings (pgvector).
2. A small local language model, **Qwen3 4B Instruct** on llama.cpp (the `assistant` container), is shown those todos
   and calls one tool: `add_todo(title)`, `complete_todo(id)`, `reopen_todo(id)` or `delete_todo(id)`.
3. The app runs it, and says what it did under the form.

No phrases are hardcoded: the model decides what a sentence means, in English, Dutch or any language it speaks. It
answers in ~4 s on a 4-core CPU. `ASSISTANT_URL` can point at any OpenAI-compatible API with tool calling instead
(Ollama, OpenAI). The mic on the search page searches by voice.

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
