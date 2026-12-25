package cmd

import (
	"github.com/spf13/cobra"
)

var metadataModelCatalogCmd = &cobra.Command{
	Use:   "metadata-model-catalog",
	Short: "Browse available metadata extraction models",
	Long:  `Commands for managing MetadataModelCatalog resources.`,
}

func init() {
	apiCmd.AddCommand(metadataModelCatalogCmd)
}
