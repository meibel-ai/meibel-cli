package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	artifactSchemasCreateDisplayName string
	artifactSchemasCreateType string
	artifactSchemasCreateDescription string
	artifactSchemasCreateRequired bool
	artifactSchemasCreateSchema string
	artifactSchemasCreateMaxSizeBytes int64
	artifactSchemasCreateStorageStrategy string
	artifactSchemasCreateAdditionalProperties string
)

var artifactSchemasCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create Artifact Schema",
	Long:  `Create Artifact Schema`,
	Example: "meibel api artifact-schemas create",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		opts := sdk.ArtifactSchemasCreateOptions{}
		opts.DisplayName = artifactSchemasCreateDisplayName
		if artifactSchemasCreateType != "" {
			v := sdk.ArtifactType(artifactSchemasCreateType)
			opts.Type = &v
		}
		if artifactSchemasCreateDescription != "" {
			opts.Description = &artifactSchemasCreateDescription
		}
		if artifactSchemasCreateRequired {
			opts.Required = &artifactSchemasCreateRequired
		}
		opts.Schema = artifactSchemasCreateSchema
		if artifactSchemasCreateMaxSizeBytes != 0 {
			opts.MaxSizeBytes = &artifactSchemasCreateMaxSizeBytes
		}
		if artifactSchemasCreateStorageStrategy != "" {
			v := sdk.ArtifactStorageStrategy(artifactSchemasCreateStorageStrategy)
			opts.StorageStrategy = &v
		}
		if artifactSchemasCreateAdditionalProperties != "" {
			var v map[string]interface{}
			if err := json.Unmarshal([]byte(artifactSchemasCreateAdditionalProperties), &v); err != nil {
				return fmt.Errorf("invalid JSON for --additional-properties: %w", err)
			}
			opts.AdditionalProperties = v
		}

		sp := tui.StartSpinner("Create Artifact Schema")
		result, err := client.ArtifactSchemas.Create(ctx, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	artifactSchemasCmd.AddCommand(artifactSchemasCreateCmd)

	artifactSchemasCreateCmd.Flags().StringVar(&artifactSchemasCreateDisplayName, "display-name", "", "Human-readable name of the artifact (letters, numbers, and spaces only). Converted to kebab-case internally.")
	artifactSchemasCreateCmd.MarkFlagRequired("display-name")
	artifactSchemasCreateCmd.Flags().StringVar(&artifactSchemasCreateType, "type", "", "Artifact type (json, markdown, csv, yaml, text, html, pdf)")
	artifactSchemasCreateCmd.Flags().StringVar(&artifactSchemasCreateDescription, "description", "", "Description of the artifact")
	artifactSchemasCreateCmd.Flags().BoolVar(&artifactSchemasCreateRequired, "required", false, "Whether agent must produce this artifact")
	artifactSchemasCreateCmd.Flags().StringVar(&artifactSchemasCreateSchema, "schema", "", "Schema definition")
	artifactSchemasCreateCmd.MarkFlagRequired("schema")
	artifactSchemasCreateCmd.Flags().Int64Var(&artifactSchemasCreateMaxSizeBytes, "max-size-bytes", 0, "Maximum artifact size in bytes")
	artifactSchemasCreateCmd.Flags().StringVar(&artifactSchemasCreateStorageStrategy, "storage-strategy", "", "Storage strategy (inline, gcs, auto)")
	artifactSchemasCreateCmd.Flags().StringVar(&artifactSchemasCreateAdditionalProperties, "additional-properties", "", "AdditionalProperties")
}
