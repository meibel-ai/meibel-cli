package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var versionsGetCmd = &cobra.Command{
	Use:   "get <agent-id> <version>",
	Short: "Get Agent Version",
	Long:  `One version of the agent, with its full configuration.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  version: A version of the agent: its id, its number, or "latest" (the newest saved version).`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel api agents versions get <agent-id> <version>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		version := args[1]

		sp := tui.StartSpinner("Get Agent Version")
		result, err := client.Agents.Versions.Get(ctx, agentId, version)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	versionsCmd.AddCommand(versionsGetCmd)

}
