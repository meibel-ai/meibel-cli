package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	executionsListInputDatasourceId string
	executionsListOffset int64
	executionsListLimit int64
	executionsListSortBy string
	executionsListSortOrder string
)

var executionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Batch Executions",
	Long:  `List Batch Executions`,
	Example: "meibel api batches executions list --input-datasource-id=<value> --offset=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		opts := &sdk.ExecutionsListOptions{}
		if cmd.Flags().Changed("input-datasource-id") {
			opts.InputDatasourceId = &executionsListInputDatasourceId
		}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &executionsListOffset
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &executionsListLimit
		}
		if cmd.Flags().Changed("sort-by") {
			opts.SortBy = &executionsListSortBy
		}
		if cmd.Flags().Changed("sort-order") {
			opts.SortOrder = &executionsListSortOrder
		}

		sp := tui.StartSpinner("List Batch Executions")
		result, err := client.Batches.Executions.List(ctx, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	executionsCmd.AddCommand(executionsListCmd)

	executionsListCmd.Flags().StringVarP(&executionsListInputDatasourceId, "input-datasource-id", "", "", "Filter by input datasource ID")
	executionsListCmd.Flags().Int64VarP(&executionsListOffset, "offset", "", 0, "The offset parameter")
	executionsListCmd.Flags().Int64VarP(&executionsListLimit, "limit", "", 0, "The limit parameter")
	executionsListCmd.Flags().StringVarP(&executionsListSortBy, "sort-by", "", "start_time", "Field to sort by: start_time, status")
	executionsListCmd.Flags().StringVarP(&executionsListSortOrder, "sort-order", "", "desc", "The sort-order parameter")
}
