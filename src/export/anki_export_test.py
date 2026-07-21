"""Tests for the Anki exporter serialization."""

import json
import os
import subprocess
import sys
import tempfile
import unittest

sys.path.insert(0, os.path.dirname(__file__))

import anki_export  # noqa: E402


class EscapeFieldTest(unittest.TestCase):
    def test_tabs_and_newlines_are_neutralized(self):
        self.assertEqual(anki_export.escape_field("a\tb"), "a b")
        self.assertEqual(anki_export.escape_field("a\nb"), "a<br>b")
        self.assertEqual(anki_export.escape_field("a\r\nb"), "a<br>b")

    def test_unicode_and_stress_marks_preserved(self):
        value = "соба́ка"  # contains a combining acute accent
        self.assertEqual(anki_export.escape_field(value), value)


class BuildTsvTest(unittest.TestCase):
    def sample(self):
        return {
            "notetype": "Basic",
            "deck": "Rushw",
            "cards": [
                {"guid": "g1", "front": "dog", "back": "соба́ка\nNote: pet"},
                {"guid": "g2", "front": "Genitive of dog", "back": "соба́ки"},
            ],
        }

    def test_header_and_rows(self):
        text = anki_export.build_tsv(self.sample())
        lines = text.splitlines()
        self.assertIn("#separator:tab", lines)
        self.assertIn("#guid column:1", lines)
        # First data row: guid, notetype, deck, front, back.
        row = lines[5].split("\t")
        self.assertEqual(row[0], "g1")
        self.assertEqual(row[1], "Basic")
        self.assertEqual(row[2], "Rushw")
        self.assertEqual(row[3], "dog")
        self.assertEqual(row[4], "соба́ка<br>Note: pet")

    def test_deterministic(self):
        data = self.sample()
        self.assertEqual(anki_export.build_tsv(data), anki_export.build_tsv(data))

    def test_guid_preserved_across_runs(self):
        # A stable guid keeps Anki from resetting scheduling on re-import.
        first = anki_export.build_tsv(self.sample())
        self.assertIn("g1\t", first)


class MainCliTest(unittest.TestCase):
    def test_reads_stdin_writes_file(self):
        payload = json.dumps({"notetype": "Basic", "deck": "Rushw",
                              "cards": [{"guid": "g1", "front": "f", "back": "b"}]})
        with tempfile.TemporaryDirectory() as tmp:
            out = os.path.join(tmp, "out.txt")
            proc = subprocess.run(
                [sys.executable, os.path.join(os.path.dirname(__file__), "anki_export.py"), "--output", out],
                input=payload, text=True, capture_output=True,
            )
            self.assertEqual(proc.returncode, 0, proc.stderr)
            with open(out, encoding="utf-8") as handle:
                self.assertIn("g1", handle.read())


if __name__ == "__main__":
    unittest.main()
