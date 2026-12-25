package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var integrationsCmd = &cobra.Command{
	Use:   "integrations",
	Short: "Read the integrations a datasource can be built on",
	Long:  `Commands for managing Integrations resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(integrationsCmd)
}
