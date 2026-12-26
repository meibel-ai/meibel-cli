package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	batchesDeleteByIdForce bool
)

var batchesDeleteByIdCmd = &cobra.Command{
	Use:   "delete-by-id <definition-id>",
	Short: "Delete Batch Definition By Id",
	Long:  `Delete Batch Definition By Id

Arguments:
  definition-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api batches delete-by-id <definition-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		definitionId := args[0]

		if !batchesDeleteByIdForce {
			ok, err := output.ConfirmDelete(args)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Println("Cancelled")
				return nil
			}
		}

		sp := tui.StartSpinner("Delete Batch Definition By Id")
		err := client.Batches.DeleteById(ctx, definitionId)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	batchesCmd.AddCommand(batchesDeleteByIdCmd)

	batchesDeleteByIdCmd.Flags().BoolVarP(&batchesDeleteByIdForce, "force", "f", false, "skip confirmation prompt")
	batchesDeleteByIdCmd.Flags().BoolVarP(&batchesDeleteByIdForce, "yes", "y", false, "skip confirmation prompt (same as --force)")
}
