package cmd

import (
	"github.com/spf13/cobra"
)

var executionPoliciesCmd = &cobra.Command{
	Use:   "execution-policies",
	Short: "Manage execution policies",
	Long:  `Commands for managing ExecutionPolicies resources.`,
}

func init() {
	apiCmd.AddCommand(executionPoliciesCmd)
}
