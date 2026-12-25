package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var documentsCmd = &cobra.Command{
	Use:   "documents",
	Short: "Parse and transform documents into structured data",
	Long:  `Commands for managing Documents resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(documentsCmd)
}
