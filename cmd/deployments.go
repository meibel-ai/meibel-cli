package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var deploymentsCmd = &cobra.Command{
	Use:   "deployments",
	Short: "Named pins on an agent's versions",
	Long:  `Commands for managing Deployments resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	agentsCmd.AddCommand(deploymentsCmd)
}
