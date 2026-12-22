"""Tests of SpeakerStore's file: run in the container, python3 -m unittest test_store."""

import json
import os
import tempfile
import unittest
from types import SimpleNamespace

from speaker_store import SpeakerStore


def store_at(path, dim):
    s = SpeakerStore.__new__(SpeakerStore)  # no model: only its size counts here
    s.store_path, s.speakers, s.extractor = path, {}, SimpleNamespace(dim=dim)
    return s


class StoreTest(unittest.TestCase):
    def test_sp20_voice_prints_of_another_model_are_kept_aside(self):
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, "speakers.json")
            with open(path, "w") as f:
                json.dump({"speakers": {"anna": [[0.1] * 256]}}, f)
            s = store_at(path, 192)
            with self.assertLogs("speaker_store", "WARNING") as logs:
                s._load()
            self.assertEqual(s.speakers, {})
            self.assertFalse(os.path.exists(path))
            aside = [n for n in os.listdir(d) if n.endswith(".old")]
            self.assertEqual(len(aside), 1)
            self.assertIn(aside[0], logs.output[0])
            self.assertIn("Enroll the voices again", logs.output[0])

    def test_voice_prints_of_this_model_are_loaded(self):
        with tempfile.TemporaryDirectory() as d:
            path = os.path.join(d, "speakers.json")
            with open(path, "w") as f:
                json.dump({"speakers": {"anna": [[0.1] * 192]}}, f)
            s = store_at(path, 192)
            s._load()
            self.assertEqual(list(s.speakers), ["anna"])
            self.assertTrue(os.path.exists(path))


if __name__ == "__main__":
    unittest.main()
