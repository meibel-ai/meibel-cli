package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var meCmd = &cobra.Command{
	Use:   "me",
	Short: "The organization and project the API key works in",
	Long:  `Commands for managing Me resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(meCmd)
}
