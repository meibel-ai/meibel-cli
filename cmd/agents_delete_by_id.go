package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	agentsDeleteByIdForce bool
)

var agentsDeleteByIdCmd = &cobra.Command{
	Use:   "delete-by-id <agent-id>",
	Short: "Delete Agent By Id",
	Long:  `Delete the agent with all its versions, deployments and shares. Refused (409) while any
deployment other than the system deployment is enabled: disable those first.

Arguments:
  agent-id: The agent's permanent id.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents delete-by-id <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		if !agentsDeleteByIdForce {
			fmt.Print("Are you sure? [y/N] ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "y" && confirm != "Y" {
				fmt.Println("Cancelled")
				return nil
			}
		}

		sp := tui.StartSpinner("Delete Agent By Id")
		err := client.Agents.DeleteById(ctx, agentId)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	agentsCmd.AddCommand(agentsDeleteByIdCmd)

	agentsDeleteByIdCmd.Flags().BoolVarP(&agentsDeleteByIdForce, "force", "f", false, "skip confirmation prompt")
}
