package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var meGetCmd = &cobra.Command{
	Use:   "get",
	Short: "Get the caller's organization and project",
	Long:  `The organization and project the API key belongs to. Every request made with the key works in that project, so this answers which data sources, agents and batches the other routes see.`,
	Example: "meibel api me get",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sp := tui.StartSpinner("Get the caller's organization and project")
		result, err := client.Me.Get(ctx)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	meCmd.AddCommand(meGetCmd)

}
