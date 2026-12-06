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
	agentsUpdateData string
	agentsUpdateInteractive bool
)

var agentsUpdateCmd = &cobra.Command{
	Use:   "update <agent-id>",
	Short: "Update Agent",
	Long:  `**Deprecated.** Use 'PUT /agents/id/{agent_id}' instead. See the migration guide: https://docs.meibel.ai/api-reference/guides/migrate-agents-permanent-id

Save a new version from this version (by version id).

Arguments:
  agent-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents update <agent-id>",
	Deprecated: "use \"save-by-id\" instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.UpdateAgentDefinitionRequest

		if agentsUpdateData != "" {
			if err := json.Unmarshal([]byte(agentsUpdateData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if agentsUpdateInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Update Agent")
		result, err := client.Agents.Update(ctx, agentId, body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsCmd.AddCommand(agentsUpdateCmd)

	agentsUpdateCmd.Flags().StringVarP(&agentsUpdateData, "data", "d", "", "JSON data for the request body")
	agentsUpdateCmd.Flags().BoolVarP(&agentsUpdateInteractive, "interactive", "i", false, "use interactive form input")
}
