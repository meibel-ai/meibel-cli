package assistant

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// card is a tool call waiting on the person: the plan (propose_plan, T5), a form (ask_form), or any
// other call (the "Needs your OK" card of T3 and T7).
type card struct {
	id, tool, message string
	args              map[string]any
	kind              string // plan, form or tool
	opt               int
	details           bool

	changing bool // the plan: saying what to change
	change   textinput.Model

	form *formState
}

func newCard(data map[string]any) *card {
	c := &card{id: str(data, "tool_call_id"), tool: shortName(str(data, "tool_name")), message: str(data, "message"), kind: "tool"}
	c.args, _ = data["arguments"].(map[string]any)
	meta, _ := data["metadata"].(map[string]any)
	switch {
	case c.tool == "propose_plan":
		c.kind = "plan"
		c.change = textinput.New()
		c.change.Prompt = ""
		c.change.Placeholder = "say what to change"
	case c.tool == "ask_form" && meta != nil && meta["form"] != nil:
		if f := newForm(meta["form"]); f != nil {
			c.kind, c.form = "form", f
		}
	}
	return c
}

func (c *card) labels() []string {
	switch c.kind {
	case "plan":
		return []string{"Build it", "Change it", "No"}
	default:
		return []string{"Approve", "Approve for this chat", "Decline"}
	}
}

// --- keys ---

func (a *App) cardKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	c := a.card
	if c.kind == "form" {
		return a.formKey(k)
	}
	if c.changing {
		switch k.String() {
		case "esc":
			c.changing = false
			c.change.Blur()
			return a, nil
		case "enter":
			reason := strings.TrimSpace(c.change.Value())
			if reason == "" {
				return a, nil
			}
			return a.decide(Decision{Decision: "deny", Reason: reason}, "Asked for a change: "+reason)
		}
		var cmd tea.Cmd
		c.change, cmd = c.change.Update(k)
		return a, cmd
	}
	n := len(c.labels())
	switch k.String() {
	case "left", "h", "shift+tab":
		c.opt = (c.opt + n - 1) % n
	case "right", "l", "tab":
		c.opt = (c.opt + 1) % n
	case "d":
		c.details = !c.details
	case "e":
		if c.kind == "plan" {
			c.opt = 1
			c.changing = true
			c.change.Focus()
			return a, textinput.Blink
		}
	case "esc":
		if c.kind == "plan" {
			return a.decide(Decision{Decision: "deny", Reason: "Not now."}, "Not now")
		}
		return a.decide(Decision{Decision: "deny"}, "Declined")
	case "ctrl+c":
		return a.decide(Decision{Decision: "deny", Reason: "Stopped."}, "Declined")
	case "enter":
		switch {
		case c.kind == "plan" && c.opt == 0:
			return a.decide(Decision{Decision: "approve"}, "Build it")
		case c.kind == "plan" && c.opt == 1:
			c.changing = true
			c.change.Focus()
			return a, textinput.Blink
		case c.kind == "plan":
			return a.decide(Decision{Decision: "deny", Reason: "Not this plan."}, "No")
		case c.opt == 0:
			return a.decide(Decision{Decision: "approve"}, "Approved")
		case c.opt == 1:
			return a.decide(Decision{Decision: "approve_for_session"}, "Approved for this chat")
		default:
			return a.decide(Decision{Decision: "deny"}, "Declined")
		}
	}
	return a, nil
}

// decide sends the person's answer and records it in the chat.
func (a *App) decide(d Decision, said string) (tea.Model, tea.Cmd) {
	c := a.card
	a.card = nil
	decided := map[string]string{"approve": "approved", "approve_for_session": "approved for this chat", "deny": "declined"}[d.Decision]
	if said == "Dismissed" {
		decided = "dismissed"
	}
	if c.kind == "plan" {
		decided = map[string]string{"approve": "building it", "deny": "not this plan"}[d.Decision]
	}
	// The decision shows on the step's own line when the turn lists it; otherwise on a line of its own.
	if a.turn != nil {
		for i := range a.turn.tools {
			if a.turn.tools[i].id == c.id {
				a.turn.tools[i].decided = decided
				return a, a.answer(c.id, d)
			}
		}
	}
	glyph := sGreen.Render("✓")
	if d.Decision == "deny" {
		glyph = sMuted.Render("✗")
	}
	line := "  " + glyph + " " + sText.Render(said) + sMuted.Render(" · "+cardTitle(c)) + "\n"
	return a, tea.Batch(tea.Println(line), a.answer(c.id, d))
}

