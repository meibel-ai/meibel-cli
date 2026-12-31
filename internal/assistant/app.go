package assistant

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// App is `meibel` at a terminal: a Bubble Tea chat with the project's Assistant, drawn as the terminal
// storyboard draws it (design canvas, T2, T3, T5–T9). Finished turns go to the scrollback; the live
// part (the turn in progress, the Progress panel, a card waiting on the person, the composer and the
// key hints) is drawn below them.
type App struct {
	API     *API
	Session string
	Project string // "Acme / Contract review", for the header
	Env     string // "dev" outside production
	Dark    bool
	Reopen  bool // the chat was reopened: pick up a turn left running or waiting

	width, height int
	composer      textarea.Model
	spin          spinner.Model

	turn    *liveTurn
	queue   []string // sent while a turn runs: each goes when it ends
	card    *card
	choices *choiceList
	chats   *chatPicker
	panel   bool // the Progress panel beside a running turn
	note    string
	quitArm bool // ctrl+c once more leaves
}

type liveTurn struct {
	cancel  context.CancelFunc
	events  <-chan map[string]any
	errs    <-chan error
	status  string
	tools   []toolRow
	partial string // the answer's JSON so far
	text    string // the answer so far
	started time.Time
	polling bool // a reopened turn, followed by reading its state
	signal  string
}

type toolRow struct {
	id, name, detail string
	done, failed     bool
	waiting          bool
	decided          string // "approved", "approved for this chat", "declined", "dismissed"
}

// --- messages ---

type eventMsg map[string]any
type streamEndMsg struct{ err error }
type startedMsg struct {
	events <-chan map[string]any
	errs   <-chan error
	cancel context.CancelFunc
	err    error
}
type answeredMsg struct {
	toolCallID string
	err        error
}
type turnStateMsg struct {
	turn *Turn
	err  error
}
type chatsMsg struct {
	items []chatItem
	err   error
}
type newChatMsg struct {
	session Session
	err     error
}
type pollMsg struct{}

// NewApp is the chat, ready to run with tea.NewProgram(app).
func NewApp(api *API, session, project, env string, dark, reopen bool) *App {
	ta := textarea.New()
	ta.Placeholder = "Describe what you need"
	ta.ShowLineNumbers = false
	ta.Prompt = ""
	ta.CharLimit = 8000
	ta.SetHeight(1)
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.FocusedStyle.Placeholder = sMuted
	ta.FocusedStyle.Text = sText
	ta.KeyMap.InsertNewline.SetKeys("alt+enter", "ctrl+j")
	ta.Focus()

	sp := spinner.New(spinner.WithSpinner(spinner.Dot), spinner.WithStyle(sAccent))
	return &App{API: api, Session: session, Project: project, Env: env, Dark: dark, Reopen: reopen,
		composer: ta, spin: sp, panel: true, width: 100}
}

func (a *App) Init() tea.Cmd {
	header := sSel.Render(" Meibel ")
	if a.Env != "" {
		header += " " + sAmber.Render("● "+a.Env)
		if a.Project != "" {
			header += sMuted.Render(" ·")
		}
	}
	if a.Project != "" {
		header += " " + sMuted.Render(a.Project)
	}
	// One print, so nothing lands between the header and its line (a Batch runs in any order).
	intro := "Describe what you need: it can build data sources, tables and agents in this project, or explain anything."
	if a.Reopen {
		intro = "Reopened your chat " + a.Session + "."
	}
	cmds := []tea.Cmd{
		textarea.Blink,
		a.spin.Tick,
		tea.Println(header + "\n\n" + sMuted.Render(intro) + "\n"),
	}
	if a.Reopen {
		cmds = append(cmds, a.readTurn())
	}
	return tea.Batch(cmds...)
}

// --- commands ---

func (a *App) send(message string) tea.Cmd {
	api, session := a.API, a.Session
	return func() tea.Msg {
		ctx, cancel := context.WithCancel(context.Background())
		events, errs, err := api.Send(ctx, session, message)
		if err != nil {
			cancel()
		}
		return startedMsg{events: events, errs: errs, cancel: cancel, err: err}
	}
}

func next(events <-chan map[string]any, errs <-chan error) tea.Cmd {
	return func() tea.Msg {
		ev, ok := <-events
		if !ok {
			select {
			case err := <-errs:
				return streamEndMsg{err: err}
			default:
				return streamEndMsg{}
			}
		}
		return eventMsg(ev)
	}
}

