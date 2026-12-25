package cmd

import (
	"github.com/spf13/cobra"
)

var versionsCmd = &cobra.Command{
	Use:   "versions",
	Short: "An agent's numbered versions, their history, and restore",
	Long:  `Commands for managing Versions resources.`,
}

func init() {
	agentsCmd.AddCommand(versionsCmd)
}
