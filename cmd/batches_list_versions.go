package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	batchesListVersionsOffset int64
	batchesListVersionsLimit int64
)

var batchesListVersionsCmd = &cobra.Command{
	Use:   "list-versions <definition-id>",
	Short: "List Batch Definition Versions",
	Long:  `List Batch Definition Versions

Arguments:
  definition-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api batches list-versions <definition-id> --offset=<value> --limit=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		definitionId := args[0]

		opts := &sdk.BatchesListVersionsOptions{}
		if cmd.Flags().Changed("offset") {
			opts.Offset = &batchesListVersionsOffset
		}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &batchesListVersionsLimit
		}

		sp := tui.StartSpinner("List Batch Definition Versions")
		result, err := client.Batches.ListVersions(ctx, definitionId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	batchesCmd.AddCommand(batchesListVersionsCmd)

	batchesListVersionsCmd.Flags().Int64VarP(&batchesListVersionsOffset, "offset", "", 0, "The offset parameter")
	batchesListVersionsCmd.Flags().Int64VarP(&batchesListVersionsLimit, "limit", "", 0, "The limit parameter")
}
