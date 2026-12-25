package cmd

import (
	"github.com/spf13/cobra"
)

var agentsCmd = &cobra.Command{
	Use:   "agents",
	Short: "Create, manage, and publish AI agents",
	Long:  `Commands for managing Agents resources.`,
}

func init() {
	apiCmd.AddCommand(agentsCmd)
}
