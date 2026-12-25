package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var tablesCmd = &cobra.Command{
	Use:   "tables",
	Short: "Manage table and column descriptions for AI context",
	Long:  `Commands for managing Tables resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	datasourcesCmd.AddCommand(tablesCmd)
}
