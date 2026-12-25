package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var confidenceScoringCmd = &cobra.Command{
	Use:   "confidence-scoring",
	Short: "Track and analyze confidence scores",
	Long:  `Commands for managing ConfidenceScoring resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	apiCmd.AddCommand(confidenceScoringCmd)
}