func (a *App) answer(toolCallID string, d Decision) tea.Cmd {
	api, session := a.API, a.Session
	return func() tea.Msg {
		err := api.Answer(context.Background(), session, toolCallID, d)
		var apiErr *APIError
		if errors.As(err, &apiErr) && apiErr.Status == 409 {
			err = nil // already answered elsewhere
		}
		return answeredMsg{toolCallID: toolCallID, err: err}
	}
}

func (a *App) readTurn() tea.Cmd {
	api, session := a.API, a.Session
	return func() tea.Msg {
		t, err := api.LatestTurn(context.Background(), session)
		return turnStateMsg{turn: t, err: err}
	}
}

func (a *App) listChats() tea.Cmd {
	api := a.API
	return func() tea.Msg {
		items, err := api.Chats(context.Background(), 50)
		return chatsMsg{items: items, err: err}
	}
}

func (a *App) newChat() tea.Cmd {
	api := a.API
	return func() tea.Msg {
		s, err := api.Start(context.Background())
		return newChatMsg{session: s, err: err}
	}
}

// --- update ---

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width, a.height = msg.Width, msg.Height
		a.composer.SetWidth(min(a.width, 100) - 4)
		return a, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		a.spin, cmd = a.spin.Update(msg)
		return a, cmd

	case tea.KeyMsg:
		return a.key(msg)

	case startedMsg:
		if msg.err != nil {
			a.turn = nil
			return a, tea.Println(indent2(sRed.Render("✗ "+msg.err.Error())) + "\n")
		}
		a.turn.events, a.turn.errs, a.turn.cancel = msg.events, msg.errs, msg.cancel
		return a, next(msg.events, msg.errs)

	case eventMsg:
		if a.turn == nil {
			return a, nil
		}
		cmd := a.event(map[string]any(msg))
		if a.turn == nil { // the event ended the turn
			return a, tea.Batch(cmd, a.drainQueue())
		}
		return a, tea.Batch(cmd, next(a.turn.events, a.turn.errs))

	case streamEndMsg:
		if a.turn == nil {
			return a, nil
		}
		text := "the stream ended before the Assistant answered"
		if msg.err != nil {
			text = msg.err.Error()
		}
		out := a.finishTurn(sRed.Render("✗ " + text))
		return a, tea.Batch(out, a.drainQueue())

	case answeredMsg:
		if msg.err != nil {
			return a, tea.Println(indent2(sRed.Render("✗ Couldn't send your answer: " + msg.err.Error())))
		}
		if a.turn != nil {
			for i := range a.turn.tools {
				if a.turn.tools[i].id == msg.toolCallID {
					a.turn.tools[i].waiting = false
				}
			}
			if a.turn.polling {
				return a, tea.Tick(PollInterval, func(time.Time) tea.Msg { return pollMsg{} })
			}
		}
		return a, nil

	case pollMsg:
		return a, a.readTurn()

	case turnStateMsg:
		return a.turnState(msg)

	case chatsMsg:
		if msg.err != nil {
			a.chats = nil
			return a, tea.Println(indent2(sRed.Render("✗ Couldn't list your chats: " + msg.err.Error())))
		}
		if a.chats != nil {
			a.chats.items, a.chats.loading = msg.items, false
		}
		return a, nil

	case newChatMsg:
		if msg.err != nil {
			return a, tea.Println(indent2(sRed.Render("✗ Couldn't start a chat: " + msg.err.Error())))
		}
		a.Session = msg.session.ID
		return a, tea.Println(sMuted.Render("  New chat.") + "\n")
	}

	var cmd tea.Cmd
	a.composer, cmd = a.composer.Update(msg)
	return a, cmd
}

