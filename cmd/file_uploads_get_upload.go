package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var fileUploadsGetUploadCmd = &cobra.Command{
	Use:   "get <upload-id> <datasource-id>",
	Short: "Get Upload",
	Long:  `Get Upload

Arguments:
  upload-id: required
  datasource-id: required`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel api datasources file-uploads get <upload-id> <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		uploadId := args[0]
		datasourceId := args[1]

		sp := tui.StartSpinner("Get Upload")
		result, err := client.Datasources.FileUploads.GetUpload(ctx, uploadId, datasourceId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	fileUploadsCmd.AddCommand(fileUploadsGetUploadCmd)

}
