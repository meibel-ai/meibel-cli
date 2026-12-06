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
	agentsSaveByIdData string
	agentsSaveByIdInteractive bool
)

var agentsSaveByIdCmd = &cobra.Command{
	Use:   "save-by-id <agent-id>",
	Short: "Save Agent By Id",
	Long:  `Save a new version of the agent from its current version. The new version becomes current and
Latest; no deployment moves. To build on an older version, restore it first.

Arguments:
  agent-id: The agent's permanent id.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents save-by-id <agent-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.UpdateAgentDefinitionRequest

		if agentsSaveByIdData != "" {
			if err := json.Unmarshal([]byte(agentsSaveByIdData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if agentsSaveByIdInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Save Agent By Id")
		result, err := client.Agents.SaveById(ctx, agentId, body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsCmd.AddCommand(agentsSaveByIdCmd)

	agentsSaveByIdCmd.Flags().StringVarP(&agentsSaveByIdData, "data", "d", "", "JSON data for the request body")
	agentsSaveByIdCmd.Flags().BoolVarP(&agentsSaveByIdInteractive, "interactive", "i", false, "use interactive form input")
}
