package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var artifactSchemasGetCmd = &cobra.Command{
	Use:   "get <artifact-id>",
	Short: "Get Artifact Schema",
	Long:  `Get Artifact Schema

Arguments:
  artifact-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api artifact-schemas get <artifact-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		artifactId := args[0]

		sp := tui.StartSpinner("Get Artifact Schema")
		result, err := client.ArtifactSchemas.Get(ctx, artifactId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	artifactSchemasCmd.AddCommand(artifactSchemasGetCmd)

}
