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
	agentsSessionsCreateByIdData string
	agentsSessionsCreateByIdInteractive bool
)

var agentsSessionsCreateByIdCmd = &cobra.Command{
	Use:   "create-by-id <agent-id>",
	Short: "Create Session By Id",
	Long:  `Start a session with the agent. With a 'deployment', that deployment runs; with a 'version' (an
id, a number or "latest"), that version runs. With neither, the agent's system deployment runs:
an application's behaviour then changes only when someone deploys. An agent that was never
deployed has no system deployment, and the call is refused (409 'agent_not_deployed'); pass
'version: "latest"' to run the newest saved version.

Arguments:
  agent-id: The agent's permanent id.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions create-by-id <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.CreateAgentSessionRequest

		if agentsSessionsCreateByIdData != "" {
			if err := json.Unmarshal([]byte(agentsSessionsCreateByIdData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if agentsSessionsCreateByIdInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Create Session By Id")
		result, err := client.Agents.Sessions.CreateById(ctx, agentId, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsCreateByIdCmd)

	agentsSessionsCreateByIdCmd.Flags().StringVarP(&agentsSessionsCreateByIdData, "data", "d", "", "JSON data for the request body")
	agentsSessionsCreateByIdCmd.Flags().BoolVarP(&agentsSessionsCreateByIdInteractive, "interactive", "i", false, "use interactive form input")
}
