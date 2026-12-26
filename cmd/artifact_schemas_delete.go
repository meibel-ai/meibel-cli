package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	artifactSchemasDeleteForce bool
)

var artifactSchemasDeleteCmd = &cobra.Command{
	Use:   "delete <artifact-id>",
	Short: "Delete Artifact Schema",
	Long:  `Delete Artifact Schema

Arguments:
  artifact-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api artifact-schemas delete <artifact-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		artifactId := args[0]

		if !artifactSchemasDeleteForce {
			ok, err := output.ConfirmDelete(args)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Println("Cancelled")
				return nil
			}
		}

		sp := tui.StartSpinner("Delete Artifact Schema")
		err := client.ArtifactSchemas.Delete(ctx, artifactId)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	artifactSchemasCmd.AddCommand(artifactSchemasDeleteCmd)

	artifactSchemasDeleteCmd.Flags().BoolVarP(&artifactSchemasDeleteForce, "force", "f", false, "skip confirmation prompt")
	artifactSchemasDeleteCmd.Flags().BoolVarP(&artifactSchemasDeleteForce, "yes", "y", false, "skip confirmation prompt (same as --force)")
}
