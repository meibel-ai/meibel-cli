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
	agentsPublishOverrideDraft bool
	agentsPublishData string
	agentsPublishInteractive bool
)

var agentsPublishCmd = &cobra.Command{
	Use:   "publish <agent-id>",
	Short: "Publish Agent",
	Long:  `**Deprecated.** Use 'POST /agents/{agent_id}/deployments' instead. See the migration guide: https://docs.meibel.ai/api-ref-guides/migrate-agents-permanent-id

Create a deployment ('POST /agents/{agent_id}/deployments') or repoint one ('PATCH /agents/{agent_id}/deployments/{name}'), and start sessions on it by name.

Publish a version (by version id).

Arguments:
  agent-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api agents publish <agent-id> --override-draft=<value>",
	Deprecated: "use \"agents deployments create\" instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		agentId := args[0]

		var body sdk.PublishAgentDefinitionRequest

		if agentsPublishData != "" {
			if err := json.Unmarshal([]byte(agentsPublishData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if agentsPublishInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
			// Interactive form
			form := huh.NewForm(
				huh.NewGroup(
					huh.NewInput().Title("CommitMessage").Description("User-provided description of what changed in this version").Value(&body.CommitMessage),
				),
			)

			if err := form.Run(); err != nil {
				return err
			}
		} else {
			return fmt.Errorf("--data flag required in non-interactive mode")
		}

		opts := &sdk.AgentsPublishOptions{}
		if cmd.Flags().Changed("override-draft") {
			opts.OverrideDraft = &agentsPublishOverrideDraft
		}

		sp := tui.StartSpinner("Publish Agent")
		result, err := client.Agents.Publish(ctx, agentId, body, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsCmd.AddCommand(agentsPublishCmd)

	agentsPublishCmd.Flags().BoolVarP(&agentsPublishOverrideDraft, "override-draft", "", false, "Bypass draft head validation and publish any version directly")
	agentsPublishCmd.Flags().StringVarP(&agentsPublishData, "data", "d", "", "JSON data for the request body")
	agentsPublishCmd.Flags().BoolVarP(&agentsPublishInteractive, "interactive", "i", false, "use interactive form input")
}
