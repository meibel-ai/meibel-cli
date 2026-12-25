package cmd

import (
	"github.com/spf13/cobra"
)

var agentsSessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "Create, manage, and chat with agent sessions",
	Long:  `Commands for managing AgentsSessions resources.`,
}

func init() {
	agentsCmd.AddCommand(agentsSessionsCmd)
}
