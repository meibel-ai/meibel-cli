package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var dataElementsCmd = &cobra.Command{
	Use:   "data-elements",
	Short: "Manage data elements within datasources",
	Long:  `Commands for managing DataElements resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	datasourcesCmd.AddCommand(dataElementsCmd)
}
