package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var versionsGetAgentHistoryCmd = &cobra.Command{
	Use:   "get-agent-history <agent-id>",
	Short: "Get Agent Version History",
	Long:  `The agent's change history, newest first: saves, restores and publishes, with who and why.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents versions get-agent-history <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		sp := tui.StartSpinner("Get Agent Version History")
		result, err := client.Agents.Versions.GetAgentHistory(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	versionsCmd.AddCommand(versionsGetAgentHistoryCmd)

}
