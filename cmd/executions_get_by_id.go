package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var executionsGetByIdCmd = &cobra.Command{
	Use:   "get-by-id <execution-id>",
	Short: "Get Batch Execution By Id",
	Long:  `Get Batch Execution By Id

Arguments:
  execution-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api batches executions get-by-id <execution-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		executionId := args[0]

		sp := tui.StartSpinner("Get Batch Execution By Id")
		result, err := client.Batches.Executions.GetById(ctx, executionId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	executionsCmd.AddCommand(executionsGetByIdCmd)

}
