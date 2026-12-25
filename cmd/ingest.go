package cmd

import (
	"github.com/spf13/cobra"
)

var ingestCmd = &cobra.Command{
	Use:   "ingest",
	Short: "Trigger and monitor datasource ingestion",
	Long:  `Commands for managing Ingest resources.`,
}

func init() {
	datasourcesCmd.AddCommand(ingestCmd)
}
