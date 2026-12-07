package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	deploymentsDeleteAgentChangeNote string
	deploymentsDeleteAgentForce bool
)

var deploymentsDeleteAgentCmd = &cobra.Command{
	Use:   "delete-agent <agent-id> <name>",
	Short: "Delete Agent Deployment",
	Long:  `Delete a deployment. The system deployment is deleted only with its agent.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  name: The deployment's name.`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel agents deployments delete-agent <agent-id> <name> --change-note=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		name := args[1]

		if !deploymentsDeleteAgentForce {
			fmt.Print("Are you sure? [y/N] ")
			var confirm string
			fmt.Scanln(&confirm)
			if confirm != "y" && confirm != "Y" {
				fmt.Println("Cancelled")
				return nil
			}
		}

		opts := &sdk.DeploymentsDeleteAgentOptions{}
		if cmd.Flags().Changed("change-note") {
			opts.ChangeNote = &deploymentsDeleteAgentChangeNote
		}

		sp := tui.StartSpinner("Delete Agent Deployment")
		err := client.Agents.Deployments.DeleteAgent(ctx, agentId, name, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsDeleteAgentCmd)

	deploymentsDeleteAgentCmd.Flags().StringVarP(&deploymentsDeleteAgentChangeNote, "change-note", "", "", "Why, recorded in the history")
	deploymentsDeleteAgentCmd.Flags().BoolVarP(&deploymentsDeleteAgentForce, "force", "f", false, "skip confirmation prompt")
}