func (a *App) key(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	if k.String() != "ctrl+c" {
		a.quitArm = false
	}
	if a.chats != nil {
		return a.chatsKey(k)
	}
	if a.card != nil {
		return a.cardKey(k)
	}
	switch k.String() {
	case "ctrl+c":
		switch {
		case a.turn != nil && !a.turn.polling:
			a.turn.cancel()
			out := a.finishTurn(sMuted.Render("Stopped watching. The Assistant may still finish; its answer stays in this chat."))
			return a, out
		case a.turn != nil:
			a.turn = nil
			return a, tea.Println(indent2(sMuted.Render("Stopped watching.")))
		case a.composer.Value() != "":
			a.composer.Reset()
			return a, nil
		case a.quitArm:
			return a, tea.Quit
		default:
			a.quitArm = true
			a.note = "Press ctrl+c again to leave."
			return a, nil
		}
	case "ctrl+d":
		if a.composer.Value() == "" {
			return a, tea.Quit
		}
	case "ctrl+r":
		return a.openChats()
	case "tab":
		if a.turn != nil {
			a.panel = !a.panel
			return a, nil
		}
	case "esc":
		switch {
		case a.choices != nil:
			a.choices = nil
			return a, nil
		case a.turn != nil && a.panel:
			a.panel = false
			return a, nil
		}
	case "up", "down":
		if a.choices != nil && a.composer.Value() == "" {
			a.choices.move(k.String())
			return a, nil
		}
	case " ":
		if a.choices != nil && a.choices.c.Multiple && a.composer.Value() == "" {
			a.choices.toggle()
			return a, nil
		}
	case "enter":
		return a.submit()
	}
	var cmd tea.Cmd
	a.composer, cmd = a.composer.Update(k)
	a.composer.SetHeight(min(max(a.composer.LineCount(), 1), 6))
	return a, cmd
}

// submit sends what the person typed (or picked from the last answer's choices).
func (a *App) submit() (tea.Model, tea.Cmd) {
	text := strings.TrimSpace(a.composer.Value())
	if text == "" && a.choices != nil {
		text = a.choices.reply()
	}
	if text == "" {
		return a, nil
	}
	a.composer.Reset()
	a.composer.SetHeight(1)
	a.note = ""
	switch text {
	case "/exit", "/quit":
		return a, tea.Quit
	case "/chats":
		return a.openChats()
	case "/new":
		a.choices = nil
		return a, a.newChat()
	case "/help":
		return a, tea.Println(helpText())
	}
	if a.choices != nil {
		text = a.choices.c.Reply(text)
		a.choices = nil
	}
	if a.turn != nil {
		a.queue = append(a.queue, text)
		a.note = "Queued: it goes when this turn ends."
		return a, nil
	}
	return a, a.startTurn(text)
}

func (a *App) startTurn(text string) tea.Cmd {
	a.turn = &liveTurn{started: time.Now(), status: "Thinking"}
	a.panel = true
	// Wrapped to the window, with a hanging indent: a line wider than the terminal throws off the
	// inline renderer's line count and leaves stray characters behind.
	body := lipgloss.NewStyle().Width(max(min(a.width, 120)-2, 20)).Render(text)
	echo := sAccent.Render("❯") + " " + sText.Render(strings.ReplaceAll(body, "\n", "\n  ")) + "\n"
	return tea.Batch(tea.Println(echo), a.send(text))
}

func (a *App) drainQueue() tea.Cmd {
	if len(a.queue) == 0 || a.turn != nil || a.card != nil {
		return nil
	}
	text := a.queue[0]
	a.queue = a.queue[1:]
	if len(a.queue) == 0 {
		a.note = ""
	}
	return a.startTurn(text)
}

// event takes one event of the turn's stream.
func (a *App) event(ev map[string]any) tea.Cmd {
	t := a.turn
	switch str(ev, "type") {
	case "status":
		if s := str(ev, "content"); s != "" {
			t.status = strings.TrimSuffix(s, "...")
		}
	case "tool_call":
		name := shortName(str(ev, "tool_name"))
		args, _ := ev["arguments"].(map[string]any)
		t.tools = append(t.tools, toolRow{id: str(ev, "tool_id"), name: name, detail: toolDetail(args)})
		t.status = ""
	case "tool_result":
		failed := false
		if r, ok := ev["result"].(map[string]any); ok && r["error"] != nil {
			failed = true
		}
		for i := range t.tools {
			if t.tools[i].id == str(ev, "tool_id") {
				t.tools[i].done, t.tools[i].failed, t.tools[i].waiting = true, failed, false
			}
		}
	case "partial_delta_json":
		t.partial += str(ev, "content")
		t.text = partialString(t.partial, "message")
	case "partial_delta", "delta":
		t.text += str(ev, "content")
	case "tool_approval_request":
		data, _ := ev["data"].(map[string]any)
		if data != nil {
			for i := range t.tools {
				if t.tools[i].id == str(data, "tool_call_id") {
					t.tools[i].waiting = true
				}
			}
			a.card = newCard(data)
		}
	case "error":
		text := str(ev, "message")
		if text == "" {
			text = str(ev, "content")
		}
		if text == "" {
			text = "the Assistant stopped"
		}
		return a.finishTurn(sRed.Render("✗ " + text))
	case "completion":
		data, _ := ev["data"].(map[string]any)
		return a.complete(data)
	}
	return nil
}

