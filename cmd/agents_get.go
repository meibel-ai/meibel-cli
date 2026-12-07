package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var agentsGetCmd = &cobra.Command{
	Use:   "get <agent-id>",
	Short: "Get Agent",
	Long:  `Read the agent: its current version's configuration ('id' is that version's id, 'version' its two-word name), its permanent 'agent_id' and its 'system_deployment_id'. 'last_execution_status' and 'last_execution_time' are those of the agent's newest session on any version.

With a version id (deprecated): that version, as before; its last execution is that version's.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent). A version id ('id') is still accepted here and behaves exactly as before; that use is deprecated, and responses to it carry the 'Deprecation' and 'Link' headers (RFC 9745). See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents get <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		sp := tui.StartSpinner("Get Agent")
		result, err := client.Agents.Get(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsCmd.AddCommand(agentsGetCmd)

}
