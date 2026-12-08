package cmd

import (
	"github.com/spf13/cobra"
)

var integrationsCmd = &cobra.Command{
	Use:   "integrations",
	Short: "Manage Integrations",
	Long:  `Commands for managing Integrations resources.`,
}

func init() {
	rootCmd.AddCommand(integrationsCmd)
}
