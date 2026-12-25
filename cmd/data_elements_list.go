package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	dataElementsListCursor string
	dataElementsListLimit int64
	dataElementsListStage []string
	dataElementsListStageStatus []string
)

var dataElementsListCmd = &cobra.Command{
	Use:   "list <datasource-id>",
	Short: "List Data Elements",
	Long:  `List Data Elements

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources data-elements list <datasource-id> --cursor=<value> --limit=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		opts := &sdk.DataElementsListOptions{}
		if cmd.Flags().Changed("cursor") {
			opts.Cursor = &dataElementsListCursor
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &dataElementsListLimit
		}
		if cmd.Flags().Changed("stage") {
			opts.Stage = dataElementsListStage
		}
		if cmd.Flags().Changed("stage-status") {
			opts.StageStatus = dataElementsListStageStatus
		}

		iter := client.Datasources.DataElements.List(ctx, datasourceId, opts)

		sp := tui.StartSpinner("List Data Elements")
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
	dataElementsCmd.AddCommand(dataElementsListCmd)

	dataElementsListCmd.Flags().StringVarP(&dataElementsListCursor, "cursor", "", "", "Cursor for pagination")
	dataElementsListCmd.Flags().Int64VarP(&dataElementsListLimit, "limit", "", 100, "Maximum items to return")
	dataElementsListCmd.Flags().StringSliceVarP(&dataElementsListStage, "stage", "", nil, "Only files whose last stage is one of these: `discovery`, `parsing`, `ingestion`. Repeat the parameter for several (repeat the flag or separate values with commas)")
	dataElementsListCmd.Flags().StringSliceVarP(&dataElementsListStageStatus, "stage-status", "", nil, "Only files whose stage status is one of these: `in_progress`, `complete`, `failed`, `partial`. Repeat the parameter for several (repeat the flag or separate values with commas)")
}
