package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	datasourcesDeleteForce bool
)

var datasourcesDeleteCmd = &cobra.Command{
	Use:   "delete <datasource-id>",
	Short: "Delete Datasource",
	Long:  `Delete Datasource

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources delete <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		if !datasourcesDeleteForce {
			ok, err := output.ConfirmDelete(args)
			if err != nil {
				return err
			}
			if !ok {
				fmt.Println("Cancelled")
				return nil
			}
		}

		sp := tui.StartSpinner("Delete Datasource")
		result, err := client.Datasources.Delete(ctx, datasourceId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	datasourcesCmd.AddCommand(datasourcesDeleteCmd)

	datasourcesDeleteCmd.Flags().BoolVarP(&datasourcesDeleteForce, "force", "f", false, "skip confirmation prompt")
	datasourcesDeleteCmd.Flags().BoolVarP(&datasourcesDeleteForce, "yes", "y", false, "skip confirmation prompt (same as --force)")
}
