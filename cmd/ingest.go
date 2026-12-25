package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var ingestCmd = &cobra.Command{
	Use:   "ingest",
	Short: "Trigger and monitor datasource ingestion",
	Long:  `Commands for managing Ingest resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	datasourcesCmd.AddCommand(ingestCmd)
}
