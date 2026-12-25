package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/charmbracelet/huh"
	"golang.org/x/term"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	deploymentsUpdateData string
	deploymentsUpdateInteractive bool
)

var deploymentsUpdateCmd = &cobra.Command{
	Use:   "update <agent-id> <name>",
	Short: "Update Agent Deployment",
	Long:  `Repoint, rename, enable, disable or change a deployment. Only the fields sent change.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  name: The deployment's name.`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel api agents deployments update <agent-id> <name>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		name := args[1]

		var body sdk.UpdateAgentDeploymentRequest

		if deploymentsUpdateData != "" {
			if err := json.Unmarshal([]byte(deploymentsUpdateData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if deploymentsUpdateInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
			// Interactive form
			form := huh.NewForm(
				huh.NewGroup(
				),
			)

			if err := form.Run(); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("--data flag required in non-interactive mode")
		}

		sp := tui.StartSpinner("Update Agent Deployment")
		result, err := client.Agents.Deployments.Update(ctx, agentId, name, body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsUpdateCmd)

	deploymentsUpdateCmd.Flags().StringVarP(&deploymentsUpdateData, "data", "d", "", "JSON data for the request body")
	deploymentsUpdateCmd.Flags().BoolVarP(&deploymentsUpdateInteractive, "interactive", "i", false, "use interactive form input")
}
