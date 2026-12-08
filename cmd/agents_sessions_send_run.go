package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/upload"
	"github.com/meibel-ai/meibel-cli/internal/pathutil"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	agentsSessionsSendRunFile string
	agentsSessionsSendRunUserMessage string
	agentsSessionsSendRunTimeoutSeconds int64
	agentsSessionsSendRunIncludeThinking bool
	agentsSessionsSendRunIncludeToolActivity bool
	agentsSessionsSendRunPages []string
	agentsSessionsSendRunInclude []string
)

var agentsSessionsSendRunCmd = &cobra.Command{
	Use:   "send-run <session-id>",
	Short: "Send a message with optional file attachments and wait for the complete agent run response",
	Long:  `Send a message (with optional file attachments) to the session and wait for the
complete structured response (synchronous). Replaces the deprecated
'POST /{session_id}/chat' and adds file-upload support (multipart/form-data).

With 'include=outputs' the reply also has 'outputs': the answer with every citation field,
its turn and its scores (always 'pending' or 'not_configured' here).

Arguments:
  session-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions send-run <session-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sessionId := args[0]

		var fileReader io.Reader
		var pr *upload.ProgressReader
		fileName := ""
		if agentsSessionsSendRunFile != "" {
			f, err := os.Open(pathutil.Expand(agentsSessionsSendRunFile))
			if err != nil {
				return fmt.Errorf("failed to open file: %w", err)
			}
			defer f.Close()
			fi, err := f.Stat()
			if err != nil {
				return fmt.Errorf("failed to stat file: %w", err)
			}
			fileName = filepath.Base(agentsSessionsSendRunFile)
			pr = upload.NewProgressReader(f, fi.Size(), "Uploading")
			fileReader = pr
		}

		var agentsSessionsSendRunUserMessageArg *string
		if cmd.Flags().Changed("user-message") {
			agentsSessionsSendRunUserMessageArg = &agentsSessionsSendRunUserMessage
		}
		var agentsSessionsSendRunTimeoutSecondsArg *int64
		if cmd.Flags().Changed("timeout-seconds") {
			agentsSessionsSendRunTimeoutSecondsArg = &agentsSessionsSendRunTimeoutSeconds
		}
		var agentsSessionsSendRunIncludeThinkingArg *bool
		if cmd.Flags().Changed("include-thinking") {
			agentsSessionsSendRunIncludeThinkingArg = &agentsSessionsSendRunIncludeThinking
		}
		var agentsSessionsSendRunIncludeToolActivityArg *bool
		if cmd.Flags().Changed("include-tool-activity") {
			agentsSessionsSendRunIncludeToolActivityArg = &agentsSessionsSendRunIncludeToolActivity
		}
		var agentsSessionsSendRunIncludeArg []sdk.IncludeOption
		for _, s := range agentsSessionsSendRunInclude {
			agentsSessionsSendRunIncludeArg = append(agentsSessionsSendRunIncludeArg, sdk.IncludeOption(s))
		}

		result, err := client.Agents.Sessions.SendRunWithParams(ctx, sessionId, &sdk.AgentsSessionsSendRunParams{Files: fileReader, FilesName: fileName, UserMessage: agentsSessionsSendRunUserMessageArg, TimeoutSeconds: agentsSessionsSendRunTimeoutSecondsArg, IncludeThinking: agentsSessionsSendRunIncludeThinkingArg, IncludeToolActivity: agentsSessionsSendRunIncludeToolActivityArg, Pages: agentsSessionsSendRunPages, Include: agentsSessionsSendRunIncludeArg})
		pr.Done()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsSendRunCmd)

	agentsSessionsSendRunCmd.Flags().StringVarP(&agentsSessionsSendRunFile, "file", "f", "", "path to a file to attach (optional)")
	agentsSessionsSendRunCmd.MarkFlagFilename("file")
	agentsSessionsSendRunCmd.Flags().StringVar(&agentsSessionsSendRunUserMessage, "user-message", "", "user message")
	agentsSessionsSendRunCmd.Flags().Int64Var(&agentsSessionsSendRunTimeoutSeconds, "timeout-seconds", 0, "timeout seconds")
	agentsSessionsSendRunCmd.Flags().BoolVar(&agentsSessionsSendRunIncludeThinking, "include-thinking", false, "include thinking")
	agentsSessionsSendRunCmd.Flags().BoolVar(&agentsSessionsSendRunIncludeToolActivity, "include-tool-activity", false, "include tool activity")
	agentsSessionsSendRunCmd.Flags().StringSliceVar(&agentsSessionsSendRunPages, "pages", nil, "pages")
	agentsSessionsSendRunCmd.Flags().StringSliceVar(&agentsSessionsSendRunInclude, "include", nil, "include")
}
