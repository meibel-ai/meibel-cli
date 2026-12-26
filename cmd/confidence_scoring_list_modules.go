package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var confidenceScoringListModulesCmd = &cobra.Command{
	Use:   "list-modules",
	Short: "List confidence scoring modules",
	Long:  `List the confidence scoring modules available in this environment. Enable them by name in an agent's 'confidence_configs', or, for modules with a 'unified_batch_route', in a unified batch definition's 'confidence_configs'.`,
	Example: "meibel api confidence-scoring list-modules",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sp := tui.StartSpinner("List confidence scoring modules")
		result, err := client.ConfidenceScoring.ListModules(ctx)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	confidenceScoringCmd.AddCommand(confidenceScoringListModulesCmd)

}
