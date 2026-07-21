package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"rushw/src/internal/app"
	"rushw/src/internal/domain"
	"rushw/src/internal/jsonio"
	"rushw/src/internal/tui"
)

func newAddCmd() *cobra.Command {
	add := &cobra.Command{
		Use:   "add [type]",
		Short: "Add one or more entries interactively or from JSON",
		Long: "Add entries. With --from/--stdin, reads one entry or a JSON array; " +
			"otherwise opens the interactive form. Type-specific subcommands are also available.",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAdd(cmd, nil)
		},
	}
	addInputFlags(add)
	for _, spec := range domain.AllSpecs() {
		add.AddCommand(newAddTypeCmd(spec))
	}
	return add
}

func newAddTypeCmd(spec domain.EntryTypeSpec) *cobra.Command {
	s := spec
	return &cobra.Command{
		Use:   s.UserName,
		Short: fmt.Sprintf("Add a %s entry", s.UserName),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runAdd(cmd, &s)
		},
	}
}

// runAdd handles both JSON and interactive add. expected constrains the entry
// type when invoked via a type subcommand.
func runAdd(cmd *cobra.Command, expected *domain.EntryTypeSpec) error {
	svc, closeFn, err := openService()
	if err != nil {
		return err
	}
	defer closeFn()

	data, hasInput, err := readJSONInput(cmd)
	if err != nil {
		return err
	}
	if hasInput {
		return addFromJSON(cmd, svc, data, expected)
	}
	return addInteractive(cmd, svc, expected)
}

func addFromJSON(cmd *cobra.Command, svc *app.Service, data []byte, expected *domain.EntryTypeSpec) error {
	entries, err := jsonio.Decode(data)
	if err != nil {
		return err
	}
	for i, e := range entries {
		if expected != nil && e.Type != expected.Type {
			return fmt.Errorf("entry %d: expected type %s, got %s", i, expected.UserName, e.Type)
		}
		if err := svc.Create(e); err != nil {
			return fmt.Errorf("entry %d: %w", i, err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Created %s entry %s\n", e.Type, e.ID)
	}
	return nil
}

func addInteractive(cmd *cobra.Command, svc *app.Service, expected *domain.EntryTypeSpec) error {
	spec := expected
	if spec == nil {
		chosen, err := pickType()
		if err != nil || chosen == nil {
			return err
		}
		spec = chosen
	}
	e, saved, err := tui.RunForm(*spec, tui.ModeAdd, nil)
	if err != nil || !saved {
		return err
	}
	if err := svc.Create(e); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Created %s entry %s\n", e.Type, e.ID)
	return nil
}

func pickType() (*domain.EntryTypeSpec, error) {
	specs := domain.AllSpecs()
	labels := make([]string, len(specs))
	for i, s := range specs {
		labels[i] = domain.Humanize(s.UserName)
	}
	choice, err := tui.RunSelect("Choose an entry type", labels)
	if err != nil || choice < 0 {
		return nil, err
	}
	return &specs[choice], nil
}
