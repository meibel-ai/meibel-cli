package cmd

import (
	"github.com/spf13/cobra"
)

var confidenceScoringCmd = &cobra.Command{
	Use:   "confidence-scoring",
	Short: "Track and analyze confidence scores",
	Long:  `Commands for managing ConfidenceScoring resources.`,
}

func init() {
	apiCmd.AddCommand(confidenceScoringCmd)
}
