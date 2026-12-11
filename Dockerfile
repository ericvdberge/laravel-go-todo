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
 && mkdir -p /out/storage/app/public /out/storage/app/private \
             /out/storage/framework/sessions /out/storage/logs /out/tmp

# ---- 3. Runtime: nothing but the binary, public assets and storage ---------
FROM scratch
WORKDIR /app
ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    DATABASE_URL=sqlite:storage/database.sqlite \
    SESSION_DRIVER=database \
    CACHE_STORE=database \
    QUEUE_CONNECTION=sync \
    MIGRATE_ON_START=true \
    TMPDIR=/tmp
COPY --from=app --chown=65532:65532 --chmod=1777 /out/tmp /tmp
COPY --from=app --chown=65532:65532 /out/storage ./storage
COPY --from=assets /src/public ./public
COPY --from=app /out/app ./app
USER 65532:65532
VOLUME ["/app/storage"]
EXPOSE 8000
ENTRYPOINT ["/app/app"]
