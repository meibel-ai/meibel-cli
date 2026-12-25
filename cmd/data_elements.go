package cmd

import (
	"github.com/spf13/cobra"
)

var dataElementsCmd = &cobra.Command{
	Use:   "data-elements",
	Short: "Manage data elements within datasources",
	Long:  `Commands for managing DataElements resources.`,
}

func init() {
	datasourcesCmd.AddCommand(dataElementsCmd)
}
