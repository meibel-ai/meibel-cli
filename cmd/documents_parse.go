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
	documentsParseIngest bool
	documentsParseFile string
	documentsParseTrace bool
	documentsParseBrowser bool
	documentsParseWait bool
)

var documentsParseCmd = &cobra.Command{
	Use:   "parse",
	Short: "Parse a document (async)",
	Long:  `Upload a document for asynchronous parsing. Returns a job ID to track progress. The document is also added to the project's default datasource and ingested, unless ingest=false.`,
	Example: "meibel api documents parse --ingest=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		if documentsParseFile == "" && term.IsTerminal(int(os.Stdin.Fd())) {
			if err := huh.NewForm(huh.NewGroup(
				huh.NewInput().
					Title("File path").
					Description("Paste or type a path — leave blank to browse").
					Value(&documentsParseFile),
			)).Run(); err != nil {
				return err
			}
			documentsParseFile = pathutil.Expand(documentsParseFile)
		}

		if documentsParseFile == "" {
			picker := huh.NewFilePicker().
				Title("Select a file").
				CurrentDirectory(pathutil.StartDir()).
				FileAllowed(true).
				DirAllowed(false).
				ShowHidden(false).
				ShowSize(true).
				ShowPermissions(false).
				Height(15).
				Value(&documentsParseFile)
			if err := huh.NewForm(huh.NewGroup(picker)).Run(); err != nil {
				return err
			}
			if documentsParseFile == "" {
				return fmt.Errorf("no file selected")
			}
		}

		f, err := os.Open(documentsParseFile)
		if err != nil {
			return fmt.Errorf("failed to open file: %w", err)
		}
		defer f.Close()

		fi, err := f.Stat()
		if err != nil {
			return fmt.Errorf("failed to stat file: %w", err)
		}
		fileName := filepath.Base(documentsParseFile)
		pr := upload.NewProgressReader(f, fi.Size(), "Uploading")

		opts := &sdk.DocumentsParseOptions{}
		if cmd.Flags().Changed("ingest") {
			opts.Ingest = &documentsParseIngest
		}

		syncOpts := &sdk.DocumentsProcessOptions{}
		if cmd.Flags().Changed("ingest") {
			syncOpts.Ingest = &documentsParseIngest
		}

		if documentsParseWait {
			result, err := client.Documents.Process(ctx, pr, fileName, syncOpts)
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

			if documentsParseBrowser && jr.JobID != "" {
				consoleURL := deriveConsoleURL(config.GetString("base_url"))
				projectID := config.GetString("project_id")
				if consoleURL != "" && projectID != "" {
					url := fmt.Sprintf("%s/projects/%s/documents/%s", consoleURL, projectID, jr.JobID)
					openBrowser(url)
				}
			}

			if !output.PrintMarkdown(result, "result") {
				return output.Print(result)
			}
			return nil
		}

		result, err := client.Documents.ParseWithOptions(ctx, pr, fileName, opts)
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

		if documentsParseBrowser && jr.JobID != "" {
			consoleURL := deriveConsoleURL(config.GetString("base_url"))
			projectID := config.GetString("project_id")
			if consoleURL != "" && projectID != "" {
				url := fmt.Sprintf("%s/projects/%s/documents/%s", consoleURL, projectID, jr.JobID)
				openBrowser(url)
			}
		}

		if documentsParseTrace && jr.JobID != "" {
			output.Print(result)

			ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
			defer cancel()

			stream, err := client.Documents.StreamTrace(ctx, jr.JobID)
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
	documentsCmd.AddCommand(documentsParseCmd)

	documentsParseCmd.Flags().BoolVarP(&documentsParseIngest, "ingest", "", true, "Set to false to skip adding the document to the project's default datasource and ingesting it")
	documentsParseCmd.Flags().StringVarP(&documentsParseFile, "file", "f", "", "path to file to upload (interactive picker if omitted)")
	documentsParseCmd.MarkFlagFilename("file")
	documentsParseCmd.Flags().BoolVar(&documentsParseTrace, "trace", false, "stream parsing trace after upload")
	documentsParseCmd.Flags().BoolVar(&documentsParseBrowser, "browser", false, "open trace in console")
	documentsParseCmd.Flags().BoolVar(&documentsParseWait, "wait", false, "wait for parsing to complete (synchronous)")
}
