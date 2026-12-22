#!/bin/bash
set -e

MODEL=${SPEAKER_MODEL:-3dspeaker_speech_campplus_sv_zh_en_16k-common_advanced.onnx}
MODEL_PATH=/data/models/$MODEL
mkdir -p /data/models
if [ ! -f "$MODEL_PATH" ]; then
    echo "Downloading speaker model $MODEL"
    curl -fsSL -o "$MODEL_PATH.part" \
        "https://github.com/k2-fsa/sherpa-onnx/releases/download/speaker-recongition-models/$MODEL"
    mv "$MODEL_PATH.part" "$MODEL_PATH"
fi

ARGS=(
    --uri "tcp://0.0.0.0:10310"
    --upstream "${SPEAKER_UPSTREAM:-tcp://host.docker.internal:10300}"
    --model "$MODEL_PATH"
    --store /data/speakers.json
    --web-port 10311
    --threshold "${SPEAKER_THRESHOLD:-0.7}"
    --token "${SPEAKER_TOKEN:-}"
)
if [ "${SPEAKER_DEBUG:-false}" = "true" ]; then
    ARGS+=(--debug)
fi
# Recordings for measuring (docs/spec/speaker-id.md, step 9): keeps voices, so a switch of its own, off by default.
if [ "${SPEAKER_RECORD:-false}" = "true" ]; then
    ARGS+=(--record-dir /data/recordings)
    echo "SPEAKER_RECORD is on: every utterance is kept in /data/recordings until it is turned off"
fi

exec python3 /app/speaker_id_wrapper.py "${ARGS[@]}"
