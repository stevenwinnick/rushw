package cli

import (
	"bufio"
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"rushw/src/internal/render"
)

func newDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete ENTRY_ID",
		Short: "Delete an entry and its dependent rows",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, closeFn, err := openService()
			if err != nil {
				return err
			}
			defer closeFn()

			id := args[0]
			e, err := svc.Get(id)
			if err != nil {
				return err
			}
			cs, err := svc.Cards(id)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			fmt.Fprint(out, render.Entry(e))
			fmt.Fprintln(out, "\nCards that will be removed:")
			fmt.Fprint(out, render.Cards(cs))

			if !yes {
				fmt.Fprint(out, "\nPermanently delete this entry? [y/N]: ")
				reader := bufio.NewReader(cmd.InOrStdin())
				line, _ := reader.ReadString('\n')
				if a := strings.ToLower(strings.TrimSpace(line)); a != "y" && a != "yes" {
					fmt.Fprintln(out, "Canceled.")
					return nil
				}
			}
			if err := svc.Delete(id); err != nil {
				return err
			}
			fmt.Fprintf(out, "Deleted entry %s\n", id)
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "skip the confirmation prompt")
	return cmd
}
