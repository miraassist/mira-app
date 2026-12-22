FROM python:3.15-slim

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/*

RUN pip install --no-cache-dir \
    wyoming==1.10.2 \
    numpy \
    aiohttp \
    sherpa-onnx

# The version this image is built as: the release workflow passes the tag's
# (docs/spec/bulletins.md, step 4); a local build says dev.
ARG SPEAKER_ID_VERSION=dev
ENV SPEAKER_ID_VERSION=$SPEAKER_ID_VERSION

RUN mkdir -p /data/models

COPY speaker_id_wrapper.py speaker_id_handler.py speaker_store.py recording.py web.py test_match.py test_version.py test_recording.py test_store.py entrypoint.sh /app/
RUN chmod +x /app/entrypoint.sh

# Wyoming STT proxy, and the enrollment page
EXPOSE 10310 10311

ENTRYPOINT ["/app/entrypoint.sh"]
