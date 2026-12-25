package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var executionsCmd = &cobra.Command{
	Use:   "executions",
	Short: "Run, monitor, and manage batch executions",
	Long:  `Commands for managing Executions resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	batchesCmd.AddCommand(executionsCmd)
}
