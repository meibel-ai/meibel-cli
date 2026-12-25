package cmd

import (
	"github.com/spf13/cobra"
)

var artifactSchemasCmd = &cobra.Command{
	Use:   "artifact-schemas",
	Short: "Define structured output schemas for agent artifacts",
	Long:  `Commands for managing ArtifactSchemas resources.`,
}

func init() {
	apiCmd.AddCommand(artifactSchemasCmd)
}
