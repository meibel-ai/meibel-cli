package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var executionsCancelCmd = &cobra.Command{
	Use:   "cancel <execution-id>",
	Short: "Cancel Batch Execution",
	Long:  `Cancel Batch Execution

Arguments:
  execution-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api batches executions cancel <execution-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		executionId := args[0]

		sp := tui.StartSpinner("Cancel Batch Execution")
		result, err := client.Batches.Executions.Cancel(ctx, executionId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	executionsCmd.AddCommand(executionsCancelCmd)

}
