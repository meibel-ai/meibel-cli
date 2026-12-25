package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var integrationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Integrations",
	Long:  `List Integrations`,
	Example: "meibel api integrations list",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sp := tui.StartSpinner("List Integrations")
		result, err := client.Integrations.List(ctx)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	integrationsCmd.AddCommand(integrationsListCmd)

}
