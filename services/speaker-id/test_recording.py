"""Tests of the recordings for measuring (SP-19): python3 -m unittest test_recording."""

import json
import os
import tempfile
import unittest
import wave

from recording import record
from speaker_store import Utterance


class RecordingTest(unittest.TestCase):
    def test_sp19_an_utterance_is_kept_as_sent_with_what_was_heard(self):
        raw = bytes(range(256)) * 125  # 32000 bytes: one second of 16 kHz, 16 bit, mono
        u = Utterance(id="ab12cd34", at=0.0, seconds=1.0, speaker="anna", score=0.9041, second="martin",
                      second_score=0.8153, decision="accepted")
        with tempfile.TemporaryDirectory() as d:
            path = record(os.path.join(d, "recordings"), raw, 16000, 2, 1, "Was steht heute an?", u)
            self.assertTrue(path.endswith("_ab12cd34.wav"), path)
            with wave.open(path, "rb") as w:
                self.assertEqual((w.getframerate(), w.getsampwidth(), w.getnchannels()), (16000, 2, 1))
                self.assertEqual(w.readframes(w.getnframes()), raw)
            with open(path[:-4] + ".json") as f:
                meta = json.load(f)
        self.assertEqual(meta["transcript"], "Was steht heute an?")
        self.assertEqual((meta["speaker"], meta["score"], meta["second"], meta["decision"]),
                         ("anna", 0.9041, "martin", "accepted"))
        self.assertEqual(meta["seconds"], 1.0)

    def test_sp19_a_failed_recognition_is_kept_too(self):
        with tempfile.TemporaryDirectory() as d:
            path = record(d, b"\0\0" * 8000, 16000, 2, 1, "Ja", None)
            self.assertTrue(path.endswith("_failed.wav"), path)
            with open(path[:-4] + ".json") as f:
                self.assertEqual(json.load(f)["decision"], "failed")

    def test_sp19_a_file_that_cannot_be_written_is_a_warning_not_an_error(self):
        with tempfile.TemporaryDirectory() as d:
            blocker = os.path.join(d, "recordings")
            open(blocker, "w").close()  # a file where the directory should be
            with self.assertLogs("recording", level="WARNING") as logs:
                self.assertIsNone(record(blocker, b"\0\0", 16000, 2, 1, "Hallo"))
        self.assertIn(blocker, logs.output[0])


if __name__ == "__main__":
    unittest.main()
