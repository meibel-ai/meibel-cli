package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	agentsSessionsListOffset int64
	agentsSessionsListLimit int64
	agentsSessionsListSortBy string
	agentsSessionsListSortOrder string
	agentsSessionsListStatus string
)

var agentsSessionsListCmd = &cobra.Command{
	Use:   "list <agent-id>",
	Short: "List Sessions",
	Long:  `**Deprecated.** Use 'GET /agents/id/{agent_id}/sessions' instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id

Sessions of one version (by version id).

Arguments:
  agent-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions list <agent-id> --offset=<value> --limit=<value>",
	Deprecated: "use \"list-by-id\" instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		opts := &sdk.AgentsSessionsListOptions{}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &agentsSessionsListOffset
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &agentsSessionsListLimit
		}
		if cmd.Flags().Changed("sort-by") {
			opts.SortBy = &agentsSessionsListSortBy
		}
		if cmd.Flags().Changed("sort-order") {
			opts.SortOrder = &agentsSessionsListSortOrder
		}
		if cmd.Flags().Changed("status") {
			opts.Status = &agentsSessionsListStatus
		}

		iter := client.Agents.Sessions.List(ctx, agentId, opts)

		sp := tui.StartSpinner("List Sessions")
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
	agentsSessionsCmd.AddCommand(agentsSessionsListCmd)

	agentsSessionsListCmd.Flags().Int64VarP(&agentsSessionsListOffset, "offset", "", 0, "Number of items to skip")
	agentsSessionsListCmd.Flags().Int64VarP(&agentsSessionsListLimit, "limit", "", 10, "Maximum number of items to return")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListSortBy, "sort-by", "", "start_time", "Field to sort by: start_time, status")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListSortOrder, "sort-order", "", "desc", "Sort order: asc or desc")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListStatus, "status", "", "", "Filter by execution status: RUNNING, COMPLETED, FAILED, CANCELED, TERMINATED")
}
