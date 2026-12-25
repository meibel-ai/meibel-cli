package cmd

import (
	"github.com/spf13/cobra"
)

var fileUploadsCmd = &cobra.Command{
	Use:   "file-uploads",
	Short: "Upload and manage content files",
	Long:  `Commands for managing FileUploads resources.`,
}

func init() {
	datasourcesCmd.AddCommand(fileUploadsCmd)
}
