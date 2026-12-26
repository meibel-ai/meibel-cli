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
	fileUploadsUploadAndListContentTriggerIngest bool
	fileUploadsUploadAndListContentParsePriority string
	fileUploadsUploadAndListContentFile string
	fileUploadsUploadAndListContentTrace bool
	fileUploadsUploadAndListContentBrowser bool
)

var fileUploadsUploadAndListContentCmd = &cobra.Command{
	Use:   "and-list-content <datasource-id>",
	Short: "Upload Content (sync)",
	Long:  `Uploads files to a file-upload datasource and waits until they are stored. Only file-upload datasources accept uploads. A datasource that syncs from an integration or crawls a website returns 409, and nothing is written.

Arguments:
  datasource-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api datasources file-uploads and-list-content <datasource-id> --trigger-ingest=<value> --parse-priority=<value>",
	Hidden: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		datasourceId := args[0]

		if fileUploadsUploadAndListContentFile == "" && term.IsTerminal(int(os.Stdin.Fd())) {
			if err := huh.NewForm(huh.NewGroup(
				huh.NewInput().
					Title("File path").
					Description("Paste or type a path — leave blank to browse").
					Value(&fileUploadsUploadAndListContentFile),
			)).Run(); err != nil {
				return err
			}
			fileUploadsUploadAndListContentFile = pathutil.Expand(fileUploadsUploadAndListContentFile)
		}

		if fileUploadsUploadAndListContentFile == "" {
			picker := huh.NewFilePicker().
				Title("Select a file").
				CurrentDirectory(pathutil.StartDir()).
				FileAllowed(true).
				DirAllowed(false).
				ShowHidden(false).
				ShowSize(true).
				ShowPermissions(false).
				Height(15).
				Value(&fileUploadsUploadAndListContentFile)
			if err := huh.NewForm(huh.NewGroup(picker)).Run(); err != nil {
				return err
			}
			if fileUploadsUploadAndListContentFile == "" {
				return fmt.Errorf("no file selected")
			}
		}

		f, err := os.Open(fileUploadsUploadAndListContentFile)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return fmt.Errorf("failed to stat file: %w", err)
		}
		fileName := filepath.Base(fileUploadsUploadAndListContentFile)
		pr := upload.NewProgressReader(f, fi.Size(), "Uploading")

		opts := &sdk.FileUploadsUploadAndListContentOptions{}
		if cmd.Flags().Changed("trigger-ingest") {
			opts.TriggerIngest = &fileUploadsUploadAndListContentTriggerIngest
		}
		if cmd.Flags().Changed("parse-priority") {
			v := sdk.ParsePriority(fileUploadsUploadAndListContentParsePriority)
			opts.ParsePriority = &v
		}

		result, err := client.Datasources.FileUploads.UploadAndListContent(ctx, datasourceId, pr, fileName, opts)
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

		if fileUploadsUploadAndListContentBrowser && jr.JobID != "" {
			consoleURL := deriveConsoleURL(config.GetString("base_url"))
			projectID := config.GetString("project_id")
			if consoleURL != "" && projectID != "" {
				url := fmt.Sprintf("%s/projects/%s/documents/%s", consoleURL, projectID, jr.JobID)
				openBrowser(url)
			}
		}

		if fileUploadsUploadAndListContentTrace && jr.JobID != "" {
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
	fileUploadsCmd.AddCommand(fileUploadsUploadAndListContentCmd)

	fileUploadsUploadAndListContentCmd.Flags().BoolVarP(&fileUploadsUploadAndListContentTriggerIngest, "trigger-ingest", "", false, "Start ingestion after upload completes. Returns ingest_url to poll for status.")
	fileUploadsUploadAndListContentCmd.Flags().StringVarP(&fileUploadsUploadAndListContentParsePriority, "parse-priority", "", "", "With trigger_ingest: parse priority for this ingest only, overriding the datasource's own")
	fileUploadsUploadAndListContentCmd.Flags().StringVarP(&fileUploadsUploadAndListContentFile, "file", "f", "", "path to file to upload (interactive picker if omitted)")
	fileUploadsUploadAndListContentCmd.MarkFlagFilename("file")
	fileUploadsUploadAndListContentCmd.Flags().BoolVar(&fileUploadsUploadAndListContentTrace, "trace", false, "stream parsing trace after upload")
	fileUploadsUploadAndListContentCmd.Flags().BoolVar(&fileUploadsUploadAndListContentBrowser, "browser", false, "open trace in console")
}