func cardTitle(c *card) string {
	switch c.kind {
	case "plan":
		return "the plan"
	case "form":
		return c.form.title
	}
	return humanize(c.tool)
}

func (c *card) footer() string {
	switch {
	case c.kind == "form":
		return c.form.footer()
	case c.changing:
		return keys("enter", "send the change", "esc", "back")
	case c.kind == "plan":
		return keys("← →", "choose", "enter", "confirm", "e", "change it", "esc", "not now")
	}
	return keys("← →", "choose", "enter", "confirm", "d", "details", "esc", "decline")
}

// --- views ---

func (c *card) view(width int) string {
	switch c.kind {
	case "plan":
		return c.planView(width)
	case "form":
		return c.form.view(width)
	}
	return c.toolView(width)
}

// toolView is T3/T7's amber "Needs your OK" card.
func (c *card) toolView(width int) string {
	question := c.message
	if question == "" {
		question = "Allow the Assistant to " + humanize(c.tool) + "?"
	}
	var body strings.Builder
	body.WriteString(sText.Render(question) + "\n\n")
	if c.details {
		pretty, _ := json.MarshalIndent(c.args, "", "  ")
		body.WriteString(sMuted.Render(string(pretty)) + "\n")
	} else {
		for _, key := range sortedKeys(c.args) {
			if key == "project_id" {
				continue
			}
			value := readable(c.args[key])
			if value == "" {
				continue
			}
			body.WriteString(label(humanize(key), 14) + sText.Render(cut(value, width-22)) + "\n")
		}
	}
	body.WriteString("\n" + options(c.labels(), c.opt))
	return indent2(box("Needs your OK", body.String(), cAmber, width-2))
}

// planView is T5: the plan card, then the confirm line.
func (c *card) planView(width int) string {
	var b strings.Builder
	if s := str(c.args, "summary"); s != "" {
		b.WriteString(indent2(wrap(sText.Render(s), width-4)) + "\n")
	}
	if e := str(c.args, "evidence"); e != "" {
		b.WriteString(indent2(sMuted.Render(wrap("Based on "+e, width-4))) + "\n")
	}
	var body strings.Builder
	step := 1
	row := func(name, value string) {
		body.WriteString(sBright.Render(pad(fmt.Sprintf("%d  %s", step, name), 17)) + sText.Render(value) + "\n")
		step++
	}
	if ds, ok := c.args["datasource"].(map[string]any); ok {
		value := str(ds, "name")
		if i := str(ds, "integration"); i != "" {
			value += sMuted.Render(" · from " + i)
			if f := str(ds, "folder"); f != "" {
				value += sMuted.Render(", " + f)
			}
		}
		row("Data source", value)
	}
	if t, ok := c.args["table"].(map[string]any); ok {
		cols, _ := t["columns"].([]any)
		row("Table", fmt.Sprintf("%s · %d fields", str(t, "name"), len(cols)))
		nameWidth := 12
		for _, col := range cols {
			if m, ok := col.(map[string]any); ok {
				nameWidth = max(nameWidth, len(str(m, "name"))+2)
			}
		}
		for _, col := range cols {
			m, ok := col.(map[string]any)
			if !ok {
				continue
			}
			line := "     " + sCyan.Render(pad(str(m, "name"), nameWidth)) + sText.Render(pad(str(m, "type"), 8))
			if d := str(m, "description"); d != "" {
				line += sMuted.Render(d)
			}
			body.WriteString(cut(line, width-8) + "\n")
		}
	}
	if ag, ok := c.args["agent"].(map[string]any); ok {
		row("Agent", str(ag, "name"))
	}
	if body.Len() == 0 {
		for _, key := range sortedKeys(c.args) {
			body.WriteString(label(humanize(key), 14) + sText.Render(cut(compact(c.args[key]), width-22)) + "\n")
		}
	}
	b.WriteString("\n" + indent2(box("Here's what I'll build", body.String(), cAccent, width-2)) + "\n\n")
	confirm := sAccent.Render("┃") + " " + sBright.Render("Build it?") + "    " + options(c.labels(), c.opt)
	b.WriteString(confirm)
	if c.changing {
		b.WriteString("\n" + sAccent.Render("┃") + " " + sMuted.Render("What should change? ") + c.change.View())
	}
	return b.String()
}

