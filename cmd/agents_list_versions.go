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
	Long:  `The agent's versions, newest first, each with whether it is published. For version numbers, the change history and restore, see '/agents/{agent_id}/versions/history' and '/agents/{agent_id}/versions/{version}'.

With a version id (deprecated): the versions of the agent that version belongs to, as before.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent). A version id ('id') is still accepted here and behaves exactly as before; that use is deprecated, and responses to it carry the 'Deprecation' and 'Link' headers (RFC 9745). See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api agents list-versions <agent-id> --published=<value> --offset=<value>",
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
