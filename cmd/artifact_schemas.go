package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var artifactSchemasCmd = &cobra.Command{
	Use:   "artifact-schemas",
	Short: "Define structured output schemas for agent artifacts",
	Long:  `Commands for managing ArtifactSchemas resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(artifactSchemasCmd)
}
