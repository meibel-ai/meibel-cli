package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	fileUploadsListUploadsLimit int64
)

var fileUploadsListUploadsCmd = &cobra.Command{
	Use:   "list <datasource-id>",
	Short: "List Uploads",
	Long:  `List Uploads

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources file-uploads list <datasource-id> --limit=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		opts := &sdk.FileUploadsListUploadsOptions{}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &fileUploadsListUploadsLimit
		}

		sp := tui.StartSpinner("List Uploads")
		result, err := client.Datasources.FileUploads.ListUploads(ctx, datasourceId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	fileUploadsCmd.AddCommand(fileUploadsListUploadsCmd)

	fileUploadsListUploadsCmd.Flags().Int64VarP(&fileUploadsListUploadsLimit, "limit", "", 100, "Maximum uploads to return, newest first")
}
