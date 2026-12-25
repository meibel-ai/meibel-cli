package cmd

import (
	"github.com/spf13/cobra"
)

var batchesCmd = &cobra.Command{
	Use:   "batches",
	Short: "Create and manage batch processing definitions",
	Long:  `Commands for managing Batches resources.`,
}

func init() {
	apiCmd.AddCommand(batchesCmd)
}
