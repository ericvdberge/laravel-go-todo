#!/bin/sh
# Downloads the Whisper model on the first start (into the models volume,
# so only once), then starts whisper-server on port 8080.
set -eu

model="/models/ggml-${WHISPER_MODEL}.bin"

if [ ! -s "$model" ]; then
	echo "Downloading the Whisper model ggml-${WHISPER_MODEL}.bin (only on the first start)..."
	curl -fL --retry 5 --retry-all-errors --progress-bar -o "$model.part" \
		"https://huggingface.co/ggerganov/whisper.cpp/resolve/main/ggml-${WHISPER_MODEL}.bin"
	mv "$model.part" "$model"
fi

# The page sends 16 kHz mono WAV, so no --convert (and no ffmpeg) is needed.
# The language comes with each request; "auto" is only the fallback.
exec whisper-server \
	--host 0.0.0.0 \
	--port 8080 \
	--model "$model" \
	--language auto \
	--threads "$WHISPER_THREADS" \
	--public /nonexistent \
	"$@"
