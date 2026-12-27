package cmd

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	datasourcesCreateName string
	datasourcesCreateDescription string
	datasourcesCreateConnector string
	datasourcesCreateMetadataConfig string
	datasourcesCreateParsePriority string
	datasourcesCreateSyncSchedule string
)

var datasourcesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create Datasource",
	Long:  `Create Datasource`,
	Example: "meibel api datasources create",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		opts := sdk.DatasourcesCreateOptions{}
		opts.Name = datasourcesCreateName
		if datasourcesCreateDescription != "" {
			opts.Description = &datasourcesCreateDescription
		}
		if datasourcesCreateConnector != "" {
			var v sdk.ConnectorConfig
			if err := json.Unmarshal([]byte(datasourcesCreateConnector), &v); err != nil {
				return fmt.Errorf("invalid JSON for --connector: %w", err)
			}
			opts.Connector = &v
		}
		if datasourcesCreateMetadataConfig != "" {
			opts.MetadataConfig = datasourcesCreateMetadataConfig
		}
		if datasourcesCreateParsePriority != "" {
			v := sdk.ParsePriority(datasourcesCreateParsePriority)
			opts.ParsePriority = &v
		}
		if datasourcesCreateSyncSchedule != "" {
			opts.SyncSchedule = &datasourcesCreateSyncSchedule
		}

		sp := tui.StartSpinner("Create Datasource")
		result, err := client.Datasources.Create(ctx, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	datasourcesCmd.AddCommand(datasourcesCreateCmd)

	datasourcesCreateCmd.Flags().StringVar(&datasourcesCreateName, "name", "", "Human-readable datasource name")
	datasourcesCreateCmd.MarkFlagRequired("name")
	datasourcesCreateCmd.Flags().StringVar(&datasourcesCreateDescription, "description", "", "What this datasource contains")
	datasourcesCreateCmd.Flags().StringVar(&datasourcesCreateConnector, "connector", "", "Connection configuration — omit for file-upload datasources")
	datasourcesCreateCmd.Flags().StringVar(&datasourcesCreateMetadataConfig, "metadata-config", "", "Optional metadata extraction config to apply after creation")
	datasourcesCreateCmd.Flags().StringVar(&datasourcesCreateParsePriority, "parse-priority", "", "Parse priority for this datasource's ingests. Defaults to 'standard'")
	datasourcesCreateCmd.Flags().StringVar(&datasourcesCreateSyncSchedule, "sync-schedule", "", "How often to re-sync: 'manual', 'hourly', 'daily', 'weekly', 'monthly', or a 5-field cron expression (minute hour day-of-month month day-of-week, e.g. '0 6 * * 1' for Mondays at 06:00). The daily, weekly and monthly keywords run at the time of this request; use cron to pick the time. Defaults to 'manual'")
}
