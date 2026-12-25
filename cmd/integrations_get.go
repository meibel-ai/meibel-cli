package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	integrationsGetConfigId string
)

var integrationsGetCmd = &cobra.Command{
	Use:   "get <integration-id>",
	Short: "Get Integration",
	Long:  `Get Integration

Arguments:
  integration-id: Integration id, from GET /integrations`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api integrations get <integration-id> --config-id=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		integrationId := args[0]

		opts := &sdk.IntegrationsGetOptions{}
		if cmd.Flags().Changed("config-id") {
			opts.ConfigId = &integrationsGetConfigId
		}

		sp := tui.StartSpinner("Get Integration")
		result, err := client.Integrations.Get(ctx, integrationId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	integrationsCmd.AddCommand(integrationsGetCmd)

	integrationsGetCmd.Flags().StringVarP(&integrationsGetConfigId, "config-id", "", "", "Return only this config instead of all of them")
}
