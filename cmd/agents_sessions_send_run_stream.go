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
	agentsSessionsSendRunStreamFile string
	agentsSessionsSendRunStreamUserMessage string
	agentsSessionsSendRunStreamTimeoutSeconds int64
	agentsSessionsSendRunStreamIncludeThinking bool
	agentsSessionsSendRunStreamIncludeToolActivity bool
	agentsSessionsSendRunStreamStreamDeltas bool
	agentsSessionsSendRunStreamPages []string
	agentsSessionsSendRunStreamInclude []string
)

var agentsSessionsSendRunStreamCmd = &cobra.Command{
	Use:   "send-run-stream <session-id>",
	Short: "Send a message with file attachments and stream the agent run via SSE (incremental deltas)",
	Long:  `Stream the response as incremental deltas (partial chunks). 'stream_deltas'
defaults to true and is overridable; pass false for accumulated chunks.

With 'include=outputs', just before the final 'completion' the stream sends one 'citation'
event per citation ('{"output": {ref}, "citation": {...}}', in number order) and then one
'output' event ('{"ref", "signal_id", "turn", "text", "citations": [n...], "scores"}').
Every other event, and the 'completion', is unchanged.

Arguments:
  session-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel agents agents-sessions send-run-stream <session-id>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sessionId := args[0]

		var fileReader io.Reader
		var pr *upload.ProgressReader
		fileName := ""
		if agentsSessionsSendRunStreamFile != "" {
			f, err := os.Open(pathutil.Expand(agentsSessionsSendRunStreamFile))
			if err != nil {
				return fmt.Errorf("failed to open file: %w", err)
			}
			defer f.Close()
			fi, err := f.Stat()
			if err != nil {
				return fmt.Errorf("failed to stat file: %w", err)
			}
			fileName = filepath.Base(agentsSessionsSendRunStreamFile)
			pr = upload.NewProgressReader(f, fi.Size(), "Uploading")
			fileReader = pr
		}

		var agentsSessionsSendRunStreamUserMessageArg *string
		if cmd.Flags().Changed("user-message") {
			agentsSessionsSendRunStreamUserMessageArg = &agentsSessionsSendRunStreamUserMessage
		}
		var agentsSessionsSendRunStreamTimeoutSecondsArg *int64
		if cmd.Flags().Changed("timeout-seconds") {
			agentsSessionsSendRunStreamTimeoutSecondsArg = &agentsSessionsSendRunStreamTimeoutSeconds
		}
		var agentsSessionsSendRunStreamIncludeThinkingArg *bool
		if cmd.Flags().Changed("include-thinking") {
			agentsSessionsSendRunStreamIncludeThinkingArg = &agentsSessionsSendRunStreamIncludeThinking
		}
		var agentsSessionsSendRunStreamIncludeToolActivityArg *bool
		if cmd.Flags().Changed("include-tool-activity") {
			agentsSessionsSendRunStreamIncludeToolActivityArg = &agentsSessionsSendRunStreamIncludeToolActivity
		}
		var agentsSessionsSendRunStreamStreamDeltasArg *bool
		if cmd.Flags().Changed("stream-deltas") {
			agentsSessionsSendRunStreamStreamDeltasArg = &agentsSessionsSendRunStreamStreamDeltas
		}
		var agentsSessionsSendRunStreamIncludeArg []sdk.IncludeOption
		for _, s := range agentsSessionsSendRunStreamInclude {
			agentsSessionsSendRunStreamIncludeArg = append(agentsSessionsSendRunStreamIncludeArg, sdk.IncludeOption(s))
		}

		ctx, cancel := signal.NotifyContext(ctx, os.Interrupt)
		defer cancel()

		stream, err := client.Agents.Sessions.SendRunStreamWithParams(ctx, sessionId, &sdk.AgentsSessionsSendRunStreamParams{Files: fileReader, FilesName: fileName, UserMessage: agentsSessionsSendRunStreamUserMessageArg, TimeoutSeconds: agentsSessionsSendRunStreamTimeoutSecondsArg, IncludeThinking: agentsSessionsSendRunStreamIncludeThinkingArg, IncludeToolActivity: agentsSessionsSendRunStreamIncludeToolActivityArg, StreamDeltas: agentsSessionsSendRunStreamStreamDeltasArg, Pages: agentsSessionsSendRunStreamPages, Include: agentsSessionsSendRunStreamIncludeArg})
		pr.Done()
		if err != nil {
			return err
		}
		defer stream.Close()

		return tui.StreamEvents(ctx, stream)
	},
}

func init() {
	agentsSessionsCmd.AddCommand(agentsSessionsSendRunStreamCmd)

	agentsSessionsSendRunStreamCmd.Flags().StringVarP(&agentsSessionsSendRunStreamFile, "file", "f", "", "path to a file to attach (optional)")
	agentsSessionsSendRunStreamCmd.MarkFlagFilename("file")
	agentsSessionsSendRunStreamCmd.Flags().StringVar(&agentsSessionsSendRunStreamUserMessage, "user-message", "", "user message")
	agentsSessionsSendRunStreamCmd.Flags().Int64Var(&agentsSessionsSendRunStreamTimeoutSeconds, "timeout-seconds", 0, "timeout seconds")
	agentsSessionsSendRunStreamCmd.Flags().BoolVar(&agentsSessionsSendRunStreamIncludeThinking, "include-thinking", false, "include thinking")
	agentsSessionsSendRunStreamCmd.Flags().BoolVar(&agentsSessionsSendRunStreamIncludeToolActivity, "include-tool-activity", false, "include tool activity")
	agentsSessionsSendRunStreamCmd.Flags().BoolVar(&agentsSessionsSendRunStreamStreamDeltas, "stream-deltas", false, "stream deltas")
	agentsSessionsSendRunStreamCmd.Flags().StringSliceVar(&agentsSessionsSendRunStreamPages, "pages", nil, "pages")
	agentsSessionsSendRunStreamCmd.Flags().StringSliceVar(&agentsSessionsSendRunStreamInclude, "include", nil, "include")
}
