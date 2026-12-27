package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/charmbracelet/huh"
	"golang.org/x/term"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/config"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	"github.com/meibel-ai/meibel-cli/internal/upload"
	"github.com/meibel-ai/meibel-cli/internal/pathutil"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	fileUploadsUploadContentFile string
	fileUploadsUploadContentTrace bool
	fileUploadsUploadContentBrowser bool
	fileUploadsUploadContentWait bool
)

var fileUploadsUploadContentCmd = &cobra.Command{
	Use:   "content <datasource-id>",
	Short: "Upload Content (async)",
	Long:  `Uploads files to a file-upload datasource and returns right away; follow 'sse_url' for progress. Only file-upload datasources accept uploads. A datasource that syncs from an integration or crawls a website returns 409, and nothing is written.

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources file-uploads content <datasource-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		if fileUploadsUploadContentFile == "" && term.IsTerminal(int(os.Stdin.Fd())) {
			if err := huh.NewForm(huh.NewGroup(
				huh.NewInput().
					Title("File path").
					Description("Paste or type a path — leave blank to browse").
					Value(&fileUploadsUploadContentFile),
			)).Run(); err != nil {
				return err
			}
			fileUploadsUploadContentFile = pathutil.Expand(fileUploadsUploadContentFile)
		}

		if fileUploadsUploadContentFile == "" {
			picker := huh.NewFilePicker().
				Title("Select a file").
				CurrentDirectory(pathutil.StartDir()).
				FileAllowed(true).
				DirAllowed(false).
				ShowHidden(false).
				ShowSize(true).
				ShowPermissions(false).
				Height(15).
				Value(&fileUploadsUploadContentFile)
			if err := huh.NewForm(huh.NewGroup(picker)).Run(); err != nil {
				return err
			}
			if fileUploadsUploadContentFile == "" {
				return fmt.Errorf("no file selected")
			}
		}

		f, err := os.Open(fileUploadsUploadContentFile)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return fmt.Errorf("failed to stat file: %w", err)
		}
		fileName := filepath.Base(fileUploadsUploadContentFile)
		pr := upload.NewProgressReader(f, fi.Size(), "Uploading")

		syncOpts := &sdk.FileUploadsUploadAndListContentOptions{}

		if fileUploadsUploadContentWait {
			result, err := client.Datasources.FileUploads.UploadAndListContent(ctx, datasourceId, pr, fileName, syncOpts)
			pr.Done()
			if err != nil {
				return err
			}

			type jobResult struct {
				JobID string `json:"job_id"`
			}
			var jr jobResult
			b, _ := json.Marshal(result)
			json.Unmarshal(b, &jr)

			if fileUploadsUploadContentBrowser && jr.JobID != "" {
				consoleURL := deriveConsoleURL(config.GetString("base_url"))
				projectID := config.GetString("project_id")
				if consoleURL != "" && projectID != "" {
					url := fmt.Sprintf("%s/projects/%s/documents/%s", consoleURL, projectID, jr.JobID)
					openBrowser(url)
				}
			}

			return output.Print(result)
		}

		result, err := client.Datasources.FileUploads.UploadContent(ctx, datasourceId, pr, fileName)
		pr.Done()
		if err != nil {
			return err
		}

		type jobResult struct {
			JobID string `json:"job_id"`
		}
		var jr jobResult
		b, _ := json.Marshal(result)
		json.Unmarshal(b, &jr)

		if fileUploadsUploadContentBrowser && jr.JobID != "" {
			consoleURL := deriveConsoleURL(config.GetString("base_url"))
			projectID := config.GetString("project_id")
			if consoleURL != "" && projectID != "" {
				url := fmt.Sprintf("%s/projects/%s/documents/%s", consoleURL, projectID, jr.JobID)
				openBrowser(url)
			}
		}

		if fileUploadsUploadContentTrace && jr.JobID != "" {
			output.Print(result)

			ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
			defer cancel()

			stream, err := client.Datasources.FileUploads.StreamUploadProgress(ctx, jr.JobID)
			if err != nil {
				return err
			}
			defer stream.Close()

			return tui.StreamEvents(ctx, stream)
		}

		return output.Print(result)
	},
}

func init() {
	fileUploadsCmd.AddCommand(fileUploadsUploadContentCmd)

	fileUploadsUploadContentCmd.Flags().StringVarP(&fileUploadsUploadContentFile, "file", "f", "", "path to file to upload (interactive picker if omitted)")
	fileUploadsUploadContentCmd.MarkFlagFilename("file")
	fileUploadsUploadContentCmd.Flags().BoolVar(&fileUploadsUploadContentTrace, "trace", false, "stream parsing trace after upload")
	fileUploadsUploadContentCmd.Flags().BoolVar(&fileUploadsUploadContentBrowser, "browser", false, "open trace in console")
	fileUploadsUploadContentCmd.Flags().BoolVar(&fileUploadsUploadContentWait, "wait", false, "wait for parsing to complete (synchronous)")
}
