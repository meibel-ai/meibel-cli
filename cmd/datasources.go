package cmd

import (
	"github.com/spf13/cobra"
)

var datasourcesCmd = &cobra.Command{
	Use:   "datasources",
	Short: "Manage data source connections",
	Long:  `Commands for managing Datasources resources.`,
}

func init() {
	apiCmd.AddCommand(datasourcesCmd)
}
