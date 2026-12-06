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
	Long:  `**Deprecated.** Use 'DELETE /agents/id/{agent_id}' instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id

Delete one version (by version id).

Arguments:
  agent-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents delete <agent-id>",
	Deprecated: "use \"delete-by-id\" instead",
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
