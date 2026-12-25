package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var (
	batchesGetByCatalogUrnCatalogUrn string
)

var batchesGetByCatalogUrnCmd = &cobra.Command{
	Use:   "get-by-catalog-urn",
	Short: "Get Batch Definition By Catalog Urn",
	Long:  `Get Batch Definition By Catalog Urn`,
	Example: "meibel api batches get-by-catalog-urn",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sp := tui.StartSpinner("Get Batch Definition By Catalog Urn")
		result, err := client.Batches.GetByCatalogUrn(ctx, batchesGetByCatalogUrnCatalogUrn)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	batchesCmd.AddCommand(batchesGetByCatalogUrnCmd)

	batchesGetByCatalogUrnCmd.Flags().StringVarP(&batchesGetByCatalogUrnCatalogUrn, "catalog-urn", "", "", "urn:meibel:batch-definition:{customer}:{project}:{id}")
	batchesGetByCatalogUrnCmd.MarkFlagRequired("catalog-urn")
}
