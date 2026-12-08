package cmd

import (
	"context"
	"time"
	"fmt"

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
	agentsSessionsListWhere string
	agentsSessionsListDeployment string
	agentsSessionsListSince string
)

var agentsSessionsListCmd = &cobra.Command{
	Use:   "list <agent-id>",
	Short: "List Sessions",
	Long:  `The agent's sessions across all its versions, newest first, each with the deployment it ran on and who started it. Filter by 'where' (all; latest: sessions on no deployment; tests: builder tests and Try), by 'deployment' (name), by 'since' and by 'status'.

With a version id (deprecated): the sessions of that one version, as before; 'where', 'deployment' and 'since' are refused (422).

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent). A version id ('id') is still accepted here and behaves exactly as before; that use is deprecated, and responses to it carry the 'Deprecation' and 'Link' headers (RFC 9745). See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions list <agent-id> --offset=<value> --limit=<value>",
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
		if cmd.Flags().Changed("where") {
			opts.Where = &agentsSessionsListWhere
		}
		if cmd.Flags().Changed("deployment") {
			opts.Deployment = &agentsSessionsListDeployment
		}
		if cmd.Flags().Changed("since") {
			v, err := time.Parse(time.RFC3339, agentsSessionsListSince)
			if err != nil {
				return fmt.Errorf("--since: want an RFC 3339 time such as 2026-01-02T15:04:05Z: %w", err)
			}
			opts.Since = &v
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
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListSortBy, "sort-by", "", "start_time", "Field to sort by: start_time, status; with an agent's permanent id also last_message_at")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListSortOrder, "sort-order", "", "desc", "Sort order: asc or desc")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListStatus, "status", "", "", "Filter by execution status: RUNNING, COMPLETED, FAILED, CANCELED, TERMINATED")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListWhere, "where", "", "", "all (the default); latest (sessions on no deployment); or tests (builder tests and Try). Only with an agent's permanent id.")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListDeployment, "deployment", "", "", "Only sessions on this deployment, by name. Only with an agent's permanent id.")
	agentsSessionsListCmd.Flags().StringVarP(&agentsSessionsListSince, "since", "", "", "Only sessions started at or after this time. Only with an agent's permanent id. (RFC 3339, e.g. 2026-01-02T15:04:05Z)")
}
