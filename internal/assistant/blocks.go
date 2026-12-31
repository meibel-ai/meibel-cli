package assistant

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

// The Assistant's answers carry fenced blocks the dashboard draws (web-dashboard lib/assistant/blocks.ts):
// ```meibel:choices {...}```, steps, callout, table, code and open. At the terminal each becomes plain
// markdown; a block that can't be read is shown as it came.

var fence = regexp.MustCompile("(?s)```meibel:([a-z]+)[^\n]*\n(.*?)\n?```")

// Choice is one option of a choices block.
type Choice struct {
	Label  string `json:"label"`
	Detail string `json:"detail,omitempty"`
}

// Choices is a question with numbered answers: what the person picks is sent as their reply.
type Choices struct {
	Question string   `json:"question"`
	Options  []Choice `json:"options"`
	Multiple bool     `json:"multiple"`
}

type openBlock struct {
	Page  string `json:"page"`
	Name  string `json:"name"`
	Label string `json:"label"`
}

type codeBlock struct {
	Title   string `json:"title"`
	Samples []struct {
		Language string `json:"language"`
		Code     string `json:"code"`
	} `json:"samples"`
}

// Markdown is the answer with its blocks turned into markdown, and the last choices block, if any, so
// the next reply can be a number.
func Markdown(answer string) (string, *Choices) {
	return markdownOf(answer, false)
}

// AppMarkdown is Markdown for the chat app, which draws a choices block's options as a picker under
// the answer: the answer keeps only the question.
func AppMarkdown(answer string) (string, *Choices) {
	return markdownOf(answer, true)
}

func markdownOf(answer string, picker bool) (string, *Choices) {
	var choices *Choices
	out := fence.ReplaceAllStringFunc(answer, func(block string) string {
		m := fence.FindStringSubmatch(block)
		kind, body := m[1], strings.TrimSpace(m[2])
		md, c, ok := blockMarkdown(kind, body)
		if ok && c != nil && picker {
			md = "**" + c.Question + "**\n"
		}
		if !ok {
			return "```json\n" + body + "\n```"
		}
		if c != nil {
			choices = c
		}
		return md
	})
	return out, choices
}

func blockMarkdown(kind, body string) (string, *Choices, bool) {
	switch kind {
	case "choices":
		var c Choices
		if json.Unmarshal([]byte(body), &c) != nil || c.Question == "" || len(c.Options) < 2 {
			return "", nil, false
		}
		var b strings.Builder
		b.WriteString("**" + c.Question + "**\n\n")
		for i, o := range c.Options {
			line := fmt.Sprintf("%d. %s", i+1, o.Label)
			if o.Detail != "" {
				line += " — " + o.Detail
			}
			b.WriteString(line + "\n")
		}
		if c.Multiple {
			b.WriteString("\n*Answer with numbers, like 1,3, or in your own words.*\n")
		} else {
			b.WriteString("\n*Answer with a number, or in your own words.*\n")
		}
		return b.String(), &c, true
	case "steps":
		var s struct {
			Steps []struct {
				Title string     `json:"title"`
				Text  string     `json:"text"`
				Code  *codeBlock `json:"code"`
				Open  *openBlock `json:"open"`
			} `json:"steps"`
		}
		if json.Unmarshal([]byte(body), &s) != nil || len(s.Steps) == 0 {
			return "", nil, false
		}
		var b strings.Builder
		for i, step := range s.Steps {
			b.WriteString(fmt.Sprintf("%d. **%s**", i+1, step.Title))
			if step.Text != "" {
				b.WriteString(" — " + step.Text)
			}
			b.WriteString("\n")
			if step.Open != nil {
				b.WriteString("   " + openMarkdown(*step.Open) + "\n")
			}
			if step.Code != nil {
				b.WriteString(indent(codeMarkdown(*step.Code), "   ") + "\n")
			}
		}
		return b.String(), nil, true
	case "callout":
		var c struct {
			Tone  string `json:"tone"`
			Title string `json:"title"`
			Text  string `json:"text"`
		}
		if json.Unmarshal([]byte(body), &c) != nil || c.Text == "" {
			return "", nil, false
		}
		lead := map[string]string{"tip": "Tip", "warning": "Warning"}[c.Tone]
		if lead == "" {
			lead = "Note"
		}
		if c.Title != "" {
			lead += ": " + c.Title
		}
		return "> **" + lead + "** — " + c.Text + "\n", nil, true
	case "table":
		var t struct {
			Columns []string `json:"columns"`
			Rows    [][]any  `json:"rows"`
		}
		if json.Unmarshal([]byte(body), &t) != nil || len(t.Columns) == 0 {
			return "", nil, false
		}
		var b strings.Builder
		b.WriteString("| " + strings.Join(t.Columns, " | ") + " |\n|")
		b.WriteString(strings.Repeat(" --- |", len(t.Columns)) + "\n")
		for _, row := range t.Rows {
			cells := make([]string, len(row))
			for i, v := range row {
				if v != nil {
					cells[i] = strings.ReplaceAll(fmt.Sprint(v), "|", "\\|")
				}
			}
			b.WriteString("| " + strings.Join(cells, " | ") + " |\n")
		}
		return b.String(), nil, true
	case "code":
		var c codeBlock
		if json.Unmarshal([]byte(body), &c) != nil || len(c.Samples) == 0 {
			return "", nil, false
		}
		return codeMarkdown(c), nil, true
	case "open":
		var o openBlock
		if json.Unmarshal([]byte(body), &o) != nil || o.Label == "" {
			return "", nil, false
		}
		return openMarkdown(o) + "\n", nil, true
	}
	return "", nil, false
}

// openMarkdown names a dashboard page: the CLI has no page to open, so it says where to look.
func openMarkdown(o openBlock) string {
	where := strings.ReplaceAll(o.Page, "_", " ")
	if o.Name != "" {
		where += " " + o.Name
	}
	return fmt.Sprintf("→ **%s** (in the dashboard: %s)", o.Label, where)
}

// codeMarkdown shows the first sample (curl first when there is one: it runs at a terminal).
func codeMarkdown(c codeBlock) string {
	pick := c.Samples[0]
	for _, s := range c.Samples {
		if s.Language == "curl" || s.Language == "bash" {
			pick = s
			break
		}
	}
	lang := pick.Language
	if lang == "curl" {
		lang = "bash"
	}
	md := "```" + lang + "\n" + strings.TrimRight(pick.Code, "\n") + "\n```"
	if c.Title != "" {
		md = "*" + c.Title + "*\n\n" + md
	}
	return md
}

func indent(s, prefix string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l != "" {
			lines[i] = prefix + l
		}
	}
	return strings.Join(lines, "\n")
}

// Reply turns an answer to a choices block into the reply the dashboard would send: "2" is the second
// option's label, "1,3" two labels joined (when several may be picked). Anything else is sent as typed.
func (c *Choices) Reply(input string) string {
	if c == nil {
		return input
	}
	parts := strings.FieldsFunc(input, func(r rune) bool { return r == ',' || r == ' ' })
	if len(parts) == 0 || (len(parts) > 1 && !c.Multiple) {
		return input
	}
	labels := make([]string, 0, len(parts))
	for _, p := range parts {
		var n int
		if _, err := fmt.Sscanf(p, "%d", &n); err != nil || fmt.Sprint(n) != p || n < 1 || n > len(c.Options) {
			return input
		}
		labels = append(labels, c.Options[n-1].Label)
	}
	return strings.Join(labels, ", ")
}
