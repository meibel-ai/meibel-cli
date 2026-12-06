package cmd

import (
	"github.com/spf13/cobra"
)

var versionsCmd = &cobra.Command{
	Use:   "versions",
	Short: "Manage Versions",
	Long:  `Commands for managing Versions resources.`,
}

func init() {
	agentsCmd.AddCommand(versionsCmd)
}
