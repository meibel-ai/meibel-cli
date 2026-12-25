package tree

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/meibel-ai/meibel-cli/internal/output"
)

var (
	helpHeading = lipgloss.NewStyle().Bold(true).Foreground(output.ColorPrimary)
	helpName    = lipgloss.NewStyle().Foreground(output.ColorText).Bold(true)
	helpMuted   = lipgloss.NewStyle().Foreground(output.ColorSubtle)
	helpCode    = lipgloss.NewStyle().Foreground(output.ColorSecondary)
)

// InstallHelp gives root and every command under it the CLI's help layout: what the command
// does, how to call it, its commands by group, examples, and flags.
func InstallHelp(root *cobra.Command) {
	root.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		renderHelp(cmd.OutOrStdout(), cmd)
	})
	root.SetUsageFunc(func(cmd *cobra.Command) error {
		renderUsage(cmd.OutOrStderr(), cmd)
		return nil
	})
}

func renderHelp(w io.Writer, cmd *cobra.Command) {
	width := min(output.TerminalWidth(), 100)
	var b strings.Builder
	about := cmd.Long
	if about == "" {
		about = cmd.Short
	}
	if about != "" {
		b.WriteString(indentAfterFirst(lipgloss.NewStyle().Width(width).Render(code(strings.TrimSpace(about))), 0) + "\n\n")
	}
	writeUsage(&b, cmd)
	writeCommands(&b, cmd, width)
	if cmd.Example != "" {
		b.WriteString(helpHeading.Render("Examples") + "\n")
		for _, line := range strings.Split(strings.Trim(cmd.Example, "\n"), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "#") {
				b.WriteString("  " + helpMuted.Render(line) + "\n")
			} else if line != "" {
				b.WriteString("  " + helpCode.Render(line) + "\n")
			}
		}
		b.WriteString("\n")
	}
	if len(cmd.Aliases) > 0 {
		b.WriteString(helpHeading.Render("Also") + "  " + helpMuted.Render(strings.Join(cmd.Aliases, ", ")) + "\n\n")
	}
	writeFlags(&b, "Flags", cmd.LocalFlags(), width)
	writeFlags(&b, "Global flags", cmd.InheritedFlags(), width)
	if cmd.HasAvailableSubCommands() {
		b.WriteString(helpMuted.Render(fmt.Sprintf("Run `%s <command> --help` for more about a command.", cmd.CommandPath())) + "\n")
	}
	fmt.Fprint(w, b.String())
}

// renderUsage is what a command prints after a wrong call: how to call it, and where help is.
func renderUsage(w io.Writer, cmd *cobra.Command) {
	var b strings.Builder
	writeUsage(&b, cmd)
	b.WriteString(helpMuted.Render(fmt.Sprintf("Run `%s --help` for more.", cmd.CommandPath())) + "\n")
	fmt.Fprint(w, b.String())
}

func writeUsage(b *strings.Builder, cmd *cobra.Command) {
	b.WriteString(helpHeading.Render("Usage") + "\n")
	if cmd.Runnable() && !cmd.HasAvailableSubCommands() {
		b.WriteString("  " + helpCode.Render(cmd.UseLine()) + "\n")
	}
	if cmd.HasAvailableSubCommands() {
		b.WriteString("  " + helpCode.Render(cmd.CommandPath()+" <command>") + "\n")
	}
	b.WriteString("\n")
}

func writeCommands(b *strings.Builder, cmd *cobra.Command, width int) {
	var cmds []*cobra.Command
	nameWidth := 0
	for _, c := range cmd.Commands() {
		if c.IsAvailableCommand() {
			cmds = append(cmds, c)
			nameWidth = max(nameWidth, lipgloss.Width(c.Name()))
		}
	}
	if len(cmds) == 0 {
		return
	}
	line := func(c *cobra.Command) string {
		name := helpName.Render(c.Name()) + strings.Repeat(" ", nameWidth-lipgloss.Width(c.Name()))
		short := lipgloss.NewStyle().Width(max(20, width-nameWidth-6)).Render(code(c.Short))
		return "  " + name + "    " + indentAfterFirst(short, nameWidth+6) + "\n"
	}
	// Grouped first, in the order the groups were added; then the rest.
	done := map[*cobra.Command]bool{}
	for _, g := range cmd.Groups() {
		var lines []string
		for _, c := range cmds {
			if c.GroupID == g.ID {
				lines = append(lines, line(c))
				done[c] = true
			}
		}
		if len(lines) > 0 {
			b.WriteString(helpHeading.Render(g.Title) + "\n" + strings.Join(lines, "") + "\n")
		}
	}
	var rest []string
	for _, c := range cmds {
		if !done[c] {
			rest = append(rest, line(c))
		}
	}
	if len(rest) > 0 {
		title := "Commands"
		if len(cmd.Groups()) > 0 {
			title = "More"
		}
		b.WriteString(helpHeading.Render(title) + "\n" + strings.Join(rest, "") + "\n")
	}
}

func writeFlags(b *strings.Builder, title string, flags *pflag.FlagSet, width int) {
	type row struct{ name, usage string }
	var rows []row
	nameWidth := 0
	flags.VisitAll(func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		name := "--" + f.Name
		if f.Shorthand != "" {
			name = "-" + f.Shorthand + ", " + name
		} else {
			name = "    " + name
		}
		if t := valueType(f); t != "" {
			name += " " + t
		}
		usage := code(f.Usage)
		if f.DefValue != "" && f.DefValue != "false" && f.DefValue != "[]" && f.DefValue != "0" {
			usage += helpMuted.Render(fmt.Sprintf(" (default %s)", f.DefValue))
		}
		rows = append(rows, row{name, usage})
		nameWidth = max(nameWidth, len(name))
	})
	if len(rows) == 0 {
		return
	}
	b.WriteString(helpHeading.Render(title) + "\n")
	for _, r := range rows {
		usage := lipgloss.NewStyle().Width(max(20, width-nameWidth-6)).Render(r.usage)
		b.WriteString("  " + helpName.Render(r.name) + strings.Repeat(" ", nameWidth-len(r.name)) + "    " + indentAfterFirst(usage, nameWidth+6) + "\n")
	}
	b.WriteString("\n")
}

// valueType is how a flag's value is shown: nothing for a switch, else its type in plain words.
// (pflag.UnquoteUsage would take the first `quoted` word of the usage text instead.)
func valueType(f *pflag.Flag) string {
	switch t := f.Value.Type(); t {
	case "bool":
		return ""
	case "stringSlice", "stringArray":
		return "strings"
	case "intSlice", "int64Slice":
		return "ints"
	case "float64", "float32":
		return "number"
	case "int", "int32", "int64":
		return "int"
	default:
		return t
	}
}

// code shows `quoted` words in the code style, without the backticks.
func code(s string) string {
	parts := strings.Split(s, "`")
	if len(parts) < 3 {
		return s
	}
	for i := 1; i < len(parts); i += 2 {
		if i < len(parts)-1 {
			parts[i] = helpCode.Render(parts[i])
		} else {
			parts[i] = "`" + parts[i] // unpaired
		}
	}
	return strings.Join(parts, "")
}

// indentAfterFirst indents every line of a wrapped block but the first by n spaces, so it lines
// up in a column, and drops the padding lipgloss adds to the ends of lines.
func indentAfterFirst(s string, n int) string {
	lines := strings.Split(strings.TrimRight(s, "\n"), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	return strings.Join(lines, "\n"+strings.Repeat(" ", n))
}
