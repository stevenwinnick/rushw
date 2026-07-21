package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"rushw/src/internal/app"
	"rushw/src/internal/jsonio"
	"rushw/src/internal/tui"
)

func newEditCmd() *cobra.Command {
	edit := &cobra.Command{
		Use:   "edit [ENTRY_ID]",
		Short: "Edit an entry interactively or from JSON",
		Long: "Edit an entry. With --from/--stdin, each JSON entry must include its id; " +
			"otherwise pass an ENTRY_ID to open the interactive form.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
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
				return editFromJSON(cmd, svc, data)
			}
			if len(args) != 1 {
				return fmt.Errorf("provide an ENTRY_ID or use --from/--stdin")
			}
			return editInteractive(cmd, svc, args[0])
		},
	}
	addInputFlags(edit)
	return edit
}

func editFromJSON(cmd *cobra.Command, svc *app.Service, data []byte) error {
	entries, err := jsonio.Decode(data)
	if err != nil {
		return err
	}
	for i, e := range entries {
		if e.ID == "" {
			return fmt.Errorf("entry %d: editing requires an id", i)
		}
		if err := svc.Update(e); err != nil {
			return fmt.Errorf("entry %d (%s): %w", i, e.ID, err)
		}
		fmt.Fprintf(cmd.OutOrStdout(), "Updated %s entry %s\n", e.Type, e.ID)
	}
	return nil
}

func editInteractive(cmd *cobra.Command, svc *app.Service, id string) error {
	e, err := svc.Get(id)
	if err != nil {
		return err
	}
	edited, saved, err := tui.RunForm(e.Spec(), tui.ModeEdit, e)
	if err != nil || !saved {
		return err
	}
	if err := svc.Update(edited); err != nil {
		return err
	}
	fmt.Fprintf(cmd.OutOrStdout(), "Updated entry %s\n", id)
	return nil
}
