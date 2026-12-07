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
	agentsSessionsCreateData string
	agentsSessionsCreateInteractive bool
)

var agentsSessionsCreateCmd = &cobra.Command{
	Use:   "create <agent-id>",
	Short: "Create Session",
	Long:  `Start a session with the agent. With a 'deployment' (by name), that deployment runs; with a 'version' (an id, a number or "latest"), that version runs. With neither, the agent's system deployment runs, so an application's behaviour changes only when someone deploys. An agent that was never deployed has no system deployment: the call is refused (409 'agent_not_deployed'); pass 'version: "latest"' to run the newest saved version. Recorded as source 'api', owned by the caller.

With a version id (deprecated): starts a session on that version, as before; 'deployment' and 'version' are refused (422).

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent). A version id ('id') is still accepted here and behaves exactly as before; that use is deprecated, and responses to it carry the 'Deprecation' and 'Link' headers (RFC 9745). See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions create <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.CreateSessionRequest

		if agentsSessionsCreateData != "" {
			if err := json.Unmarshal([]byte(agentsSessionsCreateData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if agentsSessionsCreateInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
			// Interactive form
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("MaxIterationsPerUserMessage").Description(""),
					huh.NewInput().Title("MessageWaitTimeoutSeconds").Description(""),
				),
			)

			if err := form.Run(); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("--data flag required in non-interactive mode")
		}

		sp := tui.StartSpinner("Create Session")
		result, err := client.Agents.Sessions.Create(ctx, agentId, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsCreateCmd)

	agentsSessionsCreateCmd.Flags().StringVarP(&agentsSessionsCreateData, "data", "d", "", "JSON data for the request body")
	agentsSessionsCreateCmd.Flags().BoolVarP(&agentsSessionsCreateInteractive, "interactive", "i", false, "use interactive form input")
}