// --- forms (ask_form) ---

type formField struct {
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
}

type formState struct {
	title, message string
	fields         []formField
	at             int // the field being answered
	cursor         int // in a list field
	picked         map[int]bool
	input          textinput.Model
	answers        map[string]any
	shown          map[string]string // what each answered field shows
	problem        string
}

func newForm(raw any) *formState {
	var spec struct {
		Title   string      `json:"title"`
		Message string      `json:"message"`
		Fields  []formField `json:"fields"`
	}
	b, _ := json.Marshal(raw)
	if json.Unmarshal(b, &spec) != nil || spec.Title == "" || len(spec.Fields) == 0 {
		return nil
	}
	f := &formState{title: spec.Title, message: spec.Message, fields: spec.Fields,
		answers: map[string]any{}, shown: map[string]string{}}
	f.input = textinput.New()
	f.input.Prompt = ""
	f.begin()
	return f
}

// begin readies the current field.
func (f *formState) begin() {
	f.cursor, f.picked, f.problem = 0, map[int]bool{}, ""
	if f.at >= len(f.fields) {
		return
	}
	field := f.fields[f.at]
	f.input.Reset()
	f.input.Blur()
	switch field.Kind {
	case "text":
		if d, ok := field.Default.(string); ok {
			f.input.SetValue(d)
		}
		f.input.Focus()
	case "choice":
		if d, ok := field.Default.(string); ok {
			for i, o := range field.Options {
				if o.Value == d {
					f.cursor = i
				}
			}
		}
	case "choices":
		if d, ok := field.Default.([]any); ok {
			for i, o := range field.Options {
				for _, v := range d {
					if v == o.Value {
						f.picked[i] = true
					}
				}
			}
		}
	}
}

func (f *formState) items() []string {
	field := f.fields[f.at]
	var out []string
	switch field.Kind {
	case "choice", "choices":
		for _, o := range field.Options {
			out = append(out, o.Label)
		}
	case "files":
		for _, file := range field.Files {
			name := file.Name
			if file.Changed {
				name += sAmber.Render(" changed")
			}
			out = append(out, name)
		}
	}
	return out
}

func (f *formState) value(i int) string {
	field := f.fields[f.at]
	if field.Kind == "files" {
		return field.Files[i].ID
	}
	return field.Options[i].Value
}

func (a *App) formKey(k tea.KeyMsg) (tea.Model, tea.Cmd) {
	f := a.card.form
	field := f.fields[f.at]
	n := len(f.items())
	switch k.String() {
	case "esc", "ctrl+c":
		return a.decide(Decision{Decision: "deny", Reason: "Dismissed."}, "Dismissed")
	case "enter":
		if !f.take() {
			return a, nil
		}
		f.at++
		if f.at >= len(f.fields) {
			return a.decide(Decision{Decision: "approve", Answers: f.answers}, "Sent")
		}
		f.begin()
		if f.fields[f.at].Kind == "text" {
			return a, textinput.Blink
		}
		return a, nil
	}
	if field.Kind == "text" {
		var cmd tea.Cmd
		f.input, cmd = f.input.Update(k)
		return a, cmd
	}
	switch k.String() {
	case "up", "left", "k":
		if f.cursor > 0 {
			f.cursor--
		}
	case "down", "right", "j":
		if f.cursor < n-1 {
			f.cursor++
		}
	case " ":
		if field.Kind != "choice" {
			f.picked[f.cursor] = !f.picked[f.cursor]
		}
	case "a":
		if field.Kind == "files" {
			all := len(f.picked) < n
			for i := 0; i < n; i++ {
				f.picked[i] = all
			}
		}
	}
	return a, nil
}

