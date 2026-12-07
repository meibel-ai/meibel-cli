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
	agentsSessionsCreateByNameData string
	agentsSessionsCreateByNameInteractive bool
)

var agentsSessionsCreateByNameCmd = &cobra.Command{
	Use:   "create-by-name <name>",
	Short: "Create Session By Name",
	Long:  `**Deprecated.** Use 'POST /agents/{agent_id}/sessions' instead. See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id

Name a 'deployment' or a 'version' in its body.

Start a session against the latest published version of an agent by name.

Resolves the current latest published version at runtime — callers do not need to track a specific agent ID or version. Returns 404 if no published version exists for the given agent name.

Arguments:
  name: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions create-by-name <name>",
	Deprecated: "use \"create\" instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		name := args[0]

		var body sdk.CreateSessionRequest

		if agentsSessionsCreateByNameData != "" {
			if err := json.Unmarshal([]byte(agentsSessionsCreateByNameData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if agentsSessionsCreateByNameInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Create Session By Name")
		result, err := client.Agents.Sessions.CreateByName(ctx, name, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsCreateByNameCmd)

	agentsSessionsCreateByNameCmd.Flags().StringVarP(&agentsSessionsCreateByNameData, "data", "d", "", "JSON data for the request body")
	agentsSessionsCreateByNameCmd.Flags().BoolVarP(&agentsSessionsCreateByNameInteractive, "interactive", "i", false, "use interactive form input")
}
