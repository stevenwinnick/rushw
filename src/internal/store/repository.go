package store

import (
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"rushw/src/internal/domain"
)

// ErrNotFound is returned when an entry id does not exist.
var ErrNotFound = errors.New("entry not found")

func newID() string { return uuid.NewString() }

// Save inserts a new entry (when ID is empty) or updates an existing one.
// Child rows are rewritten, preserving any IDs the caller supplied so card
// identity stays stable across edits. Save populates generated IDs and
// timestamps on the passed entry.
func (db *DB) Save(e *domain.Entry) error {
	if _, ok := domain.Spec(e.Type); !ok {
		return fmt.Errorf("unknown entry type %q", e.Type)
	}
	tx, err := db.sql.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	now := time.Now().UTC()
	if e.ID == "" {
		e.ID = newID()
		e.CreatedAt = now
		e.UpdatedAt = now
		if _, err := tx.Exec(`INSERT INTO entries (id, entry_type, note, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
			e.ID, string(e.Type), nullString(e.Note), fmtTime(e.CreatedAt), fmtTime(e.UpdatedAt)); err != nil {
			return err
		}
	} else {
		var createdAt string
		err := tx.QueryRow(`SELECT created_at FROM entries WHERE id = ?`, e.ID).Scan(&createdAt)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		} else if err != nil {
			return err
		}
		e.CreatedAt = parseTime(createdAt)
		e.UpdatedAt = now
		if _, err := tx.Exec(`UPDATE entries SET entry_type = ?, note = ?, updated_at = ? WHERE id = ?`,
			string(e.Type), nullString(e.Note), fmtTime(e.UpdatedAt), e.ID); err != nil {
			return err
		}
	}

	if err := rewriteChildren(tx, e); err != nil {
		return err
	}
	if err := writeDetails(tx, e); err != nil {
		return err
	}
	return tx.Commit()
}

func rewriteChildren(tx *sql.Tx, e *domain.Entry) error {
	for _, table := range []string{"senses", "custom_fields", "lexemes", "forms"} {
		if _, err := tx.Exec("DELETE FROM "+table+" WHERE entry_id = ?", e.ID); err != nil {
			return err
		}
	}

	for i := range e.Cues {
		c := &e.Cues[i]
		c.ID = ensureID(c.ID)
		c.Position = i
		if _, err := tx.Exec(`INSERT INTO senses (id, entry_id, gloss_en, position) VALUES (?, ?, ?, ?)`,
			c.ID, e.ID, c.GlossEN, c.Position); err != nil {
			return err
		}
	}
	for i := range e.Custom {
		c := &e.Custom[i]
		c.ID = ensureID(c.ID)
		c.Position = i
		if _, err := tx.Exec(`INSERT INTO custom_fields (id, entry_id, field_key, field_value, position) VALUES (?, ?, ?, ?, ?)`,
			c.ID, e.ID, c.Key, c.Value, c.Position); err != nil {
			return err
		}
	}
	for i := range e.Lexemes {
		l := &e.Lexemes[i]
		l.ID = ensureID(l.ID)
		l.Position = i
		if _, err := tx.Exec(`INSERT INTO lexemes (id, entry_id, role, lemma, lemma_card, position) VALUES (?, ?, ?, ?, ?, ?)`,
			l.ID, e.ID, l.Role, l.Lemma, nullString(l.LemmaCard), l.Position); err != nil {
			return err
		}
	}
	for i := range e.Forms {
		f := &e.Forms[i]
		f.ID = ensureID(f.ID)
		f.Position = i
		if _, err := tx.Exec(`INSERT INTO forms (id, entry_id, form_kind, value, position) VALUES (?, ?, ?, ?, ?)`,
			f.ID, e.ID, f.Kind, f.Value, f.Position); err != nil {
			return err
		}
	}
	return nil
}

// writeDetails rewrites the entry type's 1:1 detail row from active attributes.
func writeDetails(tx *sql.Tx, e *domain.Entry) error {
	spec := domain.MustSpec(e.Type)
	if spec.DetailTable == "" {
		return nil
	}
	if _, err := tx.Exec("DELETE FROM "+spec.DetailTable+" WHERE entry_id = ?", e.ID); err != nil {
		return err
	}

	cols := []string{"entry_id"}
	vals := []any{e.ID}
	for _, f := range spec.AttributeFields() {
		v, active := e.Attrs[f.Key]
		if !active {
			continue
		}
		cols = append(cols, f.Key)
		if f.Kind == domain.KindBool {
			vals = append(vals, boolToInt(v.Bool))
		} else {
			vals = append(vals, v.Text)
		}
	}

	// A row with only entry_id is still meaningful for required-detail types.
	placeholders := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", spec.DetailTable, strings.Join(cols, ", "), placeholders)
	_, err := tx.Exec(q, vals...)
	return err
}

// Get loads an entry by id.
func (db *DB) Get(id string) (*domain.Entry, error) {
	var (
		entryType, createdAt, updatedAt string
		note                            sql.NullString
	)
	err := db.sql.QueryRow(`SELECT entry_type, note, created_at, updated_at FROM entries WHERE id = ?`, id).
		Scan(&entryType, &note, &createdAt, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	} else if err != nil {
		return nil, err
	}

	e := domain.NewEntry(domain.EntryType(entryType))
	e.ID = id
	e.CreatedAt = parseTime(createdAt)
	e.UpdatedAt = parseTime(updatedAt)
	if note.Valid {
		e.Note = &note.String
	}

	if err := db.loadCues(e); err != nil {
		return nil, err
	}
	if err := db.loadCustom(e); err != nil {
		return nil, err
	}
	if err := db.loadLexemes(e); err != nil {
		return nil, err
	}
	if err := db.loadForms(e); err != nil {
		return nil, err
	}
	if err := db.loadDetails(e); err != nil {
		return nil, err
	}
	return e, nil
}

func (db *DB) loadCues(e *domain.Entry) error {
	rows, err := db.sql.Query(`SELECT id, gloss_en, position FROM senses WHERE entry_id = ? ORDER BY position`, e.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var s domain.Sense
		if err := rows.Scan(&s.ID, &s.GlossEN, &s.Position); err != nil {
			return err
		}
		e.Cues = append(e.Cues, s)
	}
	return rows.Err()
}

func (db *DB) loadCustom(e *domain.Entry) error {
	rows, err := db.sql.Query(`SELECT id, field_key, field_value, position FROM custom_fields WHERE entry_id = ? ORDER BY position`, e.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var c domain.CustomField
		if err := rows.Scan(&c.ID, &c.Key, &c.Value, &c.Position); err != nil {
			return err
		}
		e.Custom = append(e.Custom, c)
	}
	return rows.Err()
}

func (db *DB) loadLexemes(e *domain.Entry) error {
	rows, err := db.sql.Query(`SELECT id, role, lemma, lemma_card, position FROM lexemes WHERE entry_id = ? ORDER BY position`, e.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var l domain.Lexeme
		var card sql.NullString
		if err := rows.Scan(&l.ID, &l.Role, &l.Lemma, &card, &l.Position); err != nil {
			return err
		}
		if card.Valid {
			l.LemmaCard = &card.String
		}
		e.Lexemes = append(e.Lexemes, l)
	}
	return rows.Err()
}

func (db *DB) loadForms(e *domain.Entry) error {
	rows, err := db.sql.Query(`SELECT id, form_kind, value, position FROM forms WHERE entry_id = ? ORDER BY position`, e.ID)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var f domain.Form
		if err := rows.Scan(&f.ID, &f.Kind, &f.Value, &f.Position); err != nil {
			return err
		}
		e.Forms = append(e.Forms, f)
	}
	return rows.Err()
}

func (db *DB) loadDetails(e *domain.Entry) error {
	spec := domain.MustSpec(e.Type)
	attrs := spec.AttributeFields()
	if spec.DetailTable == "" || len(attrs) == 0 {
		return nil
	}
	cols := make([]string, len(attrs))
	for i, f := range attrs {
		cols[i] = f.Key
	}
	q := fmt.Sprintf("SELECT %s FROM %s WHERE entry_id = ?", strings.Join(cols, ", "), spec.DetailTable)

	dest := make([]any, len(attrs))
	for i, f := range attrs {
		if f.Kind == domain.KindBool {
			dest[i] = new(sql.NullInt64)
		} else {
			dest[i] = new(sql.NullString)
		}
	}
	err := db.sql.QueryRow(q, e.ID).Scan(dest...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	} else if err != nil {
		return err
	}
	for i, f := range attrs {
		switch p := dest[i].(type) {
		case *sql.NullInt64:
			if p.Valid {
				e.Attrs[f.Key] = domain.AttrValue{Bool: p.Int64 != 0}
			}
		case *sql.NullString:
			if p.Valid {
				e.Attrs[f.Key] = domain.AttrValue{Text: p.String}
			}
		}
	}
	return nil
}

// Delete removes an entry and, via ON DELETE CASCADE, all its child rows.
func (db *DB) Delete(id string) error {
	res, err := db.sql.Exec(`DELETE FROM entries WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// List returns the id, type, and title of every entry, ordered by creation.
func (db *DB) List() ([]EntrySummary, error) {
	rows, err := db.sql.Query(`SELECT id FROM entries ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]EntrySummary, 0, len(ids))
	for _, id := range ids {
		e, err := db.Get(id)
		if err != nil {
			return nil, err
		}
		out = append(out, EntrySummary{ID: e.ID, Type: e.Type, Title: e.Title()})
	}
	return out, nil
}

// EntrySummary is a lightweight description of an entry for listings.
type EntrySummary struct {
	ID    string
	Type  domain.EntryType
	Title string
}

// searchSources lists every (entry-id column, text column, table) that Find
// scans. Matching happens in Go so it can ignore case and stress marks, which
// SQLite LIKE cannot do for Cyrillic.
var searchSources = []struct{ idCol, textCol, table string }{
	{"entry_id", "gloss_en", "senses"},
	{"entry_id", "field_key", "custom_fields"},
	{"entry_id", "field_value", "custom_fields"},
	{"entry_id", "lemma", "lexemes"},
	{"entry_id", "lemma_card", "lexemes"},
	{"entry_id", "value", "forms"},
	{"id", "note", "entries"},
	{"entry_id", "government", "verb_details"},
	{"entry_id", "literal_english", "expression_details"},
	{"entry_id", "explanation", "pattern_details"},
}

// Find returns the ids of entries with any text field containing the query
// substring, ignoring case and combining stress marks so that searching for
// "собака" matches a stored "соба́ка". Results are sorted for determinism.
func (db *DB) Find(query string) ([]string, error) {
	needle := domain.NormalizeForSearch(query)
	found := map[string]struct{}{}
	for _, src := range searchSources {
		q := fmt.Sprintf("SELECT %s, %s FROM %s", src.idCol, src.textCol, src.table)
		rows, err := db.sql.Query(q)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var id string
			var text sql.NullString
			if err := rows.Scan(&id, &text); err != nil {
				rows.Close()
				return nil, err
			}
			if text.Valid && strings.Contains(domain.NormalizeForSearch(text.String), needle) {
				found[id] = struct{}{}
			}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, err
		}
		rows.Close()
	}
	ids := make([]string, 0, len(found))
	for id := range found {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids, nil
}

func ensureID(id string) string {
	if id == "" {
		return newID()
	}
	return id
}

func nullString(s *string) any {
	if s == nil {
		return nil
	}
	return *s
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func fmtTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

func parseTime(s string) time.Time {
	t, err := time.Parse(time.RFC3339Nano, s)
	if err != nil {
		return time.Time{}
	}
	return t
}
