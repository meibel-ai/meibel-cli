package cmd

import (
	"github.com/spf13/cobra"
)

var tablesCmd = &cobra.Command{
	Use:   "tables",
	Short: "Manage table and column descriptions for AI context",
	Long:  `Commands for managing Tables resources.`,
}

func init() {
	datasourcesCmd.AddCommand(tablesCmd)
}
