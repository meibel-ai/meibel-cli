package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var deploymentsListAgentCmd = &cobra.Command{
	Use:   "list-agent <agent-id>",
	Short: "List Agent Deployments",
	Long:  `The agent's deployments, its system deployment first.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents deployments list-agent <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		sp := tui.StartSpinner("List Agent Deployments")
		result, err := client.Agents.Deployments.ListAgent(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsListAgentCmd)

}
