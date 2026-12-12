# syntax=docker/dockerfile:1

# Hugging Face's text-embeddings-inference, for whichever CPU this machine has.
# Its CPU images aren't multi-arch: amd64 and arm64 (Apple Silicon, Raspberry Pi,
# Graviton) are separate tags, and arm64 starts at 1.9. BuildKit only pulls the
# stage that the last FROM picks, so each machine downloads one image.
ARG TARGETARCH

FROM ghcr.io/huggingface/text-embeddings-inference:cpu-1.8 AS amd64
FROM ghcr.io/huggingface/text-embeddings-inference:cpu-arm64-1.9 AS arm64

FROM ${TARGETARCH}
