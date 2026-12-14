#!/bin/sh
# Downloads the embedding and speech-to-text models into this folder, once.
# The `models` service of docker-compose.yml runs it on `docker compose up`;
# after that the containers load the models from here and never go online,
# so the app works offline. Copy this folder to another machine to skip the
# download there too.
#
#   embeddings/<model id>/  the embedding model, for text-embeddings-inference (~470 MB)
#   hub/                    a Hugging Face cache with the speech model, for speaches (~2.4 GB)
set -eu
cd "$(dirname "$0")"

# fetch <model id> <marker> <hf download options...>: downloads a model unless
# its marker says it's already complete. A download cut off halfway resumes.
fetch() {
	model=$1 marker=$2
	shift 2
	if [ -f "$marker" ]; then
		echo "Already downloaded: $model"
		return
	fi
	echo "Downloading $model (only once)..."
	hf download "$model" --quiet "$@" >/dev/null
	touch "$marker"
}

mkdir -p embeddings hub
# Only the safetensors weights: the ONNX, OpenVINO, TensorFlow and PyTorch copies aren't used.
fetch "$EMBEDDING_MODEL" "embeddings/$EMBEDDING_MODEL/.complete" \
	--local-dir "embeddings/$EMBEDDING_MODEL" \
	--exclude 'onnx/*' 'openvino/*' '*.h5' '*.bin' '*.msgpack' '*.ot'
# speaches finds models in a Hugging Face cache. The int8 copies aren't used.
fetch "$TRANSCRIPTION_MODEL" "hub/.complete-$(echo "$TRANSCRIPTION_MODEL" | tr / _)" \
	--cache-dir hub --exclude '*.int8.onnx'

# Downloaded as root in the container: let you move or delete them on the host.
chmod -R a+rwX embeddings hub
echo "Models are ready."
