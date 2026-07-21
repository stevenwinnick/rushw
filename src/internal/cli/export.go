package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"rushw/src/internal/export"
)

func newExportCmd() *cobra.Command {
	opts := export.Options{}
	cmd := &cobra.Command{
		Use:   "export [ENTRY_ID...]",
		Short: "Export cards to an Anki-importable text file",
		Long:  "Export the cards of the given entries, or all entries when no ids are given.",
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, closeFn, err := openService()
			if err != nil {
				return err
			}
			defer closeFn()

			n, err := svc.Export(args, opts)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Exported %d cards to %s\n", n, opts.OutputPath)
			return nil
		},
	}
	cmd.Flags().StringVarP(&opts.OutputPath, "output", "o", "rushw_export.txt", "output file path")
	cmd.Flags().StringVar(&opts.Deck, "deck", export.DefaultDeck, "target Anki deck name")
	cmd.Flags().StringVar(&opts.Notetype, "notetype", export.DefaultNotetype, "Anki note type name")
	return cmd
}
