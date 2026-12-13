# syntax=docker/dockerfile:1

# whisper.cpp's HTTP server (whisper-server), built from a pinned release.
# The official image is amd64 only (arm64 is a separate tag), so building it
# here runs natively on Intel/AMD and on Apple Silicon alike. The model is
# not in the image: entrypoint.sh downloads it into the models volume once.

# ---- 1. Build: one static binary --------------------------------------------
FROM debian:bookworm-slim AS build
RUN apt-get update \
 && apt-get install -y --no-install-recommends build-essential cmake git ca-certificates \
 && rm -rf /var/lib/apt/lists/*
ARG WHISPER_VERSION=v1.9.6
RUN git clone --depth 1 --branch "$WHISPER_VERSION" https://github.com/ggml-org/whisper.cpp /src
WORKDIR /src
# GGML_NATIVE (on by default) tunes the build to this machine's CPU (AVX2,
# NEON, ...), which is what we want for an image built where it runs.
RUN cmake -S . -B build -DCMAKE_BUILD_TYPE=Release -DBUILD_SHARED_LIBS=OFF \
          -DWHISPER_BUILD_TESTS=OFF -DWHISPER_BUILD_SERVER=ON \
 && cmake --build build --target whisper-server -j"$(nproc)"

# ---- 2. Runtime: the binary, OpenMP, and curl for the model download --------
FROM debian:bookworm-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends libgomp1 curl ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && mkdir /models && chown 65532:65532 /models
COPY --from=build /src/build/bin/whisper-server /usr/local/bin/whisper-server
COPY --chmod=755 entrypoint.sh /usr/local/bin/entrypoint.sh
# Multilingual (Dutch, English, ...), 8-bit quantized: ~80 MB. For better
# Dutch at ~2-3x the time per clip, use small-q8_0 (~250 MB). Leave out `.en`
# models: they only understand English.
ENV WHISPER_MODEL=base-q8_0 \
    WHISPER_THREADS=4
VOLUME /models
USER 65532:65532
EXPOSE 8080
HEALTHCHECK --interval=5s --timeout=3s --start-period=10m \
  CMD curl -fsS http://127.0.0.1:8080/health || exit 1
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
