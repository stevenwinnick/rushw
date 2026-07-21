package cli

import (
	"io"
	"os"

	"github.com/spf13/cobra"
)

// addInputFlags registers the JSON input flags shared by add and edit.
func addInputFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().String("from", "", "read entry JSON from a file")
	cmd.PersistentFlags().Bool("stdin", false, "read entry JSON from standard input")
}

// readJSONInput returns JSON bytes when --from or --stdin is set. The boolean
// reports whether non-interactive input was provided.
func readJSONInput(cmd *cobra.Command) ([]byte, bool, error) {
	if from, _ := cmd.Flags().GetString("from"); from != "" {
		data, err := os.ReadFile(from)
		return data, true, err
	}
	if stdin, _ := cmd.Flags().GetBool("stdin"); stdin {
		data, err := io.ReadAll(cmd.InOrStdin())
		return data, true, err
	}
	return nil, false, nil
}
