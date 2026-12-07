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
	versionsRestoreAgentData string
	versionsRestoreAgentInteractive bool
)

var versionsRestoreAgentCmd = &cobra.Command{
	Use:   "restore-agent <agent-id> <version>",
	Short: "Restore Agent Version",
	Long:  `Make a version the agent's current version, so the next save builds on it. It copies nothing
and moves no deployment.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent); a version id is not accepted here.
  version: A version of the agent: its id, its number, or "latest" (the newest saved version).`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel agents versions restore-agent <agent-id> <version>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]
		version := args[1]

		var body sdk.RestoreAgentVersionRequest

		if versionsRestoreAgentData != "" {
			if err := json.Unmarshal([]byte(versionsRestoreAgentData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if versionsRestoreAgentInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Restore Agent Version")
		result, err := client.Agents.Versions.RestoreAgent(ctx, agentId, version, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	versionsCmd.AddCommand(versionsRestoreAgentCmd)

	versionsRestoreAgentCmd.Flags().StringVarP(&versionsRestoreAgentData, "data", "d", "", "JSON data for the request body")
	versionsRestoreAgentCmd.Flags().BoolVarP(&versionsRestoreAgentInteractive, "interactive", "i", false, "use interactive form input")
}
