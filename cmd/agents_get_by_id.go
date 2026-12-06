package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var agentsGetByIdCmd = &cobra.Command{
	Use:   "get-by-id <agent-id>",
	Short: "Get Agent By Id",
	Long:  `Read an agent by its permanent id, with its current version and its system deployment.

Arguments:
  agent-id: The agent's permanent id.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents get-by-id <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		sp := tui.StartSpinner("Get Agent By Id")
		result, err := client.Agents.GetById(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsCmd.AddCommand(agentsGetByIdCmd)

}
