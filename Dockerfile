# syntax=docker/dockerfile:1

# ---- 1. Frontend: build the Vue/Inertia assets into public/build -----------
FROM node:22-alpine AS assets
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
RUN npm run build

# ---- 2. Backend: a static Go binary (the SQLite driver is pure Go, no CGO) --
FROM golang:1.27-alpine AS app
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/app . \
 && mkdir -p /out/database \
             /out/storage \
             /out/tmp

# ---- 3. Runtime: nothing but the binary and public assets ------------------
# DATABASE_URL defaults to the `postgres` service of docker-compose.yml. For SQLite
# instead, set DATABASE_URL=sqlite:database/database.sqlite and mount /app/database.
FROM scratch
WORKDIR /app
ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    DATABASE_URL=postgres://todo:todo@postgres:5432/todo?sslmode=disable \
    EMBEDDING_URL=http://embeddings/v1 \
    TRANSCRIPTION_URL=http://transcription:8000/v1 \
    SESSION_DRIVER=cookie \
    CACHE_STORE=memory \
    QUEUE_CONNECTION=sync \
    MIGRATE_ON_START=true \
    SEED_ON_START=true \
    EMBED_ON_START=true \
    INSTALL_TRANSCRIPTION_MODEL_ON_START=true \
    APP_KEY_FILE=/app/storage/app_key \
    TMPDIR=/tmp
COPY --from=app --chown=65532:65532 --chmod=1777 /out/tmp /tmp
COPY --from=app --chown=65532:65532 /out/database ./database
# APP_KEY_FILE lives here: mount a volume so the generated key survives restarts.
COPY --from=app --chown=65532:65532 /out/storage ./storage
COPY --from=assets /src/public ./public
COPY --from=app /out/app ./app
USER 65532:65532
EXPOSE 8000
ENTRYPOINT ["/app/app"]
