package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var deploymentsGetAgentCmd = &cobra.Command{
	Use:   "get-agent <agent-id> <name>",
	Short: "Get Agent Deployment",
	Long:  `Get Agent Deployment

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  name: The deployment's name.`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel agents deployments get-agent <agent-id> <name>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		name := args[1]

		sp := tui.StartSpinner("Get Agent Deployment")
		result, err := client.Agents.Deployments.GetAgent(ctx, agentId, name)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsGetAgentCmd)

}
