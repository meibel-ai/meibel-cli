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
	deploymentsSetAgentSystemData string
	deploymentsSetAgentSystemInteractive bool
)

var deploymentsSetAgentSystemCmd = &cobra.Command{
	Use:   "set-agent-system <agent-id>",
	Short: "Set Agent System Deployment",
	Long:  `Set the version the agent's system deployment runs; the agent's first deploy creates it. It
also publishes that version, so calls by agent name run the same version.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents deployments set-agent-system <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.SetSystemDeploymentRequest

		if deploymentsSetAgentSystemData != "" {
			if err := json.Unmarshal([]byte(deploymentsSetAgentSystemData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if deploymentsSetAgentSystemInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
			// Interactive form
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("VersionId").Description("The version the system deployment runs from now on.").Value(&body.VersionId),
				),
			)

			if err := form.Run(); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("--data flag required in non-interactive mode")
		}

		sp := tui.StartSpinner("Set Agent System Deployment")
		result, err := client.Agents.Deployments.SetAgentSystem(ctx, agentId, body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	deploymentsCmd.AddCommand(deploymentsSetAgentSystemCmd)

	deploymentsSetAgentSystemCmd.Flags().StringVarP(&deploymentsSetAgentSystemData, "data", "d", "", "JSON data for the request body")
	deploymentsSetAgentSystemCmd.Flags().BoolVarP(&deploymentsSetAgentSystemInteractive, "interactive", "i", false, "use interactive form input")
}
