// Package cli wires the rushw command tree: an interactive menu at the root and
// subcommands for adding, finding, editing, deleting, previewing, and exporting
// entries. Every mutating command also accepts JSON for non-interactive use.
package cli

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"rushw/src/internal/app"
	"rushw/src/internal/store"
	"rushw/src/internal/tui"
)

var dbPath string

// Execute builds and runs the root command.
func Execute() error {
	root := newRootCmd()
	return root.Execute()
}

func newRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "rushw",
		Short:         "Create structured Russian study entries and export Anki flashcards",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, closeFn, err := openService()
			if err != nil {
				return err
			}
			defer closeFn()
			return tui.RunMenu(svc, os.Stdin, os.Stdout)
		},
	}
	root.PersistentFlags().StringVar(&dbPath, "db", "", "database path (default: $RUSHW_DB or the user config dir)")

	root.AddCommand(
		newAddCmd(),
		newFindCmd(),
		newEditCmd(),
		newDeleteCmd(),
		newPreviewEntryCmd(),
		newPreviewCardsCmd(),
		newExportCmd(),
	)
	return root
}

// openService resolves the database path, opens the store, and returns a
// service plus a close function.
func openService() (*app.Service, func(), error) {
	path, err := resolveDBPath()
	if err != nil {
		return nil, nil, err
	}
	if dir := filepath.Dir(path); dir != "" {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, nil, err
		}
	}
	db, err := store.Open(path)
	if err != nil {
		return nil, nil, err
	}
	return app.New(db), func() { db.Close() }, nil
}

func resolveDBPath() (string, error) {
	if dbPath != "" {
		return dbPath, nil
	}
	if env := os.Getenv("RUSHW_DB"); env != "" {
		return env, nil
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine config dir; pass --db: %w", err)
	}
	return filepath.Join(cfg, "rushw", "rushw.db"), nil
}
