package cmd

import (
	"github.com/spf13/cobra"

	"github.com/meibel-ai/meibel-cli/internal/tree"
)

var fileUploadsCmd = &cobra.Command{
	Use:   "file-uploads",
	Short: "Upload and manage content files",
	Long:  `Commands for managing FileUploads resources.`,
	RunE:  tree.UnknownSubcommand,
}

func init() {
	datasourcesCmd.AddCommand(fileUploadsCmd)
}
