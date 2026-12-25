package cmd

import (
	"github.com/spf13/cobra"
)

var downloadsCmd = &cobra.Command{
	Use:   "downloads",
	Short: "Export datasources as downloadable files",
	Long:  `Commands for managing Downloads resources.`,
}

func init() {
	datasourcesCmd.AddCommand(downloadsCmd)
}
