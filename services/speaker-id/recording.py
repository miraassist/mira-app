"""Recordings for measuring: each utterance as the satellite sent it, kept only while the switch is on.

docs/spec/speaker-id.md, step 9: SPEAKER_RECORD=true writes <dir>/<UTC time>_<id>.wav with a .json beside it (the
transcript and what the service heard), so that models and thresholds can be measured on real satellite audio. A
file that cannot be written leaves a warning; recognition and the transcript go on as if the switch were off.
"""

import json
import logging
import os
import time
import wave

_LOGGER = logging.getLogger(__name__)


def record(directory: str, raw: bytes, rate: int, width: int, channels: int, transcript: str, u=None) -> str | None:
    """Write one utterance; returns the .wav's path, or None when it could not be written (logged)."""
    stamp = time.strftime("%Y%m%dT%H%M%SZ", time.gmtime())
    uid = u.id if u is not None else "failed"
    base = os.path.join(directory, f"{stamp}_{uid}")
    meta = {
        "id": uid,
        "transcript": transcript,
        "seconds": round(len(raw) / max(rate * width * channels, 1), 3),
        "rate": rate,
        "width": width,
        "channels": channels,
        "decision": u.decision if u is not None else "failed",
        "speaker": u.speaker if u is not None else None,
        "score": round(u.score, 4) if u is not None else None,
        "second": u.second if u is not None else None,
        "second_score": round(u.second_score, 4) if u is not None else None,
    }
    try:
        os.makedirs(directory, exist_ok=True)
        with wave.open(base + ".wav", "wb") as w:
            w.setnchannels(channels)
            w.setsampwidth(width)
            w.setframerate(rate)
            w.writeframes(raw)
        with open(base + ".json", "w") as f:
            json.dump(meta, f, ensure_ascii=False, indent=1)
    except OSError as err:
        _LOGGER.warning("Could not keep the recording %s.wav: %s; recognition goes on without it", base, err)
        return None
    return base + ".wav"
