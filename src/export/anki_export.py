#!/usr/bin/env python3
"""Serialize derived rushw cards into an Anki-importable, tab-separated file.

The card content (front, back, guid) is produced by the Go layer and passed in
as JSON; this script's sole responsibility is deterministic Anki serialization:
stable note ids, safe tab/newline escaping, and Unicode/stress-mark preservation.

Input JSON (stdin or --input):
    {
      "notetype": "Basic",
      "deck": "Rushw",
      "cards": [{"guid": "...", "front": "...", "back": "..."}, ...]
    }

Output: a UTF-8 text file suitable for File > Import in Anki. The header maps a
guid column so re-imports update existing notes instead of resetting them.
"""

import argparse
import json
import sys


def escape_field(value):
    """Make a value safe for one tab-separated, single-line Anki field.

    Tabs would break the column layout and newlines would break the row, so
    tabs become spaces and newlines become <br> (rendered because #html:true).
    All other characters, including Cyrillic and combining stress marks, are
    preserved.
    """
    value = value.replace("\t", " ")
    value = value.replace("\r\n", "\n").replace("\r", "\n")
    value = value.replace("\n", "<br>")
    return value


def build_tsv(data):
    """Return the full Anki import file contents for the given payload."""
    notetype = data.get("notetype", "Basic")
    deck = data.get("deck", "Rushw")
    cards = data.get("cards", [])

    lines = [
        "#separator:tab",
        "#html:true",
        "#guid column:1",
        "#notetype column:2",
        "#deck column:3",
    ]
    for card in cards:
        row = [
            escape_field(card["guid"]),
            escape_field(notetype),
            escape_field(deck),
            escape_field(card["front"]),
            escape_field(card["back"]),
        ]
        lines.append("\t".join(row))
    return "\n".join(lines) + "\n"


def main(argv=None):
    parser = argparse.ArgumentParser(description="Export rushw cards to an Anki text file.")
    parser.add_argument("--output", required=True, help="Path to write the Anki import file.")
    parser.add_argument("--input", help="Path to JSON input (defaults to stdin).")
    args = parser.parse_args(argv)

    raw = open(args.input, encoding="utf-8").read() if args.input else sys.stdin.read()
    data = json.loads(raw)

    contents = build_tsv(data)
    with open(args.output, "w", encoding="utf-8", newline="\n") as handle:
        handle.write(contents)
    return 0


if __name__ == "__main__":
    sys.exit(main())
