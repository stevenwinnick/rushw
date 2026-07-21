-- rushw database schema (current full state).
--
-- This file describes the complete, current schema. Changes are applied at
-- runtime through the ordered migrations in db/migrations/, which together
-- reproduce this file. Keep this file in sync with the latest migration.
--
-- Design notes:
--   * The database stores structured linguistic data, never rendered card
--     text. Flashcards are derived at export time.
--   * Primary keys are UUIDs where there is no natural key (entries), and the
--     owning entry id where a table is 1:1 with an entry (detail tables).
--   * Enumerations are enforced with CHECK constraints.
--   * All child rows cascade-delete with their entry.

PRAGMA foreign_keys = ON;

-- Applied migration bookkeeping.
CREATE TABLE IF NOT EXISTS schema_migrations (
    version    TEXT PRIMARY KEY,
    applied_at TEXT NOT NULL
);

-- One conceptual study item. The user-facing "other-word" type is stored as
-- entry_type 'word'.
CREATE TABLE entries (
    id         TEXT PRIMARY KEY,
    entry_type TEXT NOT NULL CHECK (entry_type IN (
        'noun', 'verb', 'adjective', 'word', 'expression', 'pattern'
    )),
    note       TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

-- English production cues (the UI's "production cues"; linguistically the
-- entry's English senses/glosses). Each sense produces its own set of cards.
CREATE TABLE senses (
    id       TEXT PRIMARY KEY,
    entry_id TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    gloss_en TEXT NOT NULL,
    position INTEGER NOT NULL
);
CREATE INDEX idx_senses_entry ON senses (entry_id);

-- Arbitrary user-defined key/value pairs producing custom cards.
CREATE TABLE custom_fields (
    id          TEXT PRIMARY KEY,
    entry_id    TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    field_key   TEXT NOT NULL,
    field_value TEXT NOT NULL,
    position    INTEGER NOT NULL
);
CREATE INDEX idx_custom_fields_entry ON custom_fields (entry_id);

-- Russian lexemes carrying an entry's lemma(s). Nouns/adjectives/words/
-- expressions have a single 'primary' lexeme; verbs may have 'imperfective'
-- and/or 'perfective' lexemes. lemma_card is an optional display override
-- (e.g. an example sentence) used on the base card in place of the bare lemma.
CREATE TABLE lexemes (
    id         TEXT PRIMARY KEY,
    entry_id   TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    role       TEXT NOT NULL CHECK (role IN ('primary', 'imperfective', 'perfective')),
    lemma      TEXT NOT NULL,
    lemma_card TEXT,
    position   INTEGER NOT NULL
);
CREATE INDEX idx_lexemes_entry ON lexemes (entry_id);

-- Explicit inflected forms the user chose to remember (declensions,
-- conjugations, comparatives, short forms, ...). form_kind is an open
-- vocabulary matching the field keys of the owning entry type. Forms are
-- attached to the entry rather than a single lexeme because some forms (e.g.
-- verb present/future) belong to the aspect pair collectively.
CREATE TABLE forms (
    id        TEXT PRIMARY KEY,
    entry_id  TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    form_kind TEXT NOT NULL,
    value     TEXT NOT NULL,
    position  INTEGER NOT NULL
);
CREATE INDEX idx_forms_entry ON forms (entry_id);

-- Type-specific attribute tables (1:1 with an entry).

CREATE TABLE noun_details (
    entry_id     TEXT PRIMARY KEY REFERENCES entries (id) ON DELETE CASCADE,
    gender       TEXT CHECK (gender IN ('masculine', 'feminine', 'neuter', 'common')),
    animacy      TEXT CHECK (animacy IN ('animate', 'inanimate', 'mixed')),
    indeclinable INTEGER CHECK (indeclinable IN (0, 1)),
    plural_only  INTEGER CHECK (plural_only IN (0, 1))
);

CREATE TABLE verb_details (
    entry_id   TEXT PRIMARY KEY REFERENCES entries (id) ON DELETE CASCADE,
    government  TEXT
);

CREATE TABLE word_details (
    entry_id       TEXT PRIMARY KEY REFERENCES entries (id) ON DELETE CASCADE,
    part_of_speech TEXT NOT NULL CHECK (part_of_speech IN (
        'adverb', 'pronoun', 'numeral', 'preposition',
        'conjunction', 'particle', 'interjection', 'other'
    ))
);

CREATE TABLE expression_details (
    entry_id        TEXT PRIMARY KEY REFERENCES entries (id) ON DELETE CASCADE,
    expression_type TEXT CHECK (expression_type IN (
        'phrase', 'collocation', 'idiom', 'response',
        'sentence_frame', 'discourse_marker'
    )),
    literal_english TEXT,
    register        TEXT CHECK (register IN (
        'formal', 'neutral', 'informal', 'colloquial', 'slang', 'vulgar', 'literary'
    ))
);

CREATE TABLE pattern_details (
    entry_id    TEXT PRIMARY KEY REFERENCES entries (id) ON DELETE CASCADE,
    explanation TEXT NOT NULL
);
