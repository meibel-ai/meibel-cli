package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	ingestTriggerParsePriority string
)

var ingestTriggerCmd = &cobra.Command{
	Use:   "trigger <datasource-id>",
	Short: "Trigger Ingest",
	Long:  `Trigger Ingest

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources ingest trigger <datasource-id> --parse-priority=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		opts := &sdk.IngestTriggerOptions{}
		if cmd.Flags().Changed("parse-priority") {
			v := sdk.ParsePriority(ingestTriggerParsePriority)
			opts.ParsePriority = &v
		}

		sp := tui.StartSpinner("Trigger Ingest")
		result, err := client.Datasources.Ingest.TriggerWithOptions(ctx, datasourceId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	ingestCmd.AddCommand(ingestTriggerCmd)

	ingestTriggerCmd.Flags().StringVarP(&ingestTriggerParsePriority, "parse-priority", "", "", "Parse priority for this ingest only, overriding the datasource's own. Omit to use the datasource's priority")
}
