package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	"github.com/meibel-ai/meibel-cli/internal/upload"
	"github.com/meibel-ai/meibel-cli/internal/pathutil"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	agentsSessionsSendChatMessageStreamFile string
	agentsSessionsSendChatMessageStreamUserMessage string
	agentsSessionsSendChatMessageStreamTimeoutSeconds int64
	agentsSessionsSendChatMessageStreamIncludeThinking bool
	agentsSessionsSendChatMessageStreamIncludeToolActivity bool
	agentsSessionsSendChatMessageStreamPages []string
)

var agentsSessionsSendChatMessageStreamCmd = &cobra.Command{
	Use:   "send-chat-message-stream <session-id>",
	Short: "Send a chat message with file attachments and stream the response via SSE",
	Long:  `DEPRECATED — streams accumulated chunks. Use 'POST /{session_id}/run/stream',
which streams incremental deltas by default. Behavior is unchanged from before.

Arguments:
  session-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions send-chat-message-stream <session-id>",
	Deprecated: "use \"send-run-stream\" instead",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sessionId := args[0]

		var fileReader io.Reader
		var pr *upload.ProgressReader
		fileName := ""
		if agentsSessionsSendChatMessageStreamFile != "" {
			f, err := os.Open(pathutil.Expand(agentsSessionsSendChatMessageStreamFile))
			if err != nil {
				return fmt.Errorf("failed to open file: %w", err)
			}
			defer f.Close()
			fi, err := f.Stat()
			if err != nil {
				return fmt.Errorf("failed to stat file: %w", err)
			}
			fileName = filepath.Base(agentsSessionsSendChatMessageStreamFile)
			pr = upload.NewProgressReader(f, fi.Size(), "Uploading")
			fileReader = pr
		}

		var agentsSessionsSendChatMessageStreamUserMessageArg *string
		if cmd.Flags().Changed("user-message") {
			agentsSessionsSendChatMessageStreamUserMessageArg = &agentsSessionsSendChatMessageStreamUserMessage
		}
		var agentsSessionsSendChatMessageStreamTimeoutSecondsArg *int64
		if cmd.Flags().Changed("timeout-seconds") {
			agentsSessionsSendChatMessageStreamTimeoutSecondsArg = &agentsSessionsSendChatMessageStreamTimeoutSeconds
		}
		var agentsSessionsSendChatMessageStreamIncludeThinkingArg *bool
		if cmd.Flags().Changed("include-thinking") {
			agentsSessionsSendChatMessageStreamIncludeThinkingArg = &agentsSessionsSendChatMessageStreamIncludeThinking
		}
		var agentsSessionsSendChatMessageStreamIncludeToolActivityArg *bool
		if cmd.Flags().Changed("include-tool-activity") {
			agentsSessionsSendChatMessageStreamIncludeToolActivityArg = &agentsSessionsSendChatMessageStreamIncludeToolActivity
		}

		ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
		defer cancel()

		stream, err := client.Agents.Sessions.SendChatMessageStreamWithParams(ctx, sessionId, &sdk.AgentsSessionsSendChatMessageStreamParams{Files: fileReader, FilesName: fileName, UserMessage: agentsSessionsSendChatMessageStreamUserMessageArg, TimeoutSeconds: agentsSessionsSendChatMessageStreamTimeoutSecondsArg, IncludeThinking: agentsSessionsSendChatMessageStreamIncludeThinkingArg, IncludeToolActivity: agentsSessionsSendChatMessageStreamIncludeToolActivityArg, Pages: agentsSessionsSendChatMessageStreamPages})
		pr.Done()
		if err != nil {
			return err
		}
		defer stream.Close()

		return tui.StreamEvents(ctx, stream)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsSendChatMessageStreamCmd)

	agentsSessionsSendChatMessageStreamCmd.Flags().StringVarP(&agentsSessionsSendChatMessageStreamFile, "file", "f", "", "path to a file to attach (optional)")
	agentsSessionsSendChatMessageStreamCmd.MarkFlagFilename("file")
	agentsSessionsSendChatMessageStreamCmd.Flags().StringVar(&agentsSessionsSendChatMessageStreamUserMessage, "user-message", "", "user message")
	agentsSessionsSendChatMessageStreamCmd.Flags().Int64Var(&agentsSessionsSendChatMessageStreamTimeoutSeconds, "timeout-seconds", 0, "timeout seconds")
	agentsSessionsSendChatMessageStreamCmd.Flags().BoolVar(&agentsSessionsSendChatMessageStreamIncludeThinking, "include-thinking", false, "include thinking")
	agentsSessionsSendChatMessageStreamCmd.Flags().BoolVar(&agentsSessionsSendChatMessageStreamIncludeToolActivity, "include-tool-activity", false, "include tool activity")
	agentsSessionsSendChatMessageStreamCmd.Flags().StringSliceVar(&agentsSessionsSendChatMessageStreamPages, "pages", nil, "pages")
}
