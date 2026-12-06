package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	agentsListVersionsPublished bool
	agentsListVersionsOffset int64
	agentsListVersionsLimit int64
)

var agentsListVersionsCmd = &cobra.Command{
	Use:   "list-versions <agent-id>",
	Short: "List Agent Versions",
	Long:  `**Deprecated.** Use 'GET /agents/id/{agent_id}/versions' instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id

The versions of the agent this version belongs to.

Arguments:
  agent-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents list-versions <agent-id> --published=<value> --offset=<value>",
	Deprecated: "use \"list-agent-by-id\" instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		opts := &sdk.AgentsListVersionsOptions{}
		if cmd.Flags().Changed("published") {
			opts.Published = &agentsListVersionsPublished
		}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &agentsListVersionsOffset
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &agentsListVersionsLimit
		}

		iter := client.Agents.ListVersions(ctx, agentId, opts)

		sp := tui.StartSpinner("List Agent Versions")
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
	agentsCmd.AddCommand(agentsListVersionsCmd)

	agentsListVersionsCmd.Flags().BoolVarP(&agentsListVersionsPublished, "published", "", false, "If true, return only published versions. If omitted, return all versions.")
	agentsListVersionsCmd.Flags().Int64VarP(&agentsListVersionsOffset, "offset", "", 0, "Number of items to skip")
	agentsListVersionsCmd.Flags().Int64VarP(&agentsListVersionsLimit, "limit", "", 0, "Maximum number of items to return")
}
