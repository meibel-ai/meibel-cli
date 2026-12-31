package assistant

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/glamour"

	"github.com/meibel-ai/meibel-cli/internal/output"
)

// Chat is one Assistant session at the terminal.
type Chat struct {
	API     *API
	Session string
	In      *bufio.Reader // the person's replies and answers
	Out     io.Writer     // the Assistant's answers and questions
	Log     io.Writer     // what it is doing (status, tools)
	// Ask is whether the person can answer at the terminal. Without it, an approval waits for an answer
	// in the dashboard (or another terminal) and the turn carries on once it comes.
	Ask bool
	// Pretty renders answers as styled markdown; otherwise they are printed as markdown text.
	Pretty bool
	// Dark is the terminal's background, read once before the chat starts: asking the terminal while
	// the person types would read their keys as its answer.
	Dark  bool
	Width int

	choices *Choices
}

// ErrFailed is a turn the Assistant could not finish.
var ErrFailed = errors.New("the Assistant could not finish")

// Reply is what the person typed, read against the last answer's choices ("2" picks the second).
func (c *Chat) Reply(input string) string {
	return c.choices.Reply(strings.TrimSpace(input))
}

// Turn sends one message and follows the turn until the Assistant answers, asking the person whenever
// it waits on them.
func (c *Chat) Turn(ctx context.Context, message string) error {
	c.choices = nil
	events, errs, err := c.API.Send(ctx, c.Session, message)
	if err != nil {
		return err
	}
	status := ""
	for event := range events {
		data, _ := event["data"].(map[string]any)
		switch str(event, "type") {
		case "status":
			if s := str(event, "content"); s != "" && s != status {
				status = s
				c.note("· " + s)
			}
		case "tool_call":
			name := shortName(str(event, "tool_name"))
			if name != "propose_plan" && name != "ask_form" {
				c.note("· " + humanize(name))
			}
		case "tool_result":
			if result, ok := event["result"].(map[string]any); ok && result["error"] != nil {
				c.note("✗ " + humanize(shortName(str(event, "tool_name"))) + " failed")
			}
		case "tool_approval_request":
			if data != nil {
				if err := c.decide(ctx, data); err != nil {
					return err
				}
			}
		case "error":
			text := str(event, "message")
			if text == "" {
				text = str(event, "content")
			}
			if text == "" {
				text = "the Assistant stopped"
			}
			return errors.New(text)
		case "completion":
			return c.answer(data)
		}
	}
	select {
	case err := <-errs:
		return err
	default:
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errors.New("the stream ended before the Assistant answered")
}

func (c *Chat) answer(data map[string]any) error {
	text := str(data, "clean_message")
	if text == "" {
		text = str(data, "message")
	}
	md, choices := Markdown(text)
	c.choices = choices
	fmt.Fprintln(c.Out, c.render(md))
	if ok, present := data["success"].(bool); present && !ok {
		return ErrFailed
	}
	return nil
}

func (c *Chat) render(md string) string {
	if !c.Pretty {
		return strings.TrimRight(md, "\n") + "\n"
	}
	width := c.Width
	if width <= 0 || width > 100 {
		width = 100
	}
	style := "light"
	if c.Dark {
		style = "dark"
	}
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle(style), glamour.WithWordWrap(width-4))
	if err != nil {
		return md
	}
	out, err := r.Render(md)
	if err != nil {
		return md
	}
	return strings.TrimRight(out, "\n") + "\n"
}

func (c *Chat) note(line string) {
	fmt.Fprintln(c.Log, output.Styles.Muted.Render("  "+line))
}

// decide asks the person about a tool call waiting for approval and sends their answer.
func (c *Chat) decide(ctx context.Context, data map[string]any) error {
	id := str(data, "tool_call_id")
	tool := shortName(str(data, "tool_name"))
	if id == "" {
		return nil
	}
	if !c.Ask {
		fmt.Fprintf(c.Log, "Waiting for an answer to %s. Answer it in the dashboard's Assistant; this waits.\n", humanize(tool))
		return nil
	}
	args, _ := data["arguments"].(map[string]any)
	meta, _ := data["metadata"].(map[string]any)
	var d Decision
	var err error
	switch {
	case tool == "propose_plan":
		d, err = c.askPlan(args)
	case tool == "ask_form" && meta != nil && meta["form"] != nil:
		d, err = c.askForm(meta["form"])
	default:
		d, err = c.askTool(tool, str(data, "message"), args)
	}
	if err != nil {
		return err
	}
	if err := c.API.Answer(ctx, c.Session, id, d); err != nil {
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.Status == 409 {
			c.note("Already answered elsewhere.")
			return nil
		}
		return fmt.Errorf("couldn't send your answer: %w", err)
	}
	return nil
}

