package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var datasourcesCmd = &cobra.Command{
	Use:   "datasources",
	Short: "Manage data source connections",
	Long:  `Commands for managing Datasources resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(datasourcesCmd)
}
