package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	dataElementsDeleteForce bool
)

var dataElementsDeleteCmd = &cobra.Command{
	Use:   "delete <data-element-id> <datasource-id>",
	Short: "Delete Data Element",
	Long:  `Delete Data Element

Arguments:
  data-element-id: required
  datasource-id: required`,
	Args:  cobra.ExactArgs(2),
	Example: "meibel api datasources data-elements delete <data-element-id> <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		dataElementId := args[0]
		datasourceId := args[1]

		if !dataElementsDeleteForce {
			ok, err := output.ConfirmDelete(args)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Println("Cancelled")
				return nil
			}
		}

		sp := tui.StartSpinner("Delete Data Element")
		err := client.Datasources.DataElements.Delete(ctx, dataElementId, datasourceId)
		sp.Stop()
		if err != nil {
			return err
		}

		fmt.Println("Success")
		return nil
	},
}

func init() {
	dataElementsCmd.AddCommand(dataElementsDeleteCmd)

	dataElementsDeleteCmd.Flags().BoolVarP(&dataElementsDeleteForce, "force", "f", false, "skip confirmation prompt")
	dataElementsDeleteCmd.Flags().BoolVarP(&dataElementsDeleteForce, "yes", "y", false, "skip confirmation prompt (same as --force)")
}
