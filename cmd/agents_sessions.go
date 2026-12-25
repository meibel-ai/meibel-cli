package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var agentsSessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "Create, manage, and chat with agent sessions",
	Long:  `Commands for managing AgentsSessions resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	agentsCmd.AddCommand(agentsSessionsCmd)
}
