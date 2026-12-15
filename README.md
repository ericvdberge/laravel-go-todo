# Laravel Go Todo

A small todo app built with **[Laravel Go](https://github.com/laravel/go)** (beta), Vue 3 + Inertia, PostgreSQL +
pgvector and semantic search.

![screenshot](screenshot.png)

▶️ **[Watch the demo video](demo.mp4)** (real time, with sound): adding todos by typing and by voice, completing and reopening
them by voice, text, semantic and voice search, and the stats page.

▶️ **[Watch voice commands with background noise](demo-noise.mp4)** (real time, with sound): people talking and a fan,
~8 dB quieter than the speaker, with the page recording and Whisper transcribing.

## Setup

You only need **[Docker](https://docs.docker.com/get-docker/)** (Docker Desktop, or Docker Engine with the compose plugin).

```sh
git clone https://github.com/ericvdberge/laravel-go-todo.git
cd laravel-go-todo
docker compose up -d --build
```

Open **http://localhost:8000**.

The first start takes a few minutes, while the embedding model (~470 MB), the assistant model (~1 GB) and the speech
model (~190 MB) download from Hugging Face.
Until they're ready, search uses plain text matching and voice commands say the assistant is unavailable. Tables,
sample todos and the app key are created automatically.

- Stop: `docker compose down` · delete all data too: `docker compose down -v`
- Port in use? `APP_PORT=8001`, `DB_PORT=5433`, `EMBEDDING_PORT=8081`, `ASSISTANT_PORT=8083` or `SPEECH_PORT=8085`
  before `docker compose up`.

## Voice

Tap the mic on the todo page and say what you want: “remind me to check my email”, “I checked my email”, “oops, I didn't
call the dentist after all”, “forget about the pottery class”. First the speech becomes text:

- In Chrome, Edge and Safari, the browser's own speech recognition does it, as you talk.
- Other browsers record what you say, stop when you go quiet, and send the recording to the `speech` container, which
  transcribes it with Whisper (a Hugging Face model, in your browser's language). Firefox has no speech recognition of
  its own; Chromium, Brave and Opera have one that can't reach Google's speech service and fails with a “network”
  error. The first time that happens, the page switches to recording, and remembers it. This takes ~1–2 s longer.

Recording is made for background noise. The page records the microphone's own sound, without the browser's call
processing (which muffles speech and turns up hiss), and listens for the end of a sentence in the frequencies of
speech, measured against the noise around it; tap the mic to stop sooner. When Whisper isn't sure of what it heard
(a low average log-probability, or one word it guessed), the page says so and changes nothing. On test recordings,
steady hiss, voices clearly quieter than yours, a phone-quality microphone and fast speech work; a voice far from the
microphone, or people talking as loud as you, often doesn't. Whisper is sometimes sure of what it misheard: then the
worst that happened in the tests was a garbled new todo, as deletions need a todo close in meaning to what was said,
and an open todo isn't added twice.

Then:

1. The todos closest in meaning to what you said are looked up by their embeddings (pgvector).
2. A small local language model is shown those todos and calls one tool: `add_todo(title)`, `complete_todo(id)`,
   `reopen_todo(id)` or `delete_todo(id)`.
3. The app checks that a todo it would complete, reopen or delete is what you talked about: close in meaning (an
   embedding similarity of 0.4 or more) or sharing a word. The small model picks one of the todos it is shown even
   when the one you meant isn't on the list (“forget about the karate lessons” would delete “Renew the gym membership”).
4. The app runs it, and says what it did (and how long it took) under the form.

No phrases are hardcoded: the model decides what a sentence means, in English, Dutch or any language it speaks.

The app starts on this while you are still talking. When you pause for 0.4 s, the words so far go to `POST
/voice/plans`, which runs steps 1 and 2 and keeps the tool call it gets (for 30 s, changing nothing). The browser
takes a moment more to decide you have finished; if the final sentence is the one that was planned, step 3 uses that
tool call instead of asking the model again. A plan for words you went on from is cancelled.

The model is a Hugging Face model, like the embeddings: `ASSISTANT_MODEL` (default
[`unsloth/Qwen3-1.7B-GGUF:Q4_0`](https://huggingface.co/unsloth/Qwen3-1.7B-GGUF)) is downloaded on first start and
served by llama.cpp in the `assistant` container. The model takes ~1.5 s a command on three cores of a 2.3 GHz server
CPU; with the head start, a command is done ~2 s after you stop talking, instead of ~2.4 s. The app warms the model up
at start, so the first command is as quick as the rest. A bigger model, such as
`unsloth/Qwen3-4B-Instruct-2507-GGUF:Q4_0`, misreads fewer commands but takes twice as long. `ASSISTANT_URL` can point
at any OpenAI-compatible API with tool calling instead (Ollama, OpenAI). The mic on the search page searches by voice.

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
