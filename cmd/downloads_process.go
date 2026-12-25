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
	downloadsProcessData string
	downloadsProcessInteractive bool
)

var downloadsProcessCmd = &cobra.Command{
	Use:   "process <datasource-id>",
	Short: "Process Download (sync)",
	Long:  `Process Download (sync)

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources downloads process <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		var body sdk.DownloadJobRequest

		if downloadsProcessData != "" {
			if err := json.Unmarshal([]byte(downloadsProcessData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if downloadsProcessInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Process Download (sync)")
		result, err := client.Datasources.Downloads.Process(ctx, datasourceId, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	downloadsCmd.AddCommand(downloadsProcessCmd)

	downloadsProcessCmd.Flags().StringVarP(&downloadsProcessData, "data", "d", "", "JSON data for the request body")
	downloadsProcessCmd.Flags().BoolVarP(&downloadsProcessInteractive, "interactive", "i", false, "use interactive form input")
}