func (c *Chat) ask(prompt string) (string, error) {
	fmt.Fprint(c.Out, prompt)
	line, err := c.In.ReadString('\n')
	if err != nil && line == "" {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

func (c *Chat) askTool(tool, message string, args map[string]any) (Decision, error) {
	if message == "" {
		message = "Allow the Assistant to " + humanize(tool) + "?"
	}
	fmt.Fprintln(c.Out)
	fmt.Fprintln(c.Out, output.Styles.Bold.Render(message))
	for _, line := range describe(args) {
		fmt.Fprintln(c.Out, output.Styles.Muted.Render("  "+line))
	}
	for {
		answer, err := c.ask("[y] yes   [a] yes, and don't ask again in this chat   [n] no › ")
		if err != nil {
			return Decision{}, err
		}
		switch strings.ToLower(answer) {
		case "y", "yes":
			return Decision{Decision: "approve"}, nil
		case "a", "always":
			return Decision{Decision: "approve_for_session"}, nil
		case "n", "no":
			reason, err := c.ask("Why not? (Enter to skip) › ")
			if err != nil {
				return Decision{}, err
			}
			return Decision{Decision: "deny", Reason: reason}, nil
		}
	}
}

func (c *Chat) askPlan(args map[string]any) (Decision, error) {
	fmt.Fprintln(c.Out)
	fmt.Fprintln(c.Out, output.Styles.Bold.Render("Plan"))
	if s := str(args, "summary"); s != "" {
		fmt.Fprintln(c.Out, "  "+s)
	}
	if e := str(args, "evidence"); e != "" {
		fmt.Fprintln(c.Out, output.Styles.Muted.Render("  Based on "+e))
	}
	if ds, ok := args["datasource"].(map[string]any); ok {
		line := "Data source: " + str(ds, "name")
		if i := str(ds, "integration"); i != "" {
			line += " (from " + i
			if f := str(ds, "folder"); f != "" {
				line += ", " + f
			}
			line += ")"
		}
		fmt.Fprintln(c.Out, "  "+line)
	}
	if t, ok := args["table"].(map[string]any); ok {
		line := "Table: " + str(t, "name")
		if cols, ok := t["columns"].([]any); ok && len(cols) > 0 {
			names := []string{}
			for _, col := range cols {
				if m, ok := col.(map[string]any); ok && str(m, "name") != "" {
					names = append(names, str(m, "name"))
				}
			}
			line += " — " + strings.Join(names, ", ")
		}
		fmt.Fprintln(c.Out, "  "+line)
	}
	if a, ok := args["agent"].(map[string]any); ok {
		fmt.Fprintln(c.Out, "  Agent: "+str(a, "name"))
	}
	answer, err := c.ask("Build it? [y] yes   [n] no, or say what to change › ")
	if err != nil {
		return Decision{}, err
	}
	switch strings.ToLower(answer) {
	case "y", "yes", "build it":
		return Decision{Decision: "approve"}, nil
	case "n", "no", "":
		return Decision{Decision: "deny", Reason: "Not this plan."}, nil
	}
	return Decision{Decision: "deny", Reason: answer}, nil
}

// askForm fills in a form the Assistant asked for (ask_form): its answers approve the call; /cancel
// dismisses it.
func (c *Chat) askForm(raw any) (Decision, error) {
	var form struct {
		Title   string `json:"title"`
		Message string `json:"message"`
		Fields  []struct {
			ID       string `json:"id"`
			Label    string `json:"label"`
			Kind     string `json:"kind"`
			Required bool   `json:"required"`
			Default  any    `json:"default"`
			Options  []struct {
				Value string `json:"value"`
				Label string `json:"label"`
			} `json:"options"`
			Files []struct {
				ID      string `json:"id"`
				Name    string `json:"name"`
				Changed bool   `json:"changed"`
			} `json:"files"`
		} `json:"fields"`
	}
	b, _ := json.Marshal(raw)
	if json.Unmarshal(b, &form) != nil {
		return Decision{Decision: "deny", Reason: "The form couldn't be shown at the terminal."}, nil
	}
	fmt.Fprintln(c.Out)
	fmt.Fprintln(c.Out, output.Styles.Bold.Render(form.Title))
	if form.Message != "" {
		fmt.Fprintln(c.Out, "  "+form.Message)
	}
	fmt.Fprintln(c.Out, output.Styles.Muted.Render("  /cancel dismisses the form."))
	answers := map[string]any{}
	for _, f := range form.Fields {
		for {
			var labels []string
			switch f.Kind {
			case "choice", "choices":
				for _, o := range f.Options {
					labels = append(labels, o.Label)
				}
			case "files":
				for _, file := range f.Files {
					name := file.Name
					if file.Changed {
						name += " (changed)"
					}
					labels = append(labels, name)
				}
			}
			for i, l := range labels {
				fmt.Fprintf(c.Out, "  %d. %s\n", i+1, l)
			}
			hint := ""
			switch f.Kind {
			case "choice":
				hint = " (a number)"
			case "choices":
				hint = " (numbers, like 1,3)"
			case "files":
				hint = " (numbers, or all)"
			}
			if d, ok := f.Default.(string); ok && d != "" && f.Kind == "text" {
				hint = " [" + d + "]"
			}
			input, err := c.ask(f.Label + hint + " › ")
			if err != nil {
				return Decision{}, err
			}
			if input == "/cancel" {
				return Decision{Decision: "deny", Reason: "Dismissed."}, nil
			}
			value, ok := formValue(f.Kind, input, f.Default, len(labels), func(i int) string {
				if f.Kind == "files" {
					return f.Files[i].ID
				}
				return f.Options[i].Value
			})
			if !ok {
				fmt.Fprintln(c.Out, output.Styles.Muted.Render("  That isn't one of the answers."))
				continue
			}
			if value == nil {
				if f.Required {
					fmt.Fprintln(c.Out, output.Styles.Muted.Render("  This one needs an answer."))
					continue
				}
				break
			}
			answers[f.ID] = value
			break
		}
	}
	return Decision{Decision: "approve", Answers: answers}, nil
}

// formValue reads one field's answer: nil when it was left empty, false when it isn't a valid answer.
func formValue(kind, input string, def any, count int, pick func(int) string) (any, bool) {
	if input == "" {
		switch d := def.(type) {
		case string:
			if d != "" {
				return d, true
			}
		case []any:
			if len(d) > 0 {
				return d, true
			}
		}
		return nil, true
	}
	switch kind {
	case "choice":
		n, ok := number(input, count)
		if !ok {
			return nil, false
		}
		return pick(n), true
	case "choices", "files":
		if kind == "files" && strings.EqualFold(input, "all") {
			all := make([]string, count)
			for i := range all {
				all[i] = pick(i)
			}
			return all, true
		}
		var values []string
		for _, part := range strings.FieldsFunc(input, func(r rune) bool { return r == ',' || r == ' ' }) {
			n, ok := number(part, count)
			if !ok {
				return nil, false
			}
			values = append(values, pick(n))
		}
		return values, true
	}
	return input, true
}

func number(s string, count int) (int, bool) {
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil || fmt.Sprint(n) != s || n < 1 || n > count {
		return 0, false
	}
	return n - 1, true
}

// describe lists a tool call's arguments, one short line each.
func describe(args map[string]any) []string {
	keys := make([]string, 0, len(args))
	for k := range args {
		if k != "project_id" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	lines := []string{}
	for _, k := range keys {
		var v string
		switch val := args[k].(type) {
		case string:
			v = val
		default:
			b, _ := json.Marshal(val)
			v = string(b)
		}
		v = strings.ReplaceAll(v, "\n", " ")
		if len(v) > 100 {
			v = v[:97] + "…"
		}
		lines = append(lines, humanize(k)+": "+v)
	}
	return lines
}

var toolPrefix = regexp.MustCompile(`^.*(\.|:|__)`)

// shortName is a tool's own name without the namespace a sub-agent or server adds.
func shortName(name string) string {
	return toolPrefix.ReplaceAllString(name, "")
}

func humanize(name string) string {
	return strings.ReplaceAll(name, "_", " ")
}

func str(m map[string]any, key string) string {
	if m == nil {
		return ""
	}
	s, _ := m[key].(string)
	return s
}

// PollInterval is how often PickUp reads a turn it follows.
var PollInterval = 2 * time.Second

// PickUp follows the newest turn of a chat being reopened: a turn still running is followed to its
// answer, and an approval already waiting is asked now (its turn's stream is gone, so it would otherwise
// go unseen). A finished turn, or a chat with no message, needs nothing.
func (c *Chat) PickUp(ctx context.Context) error {
	turn, err := c.API.LatestTurn(ctx, c.Session)
	if err != nil || turn == nil {
		return err
	}
	switch turn.Status {
	case "running":
		c.note("· The Assistant is still working on your last message")
	case "input_required":
		c.note("· The Assistant is waiting for you")
	default:
		return nil
	}
	asked := map[string]bool{}
	for {
		switch turn.Status {
		case "completed":
			return c.answerTurn(turn)
		case "failed":
			if turn.Error == "" {
				return errors.New("the Assistant stopped")
			}
			return errors.New(turn.Error)
		case "input_required":
			for _, pending := range turn.Pending {
				id := str(pending, "tool_call_id")
				if id == "" || asked[id] {
					continue
				}
				asked[id] = true
				if !c.Ask {
					// Without a prompt there is nothing to follow it with: say so and stop.
					return c.decide(ctx, pending)
				}
				if err := c.decide(ctx, pending); err != nil {
					return err
				}
			}
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(PollInterval):
		}
		next, err := c.API.LatestTurn(ctx, c.Session)
		if err != nil {
			return err
		}
		if next == nil || next.SignalID != turn.SignalID {
			// Someone sent a new message meanwhile (the dashboard, another terminal): that turn is theirs.
			return nil
		}
		turn = next
	}
}

func (c *Chat) answerTurn(turn *Turn) error {
	if turn.Done == nil {
		return nil
	}
	data := map[string]any{"clean_message": turn.Done.Response.CleanMessage, "message": turn.Done.Response.Message}
	if turn.Done.Response.Message == "" {
		data["message"] = turn.Done.Answer
	}
	if turn.Done.Response.Success != nil {
		data["success"] = *turn.Done.Response.Success
	}
	return c.answer(data)
}
