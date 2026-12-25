package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var versionsCmd = &cobra.Command{
	Use:   "versions",
	Short: "An agent's numbered versions, their history, and restore",
	Long:  `Commands for managing Versions resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	agentsCmd.AddCommand(versionsCmd)
}
