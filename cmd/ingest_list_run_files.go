package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var ingestListRunFilesCmd = &cobra.Command{
	Use:   "list-run-files <run-id> <datasource-id>",
	Short: "List Ingest Run Files",
	Long:  `List Ingest Run Files

Arguments:
  run-id: required
  datasource-id: required`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel api datasources ingest list-run-files <run-id> <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		runId := args[0]
		datasourceId := args[1]

		sp := tui.StartSpinner("List Ingest Run Files")
		result, err := client.Datasources.Ingest.ListRunFiles(ctx, runId, datasourceId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	ingestCmd.AddCommand(ingestListRunFilesCmd)

}
