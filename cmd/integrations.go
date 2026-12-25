package cmd

import (
	"github.com/spf13/cobra"
)

var integrationsCmd = &cobra.Command{
	Use:   "integrations",
	Short: "Read the integrations a datasource can be built on",
	Long:  `Commands for managing Integrations resources.`,
}

func init() {
	apiCmd.AddCommand(integrationsCmd)
}
