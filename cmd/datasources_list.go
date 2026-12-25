package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	datasourcesListPageCursor string
	datasourcesListPageSize int64
)

var datasourcesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Datasources",
	Long:  `List Datasources`,
	Example: "meibel api datasources list --page-cursor=<value> --page-size=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		opts := &sdk.DatasourcesListOptions{}
		if cmd.Flags().Changed("page-cursor") {
			opts.PageCursor = &datasourcesListPageCursor
		}
		if cmd.Flags().Changed("page-size") {
			opts.PageSize = &datasourcesListPageSize
		}

		sp := tui.StartSpinner("List Datasources")
		result, err := client.Datasources.ListWithOptions(ctx, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	datasourcesCmd.AddCommand(datasourcesListCmd)

	datasourcesListCmd.Flags().StringVarP(&datasourcesListPageCursor, "page-cursor", "", "", "Cursor for the next page, from a previous page's `next_cursor`")
	datasourcesListCmd.Flags().Int64VarP(&datasourcesListPageSize, "page-size", "", 0, "Page through datasources this many at a time. Omit both `page_size` and `page_cursor` to get every datasource in one response")
}
