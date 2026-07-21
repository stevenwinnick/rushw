# rushw

A command-line tool for building structured Russian-language study entries and exporting derived flashcards for Anki.

## Purpose

rushw helps a native English speaker with strong Russian comprehension but weaker speaking confidence build a focused set of spaced-repetition flashcards that actually improve speaking fluency. You enter structured linguistic data once; rushw derives Anki cards from it at export time. Because the study data and the cards are separate, card-generation policies can change later without migrating or re-studying your data.

The database stores structured linguistic information (senses, lexemes, explicit forms), never rendered card fronts and backs. It does not attempt automatic morphology: you store only the forms you actually want to remember.

## Summary

- Go CLI for creating, editing, finding, previewing, and deleting entries, backed by SQLite
- An interactive, form-style terminal UI, plus a fully non-interactive JSON mode
- Six entry types: noun, verb, adjective, other-word, expression, pattern
- Deterministic card generation with stable identifiers, serialized to Anki by a small Python exporter

## Setup

Requirements:

- Go 1.23+
- Python 3 (only needed for `export`; the exporter uses the standard library)

Build the binary:

```sh
go build -o bin/rushw ./src/cmd/rushw
```

Run the test suites:

```sh
go test ./...
python3 -m unittest discover -s src/export -p '*_test.py'
```

The database location is resolved in this order: the `--db` flag, the `RUSHW_DB` environment variable, then `<user-config-dir>/rushw/rushw.db`. The schema is created and migrated automatically on first use.

## Usage

Run with no arguments for the interactive menu (add, find, edit, delete, preview entry, preview cards, export):

```sh
rushw
```

Commands:

```sh
rushw add                     # choose a type, then the interactive form
rushw add noun                # interactive form for a specific type
rushw add verb
rushw add adjective
rushw add other-word
rushw add expression
rushw add pattern
rushw find WORD               # print ids of entries whose fields contain WORD
rushw edit ENTRY_ID           # interactive edit
rushw delete ENTRY_ID         # shows entry + cards, then confirms
rushw preview-entry ENTRY_ID  # show stored fields (add --json for canonical JSON)
rushw preview-cards ENTRY_ID  # show the cards this entry generates
rushw export -o deck.txt      # export all entries' cards (or pass specific ids)
```

### Interactive form

- **Up / Down** (or **Shift+Enter / Enter**) move between fields; **Tab / Shift+Tab** also work
- The selected field is highlighted; a filled dot (`●`) marks an *active* field that will be written to the database, and an open dot (`○`) marks an inactive one
- Typing edits the focused field directly, with standard cursor movement, insertion, and deletion
- Enum and boolean fields are chosen with **Left / Right** rather than typed
- Emptying a field makes it inactive; in edit mode that marks it for deletion
- Use the **+ Add** rows to add production cues or custom fields
- **Save** validates the whole form and highlights anything that needs attention; **Esc** or **Cancel** exits without saving

### Non-interactive JSON mode

`add` and `edit` accept JSON from a file or standard input, as a single object or an array:

```sh
rushw add --from testdata/examples/verb.json
rushw add --from testdata/examples/many-entries.json
cat testdata/examples/noun.json | rushw add --stdin
rushw edit --from edited-entry.json
```

