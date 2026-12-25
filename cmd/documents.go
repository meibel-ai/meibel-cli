package cmd

import (
	"github.com/spf13/cobra"
)

var documentsCmd = &cobra.Command{
	Use:   "documents",
	Short: "Parse and transform documents into structured data",
	Long:  `Commands for managing Documents resources.`,
}

func init() {
	apiCmd.AddCommand(documentsCmd)
}
