package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var sessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "View session details across agents",
	Long:  `Commands for managing Sessions resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(sessionsCmd)
}
