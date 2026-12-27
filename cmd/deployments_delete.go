package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	deploymentsDeleteChangeNote string
	deploymentsDeleteForce bool
)

var deploymentsDeleteCmd = &cobra.Command{
	Use:   "delete <agent-id> <name>",
	Short: "Delete Agent Deployment",
	Long:  `Delete a deployment.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  name: The deployment's name.`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel api agents deployments delete <agent-id> <name> --change-note=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		name := args[1]

		if !deploymentsDeleteForce {
			ok, err := output.ConfirmDelete(args)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Println("Cancelled")
				return nil
			}
		}

		opts := &sdk.DeploymentsDeleteOptions{}
		if cmd.Flags().Changed("change-note") {
			opts.ChangeNote = &deploymentsDeleteChangeNote
		}

		sp := tui.StartSpinner("Delete Agent Deployment")
		err := client.Agents.Deployments.Delete(ctx, agentId, name, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsDeleteCmd)

	deploymentsDeleteCmd.Flags().StringVarP(&deploymentsDeleteChangeNote, "change-note", "", "", "Why, recorded in the history")
	deploymentsDeleteCmd.Flags().BoolVarP(&deploymentsDeleteForce, "force", "f", false, "skip confirmation prompt")
	deploymentsDeleteCmd.Flags().BoolVarP(&deploymentsDeleteForce, "yes", "y", false, "skip confirmation prompt (same as --force)")
}
