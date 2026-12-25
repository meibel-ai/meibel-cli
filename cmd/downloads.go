package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var downloadsCmd = &cobra.Command{
	Use:   "downloads",
	Short: "Export datasources as downloadable files",
	Long:  `Commands for managing Downloads resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	datasourcesCmd.AddCommand(downloadsCmd)
}