// take records the current field's answer; false (with a problem shown) when it needs one.
func (f *formState) take() bool {
	field := f.fields[f.at]
	switch field.Kind {
	case "text":
		v := strings.TrimSpace(f.input.Value())
		if v == "" {
			if field.Required {
				f.problem = "This one needs an answer."
				return false
			}
			return true
		}
		f.answers[field.ID], f.shown[field.ID] = v, v
	case "choice":
		f.answers[field.ID], f.shown[field.ID] = f.value(f.cursor), f.items()[f.cursor]
	default:
		var values, names []string
		for i := range f.items() {
			if f.picked[i] {
				values = append(values, f.value(i))
				names = append(names, f.items()[i])
			}
		}
		if len(values) == 0 {
			if field.Required {
				f.problem = "Pick at least one (space picks, a picks all)."
				return false
			}
			return true
		}
		f.answers[field.ID] = values
		f.shown[field.ID] = fmt.Sprintf("%d picked", len(values))
		if len(values) <= 3 {
			f.shown[field.ID] = strings.Join(names, ", ")
		}
	}
	return true
}

func (f *formState) view(width int) string {
	var body strings.Builder
	if f.message != "" {
		body.WriteString(sText.Render(f.message) + "\n\n")
	}
	for i, field := range f.fields {
		switch {
		case i < f.at:
			body.WriteString(label(field.Label, 22) + sText.Render(f.shown[field.ID]) + "\n")
		case i > f.at:
			body.WriteString(sMuted.Render(field.Label) + "\n")
		default:
			body.WriteString(sAccent.Render("┃") + " " + sBright.Render(field.Label) + "\n")
			if field.Kind == "text" {
				body.WriteString(sAccent.Render("┃") + " " + f.input.View() + "\n")
				break
			}
			items := f.items()
			start := max(0, min(f.cursor-4, len(items)-8))
			for j := start; j < len(items) && j < start+8; j++ {
				mark := ""
				if field.Kind != "choice" {
					mark = "○ "
					if f.picked[j] {
						mark = sGreen.Render("● ")
					}
				}
				if j == f.cursor {
					body.WriteString(sAccent.Render("┃") + " " + sSel.Render("▸ "+mark+items[j]+" ") + "\n")
				} else {
					body.WriteString(sAccent.Render("┃") + "   " + mark + sText.Render(items[j]) + "\n")
				}
			}
			if len(items) > 8 {
				body.WriteString(sAccent.Render("┃") + " " + sMuted.Render(fmt.Sprintf("%d of %d", f.cursor+1, len(items))) + "\n")
			}
			if f.problem != "" {
				body.WriteString(sAmber.Render(f.problem) + "\n")
			}
		}
	}
	return indent2(box(f.title, body.String(), cAmber, width-2))
}

func (f *formState) footer() string {
	if f.at >= len(f.fields) {
		return ""
	}
	switch f.fields[f.at].Kind {
	case "text":
		return keys("enter", "next", "esc", "dismiss")
	case "choice":
		return keys("↑↓", "choose", "enter", "next", "esc", "dismiss")
	case "files":
		return keys("↑↓", "move", "space", "pick", "a", "all", "enter", "next", "esc", "dismiss")
	}
	return keys("↑↓", "move", "space", "pick", "enter", "next", "esc", "dismiss")
}

// readable is an argument for the card: a JSON schema as its fields ("note · string, due · date"),
// anything else compact.
func readable(v any) string {
	if m, ok := v.(map[string]any); ok {
		if props, ok := m["properties"].(map[string]any); ok && len(props) > 0 {
			var fields []string
			for _, name := range sortedKeys(props) {
				kind := ""
				if p, ok := props[name].(map[string]any); ok {
					kind = str(p, "type")
				}
				if kind != "" {
					fields = append(fields, name+" · "+kind)
				} else {
					fields = append(fields, name)
				}
			}
			return strings.Join(fields, ", ")
		}
	}
	return compact(v)
}
