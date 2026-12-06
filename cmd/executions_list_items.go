package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	executionsListItemsAfter string
	executionsListItemsLimit int64
)

var executionsListItemsCmd = &cobra.Command{
	Use:   "list-items <execution-id>",
	Short: "List Batch Execution Items",
	Long:  `One page of a batch execution's items, running or finished, ordered by data_element_id.

Each item carries its live state and, once an attempt has settled, 'result': its full result (outputs,
error, warnings, issues, attempts, timestamps). This is where a batch's per-item results are read;
'GET /batch-executions/id/{execution_id}' no longer returns them for batches run since DEL-1890
('items_paged: true'). Follow 'next_after' until it is null.

Arguments:
  execution-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel batches executions list-items <execution-id> --after=<value> --limit=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		executionId := args[0]

		opts := &sdk.ExecutionsListItemsOptions{}
		if cmd.Flags().Changed("after") {
			opts.After = &executionsListItemsAfter
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &executionsListItemsLimit
		}

		sp := tui.StartSpinner("List Batch Execution Items")
		result, err := client.Batches.Executions.ListItems(ctx, executionId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	executionsCmd.AddCommand(executionsListItemsCmd)

	executionsListItemsCmd.Flags().StringVarP(&executionsListItemsAfter, "after", "", "", "Return items after this data_element_id (the previous page's next_after)")
	executionsListItemsCmd.Flags().Int64VarP(&executionsListItemsLimit, "limit", "", 500, "Items per page")
}