func (a *App) complete(data map[string]any) tea.Cmd {
	text := str(data, "clean_message")
	if text == "" {
		text = str(data, "message")
	}
	if text == "" && a.turn != nil {
		text = a.turn.text
	}
	md, choices := AppMarkdown(text)
	answer := markdown(md, min(a.width, 100), a.Dark)
	if ok, present := data["success"].(bool); present && !ok {
		answer += "\n" + indent2(sRed.Render("✗ The Assistant couldn't finish this."))
	}
	if choices != nil {
		a.choices = &choiceList{c: choices, picked: map[int]bool{}}
	}
	return a.finishTurn(answer)
}

// finishTurn prints the turn's tool steps and its ending to the scrollback and clears the live turn.
func (a *App) finishTurn(ending string) tea.Cmd {
	t := a.turn
	a.turn = nil
	a.card = nil
	var b strings.Builder
	if t != nil {
		for _, tool := range t.tools {
			b.WriteString(toolLine(tool, "") + "\n")
		}
		if len(t.tools) > 0 {
			b.WriteString("\n")
		}
	}
	b.WriteString(ending + "\n")
	return tea.Println(b.String())
}

// turnState follows a reopened chat's newest turn.
func (a *App) turnState(msg turnStateMsg) (tea.Model, tea.Cmd) {
	if msg.err != nil || msg.turn == nil {
		if a.turn != nil && a.turn.polling {
			a.turn = nil
		}
		return a, nil
	}
	t := msg.turn
	switch t.Status {
	case "running", "input_required":
		if a.turn == nil {
			if t.Status == "running" {
				a.note = "The Assistant is still working on your last message."
			} else {
				a.note = "The Assistant is waiting for you."
			}
			a.turn = &liveTurn{polling: true, signal: t.SignalID, started: time.Now(), status: "Working"}
		} else if a.turn.signal != t.SignalID {
			a.turn = nil // a newer message took over (the dashboard, another terminal)
			return a, nil
		}
		if t.Status == "input_required" && a.card == nil && len(t.Pending) > 0 {
			a.card = newCard(t.Pending[0])
			return a, nil
		}
		if a.card != nil {
			return a, nil
		}
		return a, tea.Tick(PollInterval, func(time.Time) tea.Msg { return pollMsg{} })
	case "completed":
		if a.turn == nil {
			return a, nil
		}
		a.note = ""
		data := map[string]any{}
		if t.Done != nil {
			data["clean_message"], data["message"] = t.Done.Response.CleanMessage, t.Done.Response.Message
			if t.Done.Response.Message == "" {
				data["message"] = t.Done.Answer
			}
		}
		return a, a.complete(data)
	case "failed":
		if a.turn == nil {
			return a, nil
		}
		a.note = ""
		return a, a.finishTurn(sRed.Render("✗ " + t.Error))
	}
	return a, nil
}

func (a *App) openChats() (tea.Model, tea.Cmd) {
	if a.turn != nil {
		a.note = "Chats open once this turn ends."
		return a, nil
	}
	f := textinput.New()
	f.Prompt = sMuted.Render("/ ")
	f.Placeholder = "filter"
	a.chats = &chatPicker{loading: true, filter: f}
	return a, a.listChats()
}

// --- view ---

