package cmd

import (
	"github.com/spf13/cobra"
)

var deploymentsCmd = &cobra.Command{
	Use:   "deployments",
	Short: "Named pins on an agent's versions",
	Long:  `Commands for managing Deployments resources.`,
}

func init() {
	agentsCmd.AddCommand(deploymentsCmd)
}
