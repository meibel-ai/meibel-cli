package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	agentsDeleteForce bool
)

var agentsDeleteCmd = &cobra.Command{
	Use:   "delete <agent-id>",
	Short: "Delete Agent",
	Long:  `Delete the agent with all its versions, deployments and shares. Refused (409 'agent_has_enabled_deployments') while any deployment other than the system deployment is enabled: disable those first.

With a version id (deprecated): deletes that one version, as before.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent). A version id ('id') is still accepted here and behaves exactly as before; that use is deprecated, and responses to it carry the 'Deprecation' and 'Link' headers (RFC 9745). See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents delete <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		if !agentsDeleteForce {
			fmt.Print("Are you sure? [y/N] ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "y" && confirm != "Y" {
				fmt.Println("Cancelled")
				return nil
			}
		}

		sp := tui.StartSpinner("Delete Agent")
		err := client.Agents.Delete(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	agentsCmd.AddCommand(agentsDeleteCmd)

	agentsDeleteCmd.Flags().BoolVarP(&agentsDeleteForce, "force", "f", false, "skip confirmation prompt")
}
