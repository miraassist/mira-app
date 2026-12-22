"""Tests of SpeakerStore.match: run in the container, python3 -m unittest test_match."""

import threading
import time
import unittest
from collections import deque

import numpy as np
from speaker_store import SpeakerStore, Utterance


def store_with(*utterances):
    s = SpeakerStore.__new__(SpeakerStore)  # no model needed for matching
    s.recent, s.lock = deque(utterances), threading.Lock()
    return s


def said(text, speaker, decision="accepted", ago=1.0, score=0.7):
    return Utterance(id=text[:4], at=time.time() - ago, seconds=2.0, transcript=text, embedding=[0.0],
                     speaker=speaker, score=score, decision=decision)


class MatchTest(unittest.TestCase):
    def test_found_by_text_whatever_case_and_spaces(self):
        s = store_with(said(" Mach das Licht an.", "anna"))
        self.assertEqual([u["person"] for u in s.match("mach  das licht AN.", 10)], ["anna"])

    def test_other_text_or_too_old_is_nothing(self):
        s = store_with(said("Mach das Licht an.", "anna", ago=30))
        self.assertEqual(s.match("Mach das Licht an.", 10), [])
        self.assertEqual(s.match("Wie spät ist es?", 60), [])

    def test_scores_come_back_whatever_the_service_decided(self):
        s = store_with(said("Hallo", "anna", decision="unknown", score=0.42))
        self.assertEqual(s.match("Hallo", 10)[0]["score"], 0.42)

    def test_every_satellite_that_heard_it(self):  # SP-07, SP-08 are Mira's decision
        s = store_with(said("Hallo", "anna"), said("Hallo", "ben", ago=1.2))
        self.assertEqual([u["person"] for u in s.match("Hallo", 10)], ["anna", "ben"])

    def test_too_short_has_no_voice_print(self):
        u = said("Ja", None, decision="unavailable")
        u.embedding = None
        self.assertEqual(store_with(u).match("Ja", 10), [])

    def test_sp18_every_utterance_heard_comes_back_with_all(self):
        # SP-18: one too short for a voice print and one whose recognition failed; with all=1 each says it
        # was spoken, by nobody the service can name; without it neither (an older Mira sees what it saw).
        short = said("Ja", None, decision="unavailable")
        short.embedding = None
        s = store_with(short)
        s.heard_without_voiceprint("Licht an", 1.4)
        self.assertEqual(s.match("Ja", 10), [])
        self.assertEqual(s.match("Licht an", 10), [])
        for text, decision in (("Ja", "unavailable"), ("Licht an", "failed")):
            (u,) = s.match(text, 10, every=True)
            self.assertEqual((u["person"], u["voiceprint"]), (None, False), text)
            self.assertEqual([x.decision for x in s.recent if x.transcript == text], [decision])

    def test_a_voice_print_says_so(self):
        (u,) = store_with(said("Hallo", "anna")).match("Hallo", 10, every=True)
        self.assertTrue(u["voiceprint"])


    def test_cx09_the_similarity_to_the_previous_utterance(self):
        # CX-09: with previous, every utterance with a voice print says how alike its voice is to that
        # one's; without previous, or for an id that is gone, the answer is as before (an older Mira).
        first = said("Hallo", "anna")
        first.id, first.embedding = "a1", np.array([1.0, 0.0])
        second = said("Weiter", None, decision="unknown", score=0.3)
        second.id, second.embedding = "b2", np.array([0.6, 0.8])
        s = store_with(second, first)
        (u,) = s.match("Weiter", 10, previous="a1")
        self.assertEqual((u["id"], u["previous_similarity"]), ("b2", 0.6))
        (u,) = s.match("Weiter", 10)
        self.assertNotIn("previous_similarity", u)
        (u,) = s.match("Weiter", 10, previous="gone")
        self.assertNotIn("previous_similarity", u)


class HeardTest(unittest.TestCase):
    def test_since_oldest_first_with_voice_prints_only(self):
        short = said("Ja", None, decision="unavailable", ago=1.0)
        short.embedding = None
        s = store_with(said("Neu", "anna", ago=2.0), said("Älter", "anna", ago=5.0), short, said("Alt", "anna", ago=60.0))
        got = [u["transcript"] for u in s.heard_since(time.time() - 10)]
        self.assertEqual(got, ["Älter", "Neu"])

    def test_says_who_it_sounds_like(self):
        s = store_with(said("Wie spät ist es?", "anna", ago=1.0))
        (u,) = s.heard_since(time.time() - 10)
        self.assertEqual(u["person"], "anna")
        self.assertIsInstance(u["score"], float)

    def test_profiles(self):
        s = store_with()
        s.speakers = {"anna": [[1.0], [0.5]]}
        self.assertEqual(s.profiles(), {"anna": 2})


if __name__ == "__main__":
    unittest.main()