func (a *App) View() string {
	width := min(a.width, 120)
	var b strings.Builder
	if a.chats != nil {
		b.WriteString(a.chats.view(width, a.Project))
		b.WriteString("\n" + keys("↑/↓", "move", "enter", "open", "/", "filter", "n", "new chat", "esc", "back"))
		return b.String()
	}

	left := a.turnView(min(width, 100))
	if a.showPanel(width) {
		panel := a.progressPanel()
		leftW := width - lipgloss.Width(panel) - 2
		left = lipgloss.NewStyle().Width(leftW).Render(a.turnView(leftW))
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, left, "  ", panel) + "\n")
	} else if left != "" {
		b.WriteString(left + "\n")
	}

	if a.card != nil {
		b.WriteString(a.card.view(min(width, 100)) + "\n\n")
		b.WriteString(a.card.footer())
		return b.String()
	}
	if a.choices != nil && a.turn == nil {
		b.WriteString(a.choices.view(min(width, 120)) + "\n")
	}

	b.WriteString(box("", a.composer.View(), cAccent, min(width, 100)) + "\n")
	if a.note != "" {
		b.WriteString("  " + sAmber.Render(a.note) + "\n")
	}
	switch {
	case a.turn != nil:
		hints := []string{"enter", "queue a message", "ctrl+c", "stop watching"}
		if width >= 104 && len(a.turn.tools) >= 2 {
			hints = append(hints, "tab", "panel")
		}
		b.WriteString(keys(hints...))
	case a.choices != nil:
		hints := []string{"↑↓", "choose", "enter", "send", "esc", "type instead"}
		if a.choices.c.Multiple {
			hints = []string{"↑↓", "move", "space", "pick", "enter", "send", "esc", "type instead"}
		}
		b.WriteString(keys(hints...))
	default:
		b.WriteString(keys("enter", "send", "alt+enter", "new line", "/", "commands", "ctrl+r", "chats", "ctrl+c", "quit"))
	}
	return b.String()
}

// showPanel is whether T6's Progress panel sits beside the turn: a wide terminal, two or more steps,
// and no card waiting (T7 shows the card alone).
func (a *App) showPanel(width int) bool {
	return a.turn != nil && a.panel && a.card == nil && width >= 104 && len(a.turn.tools) >= 2
}

// turnView is the turn in progress: its tool steps, what it is doing, and the answer so far.
func (a *App) turnView(width int) string {
	t := a.turn
	if t == nil {
		return ""
	}
	var b strings.Builder
	showTools := !a.showPanel(min(a.width, 120))
	if showTools {
		for _, tool := range t.tools {
			b.WriteString(toolLine(tool, a.spin.View()) + "\n")
		}
	}
	if t.text != "" {
		md, _ := AppMarkdown(t.text)
		lines := strings.Split(strings.TrimRight(wrap(md, width-4), "\n"), "\n")
		if len(lines) > 12 {
			lines = append([]string{sMuted.Render("…")}, lines[len(lines)-12:]...)
		}
		b.WriteString(indent2(sText.Render(strings.Join(lines, "\n"))) + "\n")
	} else if a.card == nil {
		status := t.status
		if status == "" {
			status = "Working"
		}
		elapsed := time.Since(t.started).Round(time.Second)
		b.WriteString("  " + strings.TrimRight(a.spin.View(), " ") + " " + sText.Render(status) + sMuted.Render(fmt.Sprintf(" · %s", elapsed)) + "\n")
	}
	return b.String()
}

// progressPanel is T6's Progress panel: the turn's steps, live.
func (a *App) progressPanel() string {
	var body strings.Builder
	body.WriteString(sBright.Render("STEPS") + "\n")
	tools := a.turn.tools
	if len(tools) > 12 {
		tools = tools[len(tools)-12:]
	}
	for _, tool := range tools {
		glyph := a.spin.View()
		switch {
		case tool.waiting:
			glyph = sAmber.Render("?")
		case tool.failed:
			glyph = sRed.Render("✗")
		case tool.done:
			glyph = sGreen.Render("✓")
		}
		body.WriteString(pad(cut(sText.Render(humanize(tool.name)), 28), 30) + glyph + "\n")
	}
	body.WriteString("\n" + sMuted.Render("tab hides this"))
	return box("Progress", body.String(), cMuted, 38)
}

func toolLine(tool toolRow, spin string) string {
	glyph := spin
	switch {
	case tool.waiting:
		glyph = sAmber.Render("?")
	case tool.failed:
		glyph = sRed.Render("✗")
	case tool.decided == "declined" || tool.decided == "dismissed" || tool.decided == "not this plan":
		glyph = sMuted.Render("✗")
	case tool.done:
		glyph = sGreen.Render("✓")
	case spin == "":
		glyph = sMuted.Render("·")
	}
	line := "  " + strings.TrimRight(glyph, " ") + " " + sBright.Render(humanize(tool.name))
	if tool.detail != "" {
		line += " " + sMuted.Render(tool.detail)
	}
	if tool.decided != "" {
		line += sMuted.Render(" · " + tool.decided)
	}
	return line
}

