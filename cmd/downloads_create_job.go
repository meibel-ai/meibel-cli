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
	downloadsCreateJobData string
	downloadsCreateJobInteractive bool
)

var downloadsCreateJobCmd = &cobra.Command{
	Use:   "create-job <datasource-id>",
	Short: "Create Download Job (async)",
	Long:  `Create Download Job (async)

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources downloads create-job <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		var body sdk.DownloadJobRequest

		if downloadsCreateJobData != "" {
			if err := json.Unmarshal([]byte(downloadsCreateJobData), &body); err != nil {
				return fmt.Errorf("invalid JSON data: %w", err)
			}
		} else if downloadsCreateJobInteractive || term.IsTerminal(int(os.Stdin.Fd())) {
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

		sp := tui.StartSpinner("Create Download Job (async)")
		result, err := client.Datasources.Downloads.CreateJob(ctx, datasourceId, &body)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	downloadsCmd.AddCommand(downloadsCreateJobCmd)

	downloadsCreateJobCmd.Flags().StringVarP(&downloadsCreateJobData, "data", "d", "", "JSON data for the request body")
	downloadsCreateJobCmd.Flags().BoolVarP(&downloadsCreateJobInteractive, "interactive", "i", false, "use interactive form input")
}
