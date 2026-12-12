"""End-to-end tests against the running test HA, the test Mira on :8788 and the
fake decision model on :8793 (docs/spec/decision-models.md, step 4; go run
./cmd/testha up). Without the test HA they are skipped."""

import json
import os
import pathlib
import urllib.error
import urllib.request

import pytest

ROOT = pathlib.Path(__file__).resolve().parents[2]
HA = os.environ.get("TESTHA_URL", "http://localhost:8123")
FAKE = os.environ.get("DECISION_FAKE_URL", "http://localhost:8793")
ENTITY = "ai_task.mira_fake_decision"

# The test HA and the fake are real servers: the Home Assistant test plugin
# in this environment blocks sockets unless a test asks for them.
pytestmark = pytest.mark.enable_socket


def env() -> dict[str, str]:
    """The test HA's logins from testenv/.env, as `testha up` wrote them."""
    out = {}
    path = ROOT / "testenv" / ".env"
    if path.exists():
        for line in path.read_text().splitlines():
            key, sep, value = line.partition("=")
            if sep and not key.startswith("#"):
                out[key.strip()] = value.strip()
    return out


def call(url: str, body=None, token: str = "") -> tuple[int, object]:
    req = urllib.request.Request(
        url, data=None if body is None else json.dumps(body).encode(), method="GET" if body is None else "POST"
    )
    req.add_header("Content-Type", "application/json")
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    try:
        with urllib.request.urlopen(req, timeout=60) as resp:
            return resp.status, json.loads(resp.read() or b"null")
    except urllib.error.HTTPError as err:
        return err.code, err.read().decode(errors="replace")


@pytest.fixture(scope="module")
def token() -> str:
    e = env()
    if "TESTHA_ADMIN_TOKEN" not in e:
        pytest.skip("no testenv/.env: run go run ./cmd/testha up")
    try:
        urllib.request.urlopen(HA, timeout=3)
    except OSError:
        pytest.skip(f"test HA not reachable at {HA}")
    return e["TESTHA_ADMIN_TOKEN"]


# DM-58 ai_task.evaluate on the test HA answers through Mira
def test_dm58_ai_task_evaluate_on_the_test_ha_answers_through_mira(token):
    # Given the test HA with Mira's entity of a decision model whose server is a fake
    status, state = call(f"{HA}/api/states/{ENTITY}", token=token)
    assert status == 200, f"{ENTITY}: {status} {state}"
    assert call(f"{FAKE}/fake/reset", {})[0] == 200
    # When an automation calls ai_task.evaluate with a noul question
    status, out = call(
        f"{HA}/api/services/ai_task/evaluate?return_response",
        {
            "entity_id": ENTITY,
            "task_name": "DM-58",
            "state": "Die Haustür steht offen: ja",
            "questions": {
                "open": {"type": "noul", "instructions": "Ist die Tür offen?"},
                "room": {
                    "type": "choice",
                    "instructions": "Welcher Raum?",
                    "criteria": {"flur": "Flur", "kueche": "Küche"},
                },
                "worry": {
                    "type": "score",
                    "instructions": "Wie bedenklich?",
                    "criteria": ["gar nicht", "etwas", "sehr"],
                },
            },
        },
        token,
    )
    # Then its response has the fake's probability
    assert status == 200, out
    answers = out["service_response"]["answers"]
    assert answers["open"] == {"type": "noul", "noul": 0.9}
    assert answers["room"]["choice"] == "flur" and answers["room"]["probabilities"]["flur"] == 1
    assert answers["worry"]["score"] == 2 and answers["worry"]["probabilities"] == [0, 0, 1]
    # And the fake got it from Mira, with the state and the model
    status, received = call(f"{FAKE}/fake/received")
    assert status == 200 and len(received) == 1, received
    assert received[0]["model"] == "fake/decider-1" and received[0]["state"] == "Die Haustür steht offen: ja"
