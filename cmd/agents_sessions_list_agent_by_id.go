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
	agentsSessionsListAgentByIdWhere string
	agentsSessionsListAgentByIdDeployment string
	agentsSessionsListAgentByIdSince string
	agentsSessionsListAgentByIdOffset int64
	agentsSessionsListAgentByIdLimit int64
	agentsSessionsListAgentByIdSortBy string
	agentsSessionsListAgentByIdSortOrder string
)

var agentsSessionsListAgentByIdCmd = &cobra.Command{
	Use:   "list-by-id <agent-id>",
	Short: "List Agent Sessions By Id",
	Long:  `The agent's sessions across all its versions, newest first, with where each ran and who started it.

Arguments:
  agent-id: The agent's permanent id.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions list-by-id <agent-id> --where=<value> --deployment=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		opts := &sdk.AgentsSessionsListAgentByIdOptions{}
		if cmd.Flags().Changed("where") {
			opts.Where = &agentsSessionsListAgentByIdWhere
		}
		if cmd.Flags().Changed("deployment") {
			opts.Deployment = &agentsSessionsListAgentByIdDeployment
		}
		if cmd.Flags().Changed("since") {
			v, err := time.Parse(time.RFC3339, agentsSessionsListAgentByIdSince)
			if err != nil {
				return fmt.Errorf("--since: want an RFC 3339 time such as 2026-01-02T15:04:05Z: %w", err)
			}
			opts.Since = &v
		}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &agentsSessionsListAgentByIdOffset
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &agentsSessionsListAgentByIdLimit
		}
		if cmd.Flags().Changed("sort-by") {
			opts.SortBy = &agentsSessionsListAgentByIdSortBy
		}
		if cmd.Flags().Changed("sort-order") {
			opts.SortOrder = &agentsSessionsListAgentByIdSortOrder
		}

		sp := tui.StartSpinner("List Agent Sessions By Id")
		result, err := client.Agents.Sessions.ListAgentById(ctx, agentId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsListAgentByIdCmd)

	agentsSessionsListAgentByIdCmd.Flags().StringVarP(&agentsSessionsListAgentByIdWhere, "where", "", "all", "all; latest (sessions on no deployment); or tests (builder tests and Try)")
	agentsSessionsListAgentByIdCmd.Flags().StringVarP(&agentsSessionsListAgentByIdDeployment, "deployment", "", "", "Only sessions on this deployment, by name")
	agentsSessionsListAgentByIdCmd.Flags().StringVarP(&agentsSessionsListAgentByIdSince, "since", "", "", "Only sessions started at or after this time (RFC 3339, e.g. 2026-01-02T15:04:05Z)")
	agentsSessionsListAgentByIdCmd.Flags().Int64VarP(&agentsSessionsListAgentByIdOffset, "offset", "", 0, "Number of items to skip")
	agentsSessionsListAgentByIdCmd.Flags().Int64VarP(&agentsSessionsListAgentByIdLimit, "limit", "", 20, "Maximum number of items to return")
	agentsSessionsListAgentByIdCmd.Flags().StringVarP(&agentsSessionsListAgentByIdSortBy, "sort-by", "", "start_time", "Field to sort by: start_time, status, last_message_at")
	agentsSessionsListAgentByIdCmd.Flags().StringVarP(&agentsSessionsListAgentByIdSortOrder, "sort-order", "", "desc", "Sort order: asc or desc")
}
