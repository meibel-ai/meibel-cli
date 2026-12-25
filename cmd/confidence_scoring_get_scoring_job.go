package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
)

var confidenceScoringGetScoringJobCmd = &cobra.Command{
	Use:   "get-job <job-id>",
	Short: "Get a scoring job",
	Long:  `Retrieve a single confidence scoring job by its ID, including its current status and score if completed.

Arguments:
  job-id: Unique identifier of the scoring job to retrieve.`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api confidence-scoring get-job <job-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		jobId := args[0]

		sp := tui.StartSpinner("Get a scoring job")
		result, err := client.ConfidenceScoring.GetScoringJob(ctx, jobId)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	confidenceScoringCmd.AddCommand(confidenceScoringGetScoringJobCmd)

}
