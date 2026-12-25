package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "Create, manage, and publish AI agents",
	Long:  `Commands for managing Agents resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(agentsCmd)
}