// toolDetail is one short argument worth showing: a name, a query or a path.
func toolDetail(args map[string]any) string {
	for _, key := range []string{"display_name", "name", "query", "question", "folder", "datasource_id", "batch_id"} {
		if v, ok := args[key].(string); ok && v != "" {
			if len(v) > 60 {
				v = v[:57] + "…"
			}
			return v
		}
	}
	return ""
}

func wrap(s string, width int) string {
	return lipgloss.NewStyle().Width(max(width, 20)).Render(s)
}

func helpText() string {
	rows := [][2]string{
		{"/new", "start a new chat"},
		{"/chats", "your chats in this project (ctrl+r)"},
		{"/exit", "leave (ctrl+d, or ctrl+c twice)"},
		{"alt+enter", "a new line in your message"},
		{"enter while it works", "queues your message for when the turn ends"},
	}
	var b strings.Builder
	for _, r := range rows {
		b.WriteString("  " + pad(sAccent.Render(r[0]), 24) + sMuted.Render(r[1]) + "\n")
	}
	return b.String()
}

// partialString reads a string field from JSON that may be cut off part way: `{"message":"Hello\nwor`
// gives "Hello\nwor".
func partialString(js, key string) string {
	i := strings.Index(js, `"`+key+`"`)
	if i < 0 {
		return ""
	}
	rest := strings.TrimLeft(js[i+len(key)+2:], " \t\n")
	if !strings.HasPrefix(rest, ":") {
		return ""
	}
	rest = strings.TrimLeft(rest[1:], " \t\n")
	if !strings.HasPrefix(rest, `"`) {
		return ""
	}
	var b strings.Builder
	for j := 1; j < len(rest); j++ {
		c := rest[j]
		switch c {
		case '"':
			return b.String()
		case '\\':
			if j+1 >= len(rest) {
				return b.String()
			}
			j++
			switch rest[j] {
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			case 'u':
				if j+4 < len(rest) {
					var r rune
					if _, err := fmt.Sscanf(rest[j+1:j+5], "%04x", &r); err == nil {
						b.WriteRune(r)
					}
					j += 4
				}
			default:
				b.WriteByte(rest[j])
			}
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// --- the last answer's choices ---

type choiceList struct {
	c      *Choices
	at     int
	picked map[int]bool
}

func (l *choiceList) move(dir string) {
	if dir == "up" && l.at > 0 {
		l.at--
	}
	if dir == "down" && l.at < len(l.c.Options)-1 {
		l.at++
	}
}

func (l *choiceList) toggle() { l.picked[l.at] = !l.picked[l.at] }

func (l *choiceList) reply() string {
	if !l.c.Multiple {
		return l.c.Options[l.at].Label
	}
	var picked []string
	for i, o := range l.c.Options {
		if l.picked[i] {
			picked = append(picked, o.Label)
		}
	}
	if len(picked) == 0 {
		picked = []string{l.c.Options[l.at].Label}
	}
	return strings.Join(picked, ", ")
}

func (l *choiceList) view(width int) string {
	var b strings.Builder
	for i, o := range l.c.Options {
		mark := ""
		if l.c.Multiple {
			mark = "○ "
			if l.picked[i] {
				mark = sGreen.Render("● ")
			}
		}
		text := o.Label
		if i == l.at {
			b.WriteString("  " + sSel.Render("▸ "+mark+text+" "))
		} else {
			b.WriteString("    " + mark + sText.Render(text))
		}
		if o.Detail != "" {
			b.WriteString(sMuted.Render("  " + o.Detail))
		}
		b.WriteString("\n")
	}
	lines := strings.Split(strings.TrimRight(b.String(), "\n"), "\n")
	for i, line := range lines {
		lines[i] = cut(line, width)
	}
	return strings.Join(lines, "\n") + "\n"
}

// --- chats (T9) ---

type chatItem struct {
	ID     string    `json:"id"`
	Title  string    `json:"title"`
	Status string    `json:"status"`
	Start  time.Time `json:"start_time"`
	Last   time.Time `json:"last_message_at"`
}

type chatPicker struct {
	items     []chatItem
	loading   bool
	at        int
	filter    textinput.Model
	filtering bool
}

func (p *chatPicker) shown() []chatItem {
	q := strings.ToLower(strings.TrimSpace(p.filter.Value()))
	if q == "" {
		return p.items
	}
	var out []chatItem
	for _, it := range p.items {
		if strings.Contains(strings.ToLower(it.Title), q) {
			out = append(out, it)
		}
	}
	return out
}

func (p *chatPicker) view(width int, project string) string {
	var b strings.Builder
	title := "Your chats"
	if project != "" {
		title += " in " + project
	}
	head := "  " + sBright.Render(title)
	right := sMuted.Render("/ to filter")
	b.WriteString(head + strings.Repeat(" ", max(width-lipgloss.Width(head)-lipgloss.Width(right)-2, 2)) + right + "\n\n")
	if p.filtering || p.filter.Value() != "" {
		b.WriteString("  " + p.filter.View() + "\n\n")
	}
	if p.loading {
		return b.String() + "  " + sMuted.Render("Loading…") + "\n"
	}
	items := p.shown()
	if len(items) == 0 {
		return b.String() + "  " + sMuted.Render("No chats yet. n starts one.") + "\n"
	}
	start := 0
	if p.at >= 6 {
		start = p.at - 5
	}
	for i := start; i < len(items) && i < start+6; i++ {
		it := items[i]
		titleText := it.Title
		if titleText == "" {
			titleText = "Untitled chat"
		}
		desc := chatStatus(it)
		if i == p.at {
			b.WriteString("  " + sAccent.Render("│") + " " + sBright.Render(cut(titleText, width-6)) + "\n")
			b.WriteString("  " + sAccent.Render("│") + " " + sAccent.Render(desc) + "\n\n")
		} else {
			b.WriteString("    " + sText.Render(cut(titleText, width-6)) + "\n")
			b.WriteString("    " + sMuted.Render(desc) + "\n\n")
		}
	}
	return b.String()
}

func chatStatus(it chatItem) string {
	when := it.Last
	if when.IsZero() {
		when = it.Start
	}
	state := "Answered"
	if strings.EqualFold(it.Status, "RUNNING") && it.Last.IsZero() {
		state = "Working"
	} else if !strings.EqualFold(it.Status, "RUNNING") {
		state = strings.Title(strings.ToLower(it.Status))
	}
	return state + " · " + ago(when)
}

func ago(t time.Time) string {
	if t.IsZero() {
		return "just now"
	}
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%d min ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%d h ago", int(d.Hours()))
	case d < 48*time.Hour:
		return "yesterday"
	case d < 7*24*time.Hour:
		return fmt.Sprintf("%d days ago", int(d.Hours()/24))
	}
	return t.Local().Format("Jan 2")
}

func (a *App) chatsKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	p := a.chats
	if p.filtering {
		switch k.String() {
		case "esc":
			p.filtering = false
			p.filter.Blur()
			p.filter.Reset()
			return a, nil
		case "enter", "up", "down":
			p.filtering = false
			p.filter.Blur()
		default:
			var cmd tea.Cmd
			p.filter, cmd = p.filter.Update(k)
			p.at = 0
			return a, cmd
		}
	}
	items := p.shown()
	switch k.String() {
	case "ctrl+c", "esc", "q":
		a.chats = nil
	case "up", "k":
		if p.at > 0 {
			p.at--
		}
	case "down", "j":
		if p.at < len(items)-1 {
			p.at++
		}
	case "/":
		p.filtering = true
		p.filter.Focus()
		return a, textinput.Blink
	case "n":
		a.chats = nil
		return a, a.newChat()
	case "enter":
		if len(items) == 0 {
			return a, nil
		}
		chosen := items[p.at]
		a.chats = nil
		a.choices = nil
		a.Session = chosen.ID
		title := chosen.Title
		if title == "" {
			title = chosen.ID
		}
		return a, tea.Batch(tea.Println(sMuted.Render("  Reopened “"+title+"”")+"\n"), a.readTurn())
	}
	return a, nil
}

// Chats is the caller's Assistant chats in this project, most recently active first.
func (api *API) Chats(ctx context.Context, limit int) ([]chatItem, error) {
	var list struct {
		Data []chatItem `json:"data"`
	}
	err := api.do(ctx, "GET", fmt.Sprintf("/assistant/sessions?limit=%d", limit), nil, &list)
	return list.Data, err
}

// sortedKeys is a map's keys in order (stable card rows).
func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func compact(v any) string {
	switch val := v.(type) {
	case string:
		return strings.ReplaceAll(val, "\n", " ")
	case nil:
		return ""
	}
	b, _ := json.Marshal(v)
	return string(b)
}
