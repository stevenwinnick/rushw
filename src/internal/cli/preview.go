package cli

import (
	"github.com/spf13/cobra"

	"rushw/src/internal/jsonio"
	"rushw/src/internal/render"
)

func newPreviewEntryCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "preview-entry ENTRY_ID",
		Short: "Show an entry's stored fields",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, closeFn, err := openService()
			if err != nil {
				return err
			}
			defer closeFn()

			e, err := svc.Get(args[0])
			if err != nil {
				return err
			}
			if asJSON {
				data, err := jsonio.Encode(e)
				if err != nil {
					return err
				}
				cmd.OutOrStdout().Write(data)
				return nil
			}
			cmd.OutOrStdout().Write([]byte(render.Entry(e)))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "output canonical entry JSON")
	return cmd
}

func newPreviewCardsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "preview-cards ENTRY_ID",
		Short: "Show the flashcards an entry will generate",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, closeFn, err := openService()
			if err != nil {
				return err
			}
			defer closeFn()

			cs, err := svc.Cards(args[0])
			if err != nil {
				return err
			}
			cmd.OutOrStdout().Write([]byte(render.Cards(cs)))
			return nil
		},
	}
}
