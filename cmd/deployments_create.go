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
	deploymentsCreateData string
	deploymentsCreateInteractive bool
)

var deploymentsCreateCmd = &cobra.Command{
	Use:   "create <agent-id>",
	Short: "Create Agent Deployment",
	Long:  `Create a deployment of the agent on one of its versions.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api agents deployments create <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.CreateAgentDeploymentRequest

		if deploymentsCreateData != "" {
			if err := json.Unmarshal([]byte(deploymentsCreateData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if deploymentsCreateInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
			// Interactive form
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("Name").Description("1-63 lowercase letters, digits or hyphens; unique among the agent's deployments.").Value(&body.Name),
					huh.NewInput().Title("VersionId").Description("The version to run.").Value(&body.VersionId),
				),
			)

			if err := form.Run(); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("--data flag required in non-interactive mode")
		}

		sp := tui.StartSpinner("Create Agent Deployment")
		result, err := client.Agents.Deployments.Create(ctx, agentId, body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsCreateCmd)

	deploymentsCreateCmd.Flags().StringVarP(&deploymentsCreateData, "data", "d", "", "JSON data for the request body")
	deploymentsCreateCmd.Flags().BoolVarP(&deploymentsCreateInteractive, "interactive", "i", false, "use interactive form input")
}
