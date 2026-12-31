package assistant

import (
	"strings"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
)

// The terminal storyboard's palette (design canvas, frames T1–T11), with darker stand-ins for light
// terminals.
var (
	cText   = lipgloss.AdaptiveColor{Dark: "#C9D1D9", Light: "#24292F"}
	cBright = lipgloss.AdaptiveColor{Dark: "#E6EDF3", Light: "#0D1117"}
	cMuted  = lipgloss.AdaptiveColor{Dark: "#7D8590", Light: "#6E7781"}
	cAccent = lipgloss.AdaptiveColor{Dark: "#7AA2F7", Light: "#3451B2"}
	cCyan   = lipgloss.AdaptiveColor{Dark: "#7DCFFF", Light: "#0B6E99"}
	cGreen  = lipgloss.AdaptiveColor{Dark: "#9ECE6A", Light: "#2F7A1F"}
	cAmber  = lipgloss.AdaptiveColor{Dark: "#E0AF68", Light: "#9A6700"}
	cRed    = lipgloss.AdaptiveColor{Dark: "#F7768E", Light: "#CF222E"}
	cKey    = lipgloss.AdaptiveColor{Dark: "#C0CAF5", Light: "#3B4252"}
	cSelBg  = lipgloss.AdaptiveColor{Dark: "#23304D", Light: "#DDE6FA"}
)

var (
	sText   = lipgloss.NewStyle().Foreground(cText)
	sBright = lipgloss.NewStyle().Foreground(cBright).Bold(true)
	sMuted  = lipgloss.NewStyle().Foreground(cMuted)
	sAccent = lipgloss.NewStyle().Foreground(cAccent)
	sCyan   = lipgloss.NewStyle().Foreground(cCyan)
	sGreen  = lipgloss.NewStyle().Foreground(cGreen)
	sAmber  = lipgloss.NewStyle().Foreground(cAmber)
	sRed    = lipgloss.NewStyle().Foreground(cRed)
	sKey    = lipgloss.NewStyle().Foreground(cKey)
	sSel    = lipgloss.NewStyle().Foreground(cBright).Background(cSelBg)
)

// box draws a rounded box `width` columns wide (borders included) with the title in its top edge:
// ╭─ Title ───╮. Lines longer than the inside are cut.
func box(title, body string, color lipgloss.TerminalColor, width int) string {
	edge := lipgloss.NewStyle().Foreground(color)
	inner := width - 4 // "│ " and " │"
	if inner < 10 {
		inner = 10
	}
	var b strings.Builder
	top := "╭"
	if title != "" {
		top += "─ " + title + " "
	}
	if fill := width - 1 - lipgloss.Width(top); fill > 0 {
		top += strings.Repeat("─", fill)
	}
	b.WriteString(edge.Render(top+"╮") + "\n")
	for _, line := range strings.Split(strings.TrimRight(body, "\n"), "\n") {
		line = cut(line, inner)
		pad := inner - lipgloss.Width(line)
		b.WriteString(edge.Render("│") + " " + line + strings.Repeat(" ", max(pad, 0)) + " " + edge.Render("│") + "\n")
	}
	b.WriteString(edge.Render("╰" + strings.Repeat("─", width-2) + "╯"))
	return b.String()
}

// cut shortens a styled line to n columns.
func cut(line string, n int) string {
	if lipgloss.Width(line) <= n {
		return line
	}
	return lipgloss.NewStyle().MaxWidth(n).Render(line)
}

// options is a horizontal choice row: the selected option on the selection background, the others
// plain, four spaces apart (huh's inline Select in the frames).
func options(labels []string, selected int) string {
	parts := make([]string, len(labels))
	for i, l := range labels {
		if i == selected {
			parts[i] = sSel.Render(" " + l + " ")
		} else {
			parts[i] = " " + sText.Render(l) + " "
		}
	}
	return strings.Join(parts, "  ")
}

// keys is the footer: each key in the key color and what it does in muted, two spaces apart.
func keys(pairs ...string) string {
	var parts []string
	for i := 0; i+1 < len(pairs); i += 2 {
		parts = append(parts, sKey.Render(pairs[i])+" "+sMuted.Render(pairs[i+1]))
	}
	return strings.Join(parts, "  ")
}

// label pads a muted label to n columns, as the cards' label/value rows do.
func label(text string, n int) string {
	return sMuted.Render(text) + strings.Repeat(" ", max(n-lipgloss.Width(text), 1))
}

func pad(text string, n int) string {
	return text + strings.Repeat(" ", max(n-lipgloss.Width(text), 1))
}

// markdown renders an answer (its blocks already turned into markdown) for the terminal.
func markdown(md string, width int, dark bool) string {
	style := "light"
	if dark {
		style = "dark"
	}
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle(style), glamour.WithWordWrap(max(width-4, 20)))
	if err != nil {
		return md
	}
	out, err := r.Render(md)
	if err != nil {
		return md
	}
	return strings.Trim(out, "\n")
}

// indent2 indents every line by two spaces, as the frames indent the Assistant's turn.
func indent2(s string) string {
	return indent(s, "  ")
}
