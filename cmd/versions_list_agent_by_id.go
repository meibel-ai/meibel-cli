package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var versionsListAgentByIdCmd = &cobra.Command{
	Use:   "list-agent-by-id <agent-id>",
	Short: "List Agent Versions By Id",
	Long:  `The agent's versions with their numbers, newest first.

Arguments:
  agent-id: The agent's permanent id.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents versions list-agent-by-id <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		sp := tui.StartSpinner("List Agent Versions By Id")
		result, err := client.Agents.Versions.ListAgentById(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	versionsCmd.AddCommand(versionsListAgentByIdCmd)

}
