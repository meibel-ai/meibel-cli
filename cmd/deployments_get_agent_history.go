package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	deploymentsGetAgentHistoryLimit int64
	deploymentsGetAgentHistoryOffset int64
)

var deploymentsGetAgentHistoryCmd = &cobra.Command{
	Use:   "get-agent-history <agent-id> <name>",
	Short: "Get Agent Deployment History",
	Long:  `Every change to the deployment, newest first.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  name: The deployment's name.`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel agents deployments get-agent-history <agent-id> <name> --limit=<value> --offset=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		name := args[1]

		opts := &sdk.DeploymentsGetAgentHistoryOptions{}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &deploymentsGetAgentHistoryLimit
		}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &deploymentsGetAgentHistoryOffset
		}

		sp := tui.StartSpinner("Get Agent Deployment History")
		result, err := client.Agents.Deployments.GetAgentHistory(ctx, agentId, name, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsGetAgentHistoryCmd)

	deploymentsGetAgentHistoryCmd.Flags().Int64VarP(&deploymentsGetAgentHistoryLimit, "limit", "", 100, "Maximum number of items to return")
	deploymentsGetAgentHistoryCmd.Flags().Int64VarP(&deploymentsGetAgentHistoryOffset, "offset", "", 0, "Number of items to skip")
}
