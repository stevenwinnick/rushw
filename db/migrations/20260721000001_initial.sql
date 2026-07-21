-- Initial schema: entries and their linguistic detail tables.

CREATE TABLE entries (
    id         TEXT PRIMARY KEY,
    entry_type TEXT NOT NULL CHECK (entry_type IN (
        'noun', 'verb', 'adjective', 'word', 'expression', 'pattern'
    )),
    note       TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE senses (
    id       TEXT PRIMARY KEY,
    entry_id TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    gloss_en TEXT NOT NULL,
    position INTEGER NOT NULL
);
CREATE INDEX idx_senses_entry ON senses (entry_id);

CREATE TABLE custom_fields (
    id          TEXT PRIMARY KEY,
    entry_id    TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    field_key   TEXT NOT NULL,
    field_value TEXT NOT NULL,
    position    INTEGER NOT NULL
);
CREATE INDEX idx_custom_fields_entry ON custom_fields (entry_id);

CREATE TABLE lexemes (
    id         TEXT PRIMARY KEY,
    entry_id   TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    role       TEXT NOT NULL CHECK (role IN ('primary', 'imperfective', 'perfective')),
    lemma      TEXT NOT NULL,
    lemma_card TEXT,
    position   INTEGER NOT NULL
);
CREATE INDEX idx_lexemes_entry ON lexemes (entry_id);

CREATE TABLE forms (
    id        TEXT PRIMARY KEY,
    entry_id  TEXT NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    form_kind TEXT NOT NULL,
    value     TEXT NOT NULL,
    position  INTEGER NOT NULL
);
CREATE INDEX idx_forms_entry ON forms (entry_id);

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
