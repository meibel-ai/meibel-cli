package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	fileUploadsListContentPrefix string
	fileUploadsListContentContinuationToken string
	fileUploadsListContentLimit int64
)

var fileUploadsListContentCmd = &cobra.Command{
	Use:   "list-content <datasource-id>",
	Short: "List Content",
	Long:  `Lists the files uploaded to this datasource, one folder level at a time: folders first, then files, each by name. Page through a large folder with 'limit' and 'continuation_token'. This lists only what was uploaded to Meibel. A datasource that syncs from an integration or bucket returns nothing here even though it has files; list those with 'GET /datasources/{datasource_id}/data-elements'.

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources file-uploads list-content <datasource-id> --prefix=<value> --continuation-token=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		opts := &sdk.FileUploadsListContentOptions{}
		if cmd.Flags().Changed("prefix") {
			opts.Prefix = &fileUploadsListContentPrefix
		}
		if cmd.Flags().Changed("continuation-token") {
			opts.ContinuationToken = &fileUploadsListContentContinuationToken
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &fileUploadsListContentLimit
		}

		iter := client.Datasources.FileUploads.ListContent(ctx, datasourceId, opts)

		sp := tui.StartSpinner("List Content")
		var items []interface{}
		for iter.Next(ctx) {
			items = append(items, iter.Item())
		}
		sp.Stop()
		if err := iter.Err(); err != nil {
			return err
		}

		return output.Print(items)
	},
}

func init() {
	fileUploadsCmd.AddCommand(fileUploadsListContentCmd)

	fileUploadsListContentCmd.Flags().StringVarP(&fileUploadsListContentPrefix, "prefix", "", "", "Folder to list, such as `reports/2026`. Omit for the top level")
	fileUploadsListContentCmd.Flags().StringVarP(&fileUploadsListContentContinuationToken, "continuation-token", "", "", "The previous page's `continuation_token`, to get the next page")
	fileUploadsListContentCmd.Flags().Int64VarP(&fileUploadsListContentLimit, "limit", "", 1000, "Maximum entries (folders and files) per page")
}
