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
	Long:  `**Deprecated.** Use 'POST /agents/id/{agent_id}/sessions with "version"' instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id

Start a session on one version (by version id).

Arguments:
  agent-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions create <agent-id>",
	Deprecated: "use POST /agents/id/{agent_id}/sessions with \"version\" instead",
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
