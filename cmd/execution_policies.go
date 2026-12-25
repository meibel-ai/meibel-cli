package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var executionPoliciesCmd = &cobra.Command{
	Use:   "execution-policies",
	Short: "Manage execution policies",
	Long:  `Commands for managing ExecutionPolicies resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(executionPoliciesCmd)
}
