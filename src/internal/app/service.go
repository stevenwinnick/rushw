// Package app provides the application services that orchestrate validation,
// persistence, card generation, and export on top of the domain and store
// layers. The CLI and interactive UI both drive entries through this service.
package app

import (
	"errors"
	"fmt"

	"rushw/src/internal/cards"
	"rushw/src/internal/domain"
	"rushw/src/internal/export"
	"rushw/src/internal/store"
)

// Service is the application entry point for entry operations.
type Service struct {
	db *store.DB
}

// New returns a Service backed by the given store.
func New(db *store.DB) *Service { return &Service{db: db} }

// Create validates and persists a new entry, assigning a fresh id.
func (s *Service) Create(e *domain.Entry) error {
	e.ID = ""
	for i := range e.Cues {
		e.Cues[i].ID = ""
	}
	if err := domain.Validate(e); err != nil {
		return err
	}
	return s.db.Save(e)
}

// Update validates and persists changes to an existing entry, preserving child
// identifiers so card identity stays stable.
func (s *Service) Update(e *domain.Entry) error {
	if e.ID == "" {
		return errors.New("update requires an entry id")
	}
	existing, err := s.db.Get(e.ID)
	if err != nil {
		return err
	}
	if existing.Type != e.Type {
		return fmt.Errorf("cannot change entry type from %s to %s", existing.Type, e.Type)
	}
	mergeIDs(existing, e)
	if err := domain.Validate(e); err != nil {
		return err
	}
	return s.db.Save(e)
}

// Get loads an entry by id.
func (s *Service) Get(id string) (*domain.Entry, error) { return s.db.Get(id) }

// Delete removes an entry and its dependent rows.
func (s *Service) Delete(id string) error { return s.db.Delete(id) }

// Find returns ids of entries whose text fields contain the query.
func (s *Service) Find(query string) ([]string, error) { return s.db.Find(query) }

// List returns summaries of all entries.
func (s *Service) List() ([]store.EntrySummary, error) { return s.db.List() }

// Cards returns the derived cards for an entry.
func (s *Service) Cards(id string) ([]cards.Card, error) {
	e, err := s.db.Get(id)
	if err != nil {
		return nil, err
	}
	return cards.Generate(e), nil
}

// Export writes the cards of the given entries (or all entries when ids is
// empty) to an Anki import file. Cards are ordered by entry creation for
// determinism.
func (s *Service) Export(ids []string, opts export.Options) (int, error) {
	if len(ids) == 0 {
		summaries, err := s.db.List()
		if err != nil {
			return 0, err
		}
		ids = make([]string, len(summaries))
		for i, sum := range summaries {
			ids[i] = sum.ID
		}
	}
	var all []cards.Card
	for _, id := range ids {
		e, err := s.db.Get(id)
		if err != nil {
			return 0, err
		}
		all = append(all, cards.Generate(e)...)
	}
	if err := export.Export(all, opts); err != nil {
		return 0, err
	}
	return len(all), nil
}

// mergeIDs copies child-row identifiers from an existing entry onto an incoming
// one by natural key (sense gloss, custom key, lexeme role, form kind) so an
// edit that does not restate ids still preserves them. Ids already present on
// the incoming entry are respected.
func mergeIDs(existing, incoming *domain.Entry) {
	usedSense := map[string]bool{}
	for i := range incoming.Cues {
		if incoming.Cues[i].ID != "" {
			continue
		}
		for _, ex := range existing.Cues {
			if ex.GlossEN == incoming.Cues[i].GlossEN && !usedSense[ex.ID] {
				incoming.Cues[i].ID = ex.ID
				usedSense[ex.ID] = true
				break
			}
		}
	}

	usedCustom := map[string]bool{}
	for i := range incoming.Custom {
		if incoming.Custom[i].ID != "" {
			continue
		}
		for _, ex := range existing.Custom {
			if ex.Key == incoming.Custom[i].Key && !usedCustom[ex.ID] {
				incoming.Custom[i].ID = ex.ID
				usedCustom[ex.ID] = true
				break
			}
		}
	}

	for i := range incoming.Lexemes {
		if incoming.Lexemes[i].ID != "" {
			continue
		}
		if ex, ok := existing.Lexeme(incoming.Lexemes[i].Role); ok {
			incoming.Lexemes[i].ID = ex.ID
		}
	}

	for i := range incoming.Forms {
		if incoming.Forms[i].ID != "" {
			continue
		}
		for _, ex := range existing.Forms {
			if ex.Kind == incoming.Forms[i].Kind {
				incoming.Forms[i].ID = ex.ID
				break
			}
		}
	}
}
