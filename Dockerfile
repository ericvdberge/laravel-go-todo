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
# -s -w drops the symbol and debug tables; UPX then packs the ~36 MB binary
# to roughly a quarter of that. It unpacks itself in memory at start-up, which
# costs a few hundred milliseconds once per container start.
FROM golang:1.27-alpine AS app
RUN apk add --no-cache upx
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/app . \
 && upx --best --lzma /out/app \
 && mkdir -p /out/database \
             /out/tmp

# ---- 3. Runtime: nothing but the binary, public assets and the database dir --
FROM scratch
WORKDIR /app
ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000 \
    DATABASE_URL=sqlite:database/database.sqlite \
    SESSION_DRIVER=cookie \
    CACHE_STORE=memory \
    QUEUE_CONNECTION=sync \
    MIGRATE_ON_START=true \
    TMPDIR=/tmp
COPY --from=app --chown=65532:65532 --chmod=1777 /out/tmp /tmp
COPY --from=app --chown=65532:65532 /out/database ./database
COPY --from=assets /src/public ./public
COPY --from=app /out/app ./app
USER 65532:65532
VOLUME ["/app/database"]
EXPOSE 8000
ENTRYPOINT ["/app/app"]
