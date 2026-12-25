package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var batchesCmd = &cobra.Command{
	Use:   "batches",
	Short: "Create and manage batch processing definitions",
	Long:  `Commands for managing Batches resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(batchesCmd)
}
