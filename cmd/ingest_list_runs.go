package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	ingestListRunsCursor string
	ingestListRunsLimit int64
)

var ingestListRunsCmd = &cobra.Command{
	Use:   "list-runs <datasource-id>",
	Short: "List Ingest Runs",
	Long:  `List Ingest Runs

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources ingest list-runs <datasource-id> --cursor=<value> --limit=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		opts := &sdk.IngestListRunsOptions{}
		if cmd.Flags().Changed("cursor") {
			opts.Cursor = &ingestListRunsCursor
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &ingestListRunsLimit
		}

		sp := tui.StartSpinner("List Ingest Runs")
		result, err := client.Datasources.Ingest.ListRuns(ctx, datasourceId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	ingestCmd.AddCommand(ingestListRunsCmd)

	ingestListRunsCmd.Flags().StringVarP(&ingestListRunsCursor, "cursor", "", "", "Cursor for pagination")
	ingestListRunsCmd.Flags().Int64VarP(&ingestListRunsLimit, "limit", "", 100, "Maximum runs to return")
}