`add` generates ids. `edit` requires an `id` on each entry; nested `id`s on production cues and custom fields are accepted so unchanged rows keep stable identifiers (and therefore stable cards). See [JSON shapes](#json-shapes) below.

### Importing into Anki

`export` writes a tab-separated text file that Anki imports via **File > Import**. It targets the built-in **Basic** note type and a **Rushw** deck by default (override with `--notetype` and `--deck`). Each note carries a stable GUID column, so re-importing after an edit updates existing notes instead of resetting their scheduling.

## Architecture

Entry creation and updates flow through clear layers:

```
CLI / interactive form  (src/internal/cli, src/internal/tui)
        v
application services     (src/internal/app)
        v
domain + validation      (src/internal/domain)
        v
SQLite persistence       (src/internal/store, db/)
```

Card generation is a separate path so it can evolve independently:

```
database entities        (src/internal/store)
        v
card-generation policies (src/internal/cards)   -> preview-cards
        v
Anki serialization       (src/internal/export -> src/export/anki_export.py)
```

Key packages:

- `domain` — a single field-spec definition per entry type drives the form, JSON parsing, persistence, validation, and card labels, keeping everything in sync
- `store` — schema migrations plus entry CRUD, mapping the structured model to normalized tables and back
- `cards` — deterministic policies that turn an entry into ordered cards with stable ids
- `export` — Go marshals cards to JSON and invokes the embedded Python exporter, which owns only the Anki file format

The database is intentionally more technical than the UI: the UI's "production cues" are stored as English `senses`/`glosses`, and forms hang off `lexemes` and a `forms` table rather than being named per part of speech.

## Design decisions

- **Structured data, derived cards** — the schema never stores rendered card text; cards are generated at export/preview time so policies can change freely
- **Card generation lives in Go** — both `preview-cards` and `export` use the same generator (a single source of truth); Python handles only Anki serialization (tab/newline escaping, GUIDs, Unicode)
- **Anki text export with a GUID column** — chosen over a binary `.apkg` because it is human-inspectable, stdlib-only, and re-importable without resetting scheduling
- **Stable card identity from immutable ids** — card source ids are built from database UUIDs (entry, sense, form, custom-field), never editable text, so edits update the right Anki notes
- **`<lemma>_card` fields** — optional display overrides for a lexeme's base card (e.g. an example sentence), while the plain field remains the title/identity
- **Accent- and case-insensitive `find`** — stored forms are encouraged to include stress marks, so search folds away combining marks and case
- **Pure-Go SQLite (`modernc.org/sqlite`)** and pinned dependency versions keep builds reproducible without cgo
- **`src/` layout** — used as requested; Go's more common convention omits `src/`, but modules work fine either way

## JSON shapes

Every entry object has a `type` and shares these fields:

| field | type | notes |
| --- | --- | --- |
| `type` | string | one of `noun`, `verb`, `adjective`, `other-word`, `expression`, `pattern` |
| `id` | string | required for `edit`; omit for `add` |
| `production_cues` | array | strings, or `{ "id", "gloss_en" }` objects; each cue generates its own card set |
| `note` | string | optional; appears on card backs prefixed with `Note: ` |
| `custom_fields` | array | `{ "id"?, "key", "value" }`; each becomes a `<cue>, <key>` card |

Type-specific fields are flat keys. Required fields per type:

- **noun** — `nominative_singular`; optional `nominative_singular_card`, `gender`, `animacy`, `indeclinable`, `plural_only`, and singular/plural case forms
- **verb** — at least one of `imperfective` / `perfective`; optional `*_card`, `government`, person/number present-future forms, past forms, imperatives
- **adjective** — `masculine`; optional `masculine_card`, `feminine`, `neuter`, `plural`, `comparative`, `superlative`, and short forms
- **other-word** — `word` and `part_of_speech`
- **expression** — `expression`; optional `expression_type`, `literal_english`, `register`
- **pattern** — `explanation`

Allowed enum values: `gender` (masculine, feminine, neuter, common); `animacy` (animate, inanimate, mixed); `part_of_speech` (adverb, pronoun, numeral, preposition, conjunction, particle, interjection, other); `expression_type` (phrase, collocation, idiom, response, sentence_frame, discourse_marker); `register` (formal, neutral, informal, colloquial, slang, vulgar, literary).

Working examples for all types are in [`testdata/examples/`](testdata/examples/).

## Card generation

For each production cue an entry generates, in order:

1. a **base card**: front = the cue; back = the Russian answer (a lexeme's `_card` override or its lemma; for verbs, the aspect pair joined with ` / `; for patterns, the explanation), followed by any `Note:` line
2. one card per explicit **form**: front = `<Form Label> of <cue>`, back = the form
3. **attribute cards** for nouns: front = `<cue> <Attribute>?`, back = the value (gender, animacy, indeclinable, plural_only)
4. **custom cards**: front = `<cue>, <key>`, back = the value

Empty optional fields never produce a card, ordering is deterministic, and identifiers are stable across edits.

## Database schema and migrations

The full current schema is in [`db/schema.sql`](db/schema.sql). It is created and evolved by the ordered, timestamped migrations in [`db/migrations/`](db/migrations/), which are embedded in the binary and applied automatically; a `schema_migrations` table records what has run. Enumerations use `CHECK` constraints and all child rows cascade-delete with their entry.

## Deferred features

Intentionally out of scope for this MVP: automatic declension/conjugation/aspect discovery, translation, dictionary APIs, text-to-speech, audio, reverse cards, Anki scheduling, user accounts, a web UI, cloud sync, and tags/priorities/status/archiving. `find` uses substring matching; there is no fuzzy or ranked search. The interactive menu's simple prompts (entry ids, search terms) are read as plain input rather than through the Bubble Tea UI.
