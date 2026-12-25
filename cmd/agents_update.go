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
	Long:  `Save a new version of the agent from its current version. The new version becomes the agent's current version and Latest; no deployment moves. To build on an older version, restore it first ('POST /agents/{agent_id}/versions/{version}/restore'). Returns the new version's 'id', 'catalog_urn' and 'version' (its two-word name).

With a version id (deprecated): saves a new version from that version, as before.

Arguments:
  agent-id: The agent's permanent id ('agent_id' on the agent). A version id ('id') is still accepted here and behaves exactly as before; that use is deprecated, and responses to it carry the 'Deprecation' and 'Link' headers (RFC 9745). See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api agents update <agent-id>",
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
