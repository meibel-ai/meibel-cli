package cmd

import (
	"github.com/spf13/cobra"
)

var sessionsCmd = &cobra.Command{
	Use:   "sessions",
	Short: "View session details across agents",
	Long:  `Commands for managing Sessions resources.`,
}

func init() {
	apiCmd.AddCommand(sessionsCmd)
}
