package cmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/meibel-ai/meibel-cli/internal/output"
	"github.com/meibel-ai/meibel-cli/internal/tui"
	sdk "github.com/meibel-ai/meibel-go/v2"
)

var (
	sessionsGetOutputsLimit int64
	sessionsGetOutputsCursor string
	sessionsGetOutputsSignalId string
	sessionsGetOutputsTurn int64
)

var sessionsGetOutputsCmd = &cobra.Command{
	Use:   "get-outputs <session-id>",
	Short: "Read a session's cited answers: each turn's answer, its citations and its confidence scores",
	Long:  `The session's turns, oldest first. Each turn has its question, its status, its outputs (today the
answer, with numbered citations to the documents and tables it used) and 'scores': the turn's
confidence-scoring jobs, which cover every model step of the turn ('covers: "turn"'). Scores arrive a
few seconds to minutes after the answer; poll until 'scores.state' is no longer 'pending'.

To read the answer you just got, pass the 'signal_id' from 'run' or 'run/stream'. Older sessions work
too: they may have fewer citation fields and no scores.

Arguments:
  session-id: required`,
	Args:  cobra.ExactArgs(1),
	Example: "meibel api sessions get-outputs <session-id> --limit=<value> --cursor=<value>",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		sessionId := args[0]

		opts := &sdk.SessionsGetOutputsOptions{}
		if cmd.Flags().Changed("limit") {
			opts.Limit = &sessionsGetOutputsLimit
		}
		if cmd.Flags().Changed("cursor") {
			opts.Cursor = &sessionsGetOutputsCursor
		}
		if cmd.Flags().Changed("signal-id") {
			opts.SignalId = &sessionsGetOutputsSignalId
		}
		if cmd.Flags().Changed("turn") {
			opts.Turn = &sessionsGetOutputsTurn
		}

		sp := tui.StartSpinner("Read a session's cited answers: each turn's answer, its citations and its confidence scores")
		result, err := client.Sessions.GetOutputs(ctx, sessionId, opts)
		sp.Stop()
		if err != nil {
			return err
		}

		return output.Print(result)
	},
}

func init() {
	sessionsCmd.AddCommand(sessionsGetOutputsCmd)

	sessionsGetOutputsCmd.Flags().Int64VarP(&sessionsGetOutputsLimit, "limit", "", 0, "Turns per page (default 20)")
	sessionsGetOutputsCmd.Flags().StringVarP(&sessionsGetOutputsCursor, "cursor", "", "", "`next_cursor` from the previous page")
	sessionsGetOutputsCmd.Flags().StringVarP(&sessionsGetOutputsSignalId, "signal-id", "", "", "Only the turn of this message: the `signal_id` that `run` returns, or the stream's first event and `connected` data")
	sessionsGetOutputsCmd.Flags().Int64VarP(&sessionsGetOutputsTurn, "turn", "", 0, "Only this turn, by number")
}
