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
	batchesExecuteData string
	batchesExecuteInteractive bool
)

var batchesExecuteCmd = &cobra.Command{
	Use:   "execute <definition-id>",
	Short: "Execute Batch Definition",
	Long:  `Execute Batch Definition

Arguments:
  definition-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api batches execute <definition-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		definitionId := args[0]

		var body sdk.ExecuteBatchDefinitionRequest

		if batchesExecuteData != "" {
			if err := json.Unmarshal([]byte(batchesExecuteData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if batchesExecuteInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Execute Batch Definition")
		result, err := client.Batches.ExecuteWithBody(ctx, definitionId, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	batchesCmd.AddCommand(batchesExecuteCmd)

	batchesExecuteCmd.Flags().StringVarP(&batchesExecuteData, "data", "d", "", "JSON data for the request body")
	batchesExecuteCmd.Flags().BoolVarP(&batchesExecuteInteractive, "interactive", "i", false, "use interactive form input")
}
