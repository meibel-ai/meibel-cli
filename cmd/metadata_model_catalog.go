package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var metadataModelCatalogCmd = &cobra.Command{
	Use:   "metadata-model-catalog",
	Short: "Browse available metadata extraction models",
	Long:  `Commands for managing MetadataModelCatalog resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(metadataModelCatalogCmd)
}
