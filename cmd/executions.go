package cmd

import (
	"github.com/spf13/cobra"
)

var executionsCmd = &cobra.Command{
	Use:   "executions",
	Short: "Run, monitor, and manage batch executions",
	Long:  `Commands for managing Executions resources.`,
}

func init() {
	batchesCmd.AddCommand(executionsCmd)
}
