"""End-to-end test against the running test HA, the test Mira on :8788 and the
fake model server on :8793 (docs/spec/generation-tasks.md, step 4; go run
./cmd/testha up). Without the test HA it is skipped."""

import pytest

from .test_decision_models import FAKE, HA, call, token  # noqa: F401  (token is a fixture)

ENTITY = "ai_task.mira_fake_generation"

# The test HA and the fake are real servers: the Home Assistant test plugin
# in this environment blocks sockets unless a test asks for them.
pytestmark = pytest.mark.enable_socket


# GT-30 ai_task.generate_data on the test HA answers through Mira
def test_gt30_ai_task_generate_data_on_the_test_ha_answers_through_mira(token):  # noqa: F811
    # Given the test HA with ai_task.mira_fake_generation, whose server is the fake
    status, state = call(f"{HA}/api/states/{ENTITY}", token=token)
    assert status == 200, f"{ENTITY}: {status} {state}"
    assert call(f"{FAKE}/fake/reset", {})[0] == 200
    # When an automation calls ai_task.generate_data, once without and once with a structure
    status, plain = call(
        f"{HA}/api/services/ai_task/generate_data?return_response",
        {"entity_id": ENTITY, "task_name": "GT-30", "instructions": "Schreib, dass das Garagentor offen ist."},
        token,
    )
    assert status == 200, plain
    status, structured = call(
        f"{HA}/api/services/ai_task/generate_data?return_response",
        {
            "entity_id": ENTITY,
            "task_name": "GT-30",
            "instructions": "Gib einen Titel.",
            "structure": {"title": {"selector": {"text": {}}, "required": True}},
        },
        token,
    )
    assert status == 200, structured
    # Then the responses carry the fake's answers, and the fake got the instructions from Mira
    assert plain["service_response"]["data"] == "Aufgabe: Schreib, dass das Garagentor offen ist."
    assert structured["service_response"]["data"] == {"title": "fake"}
    status, received = call(f"{FAKE}/fake/received")
    assert status == 200 and len(received) == 2, received
    assert received[0]["model"] == "fake/writer-1"
    assert "Schreib, dass das Garagentor offen ist." in received[0]["messages"][-1]["content"]
