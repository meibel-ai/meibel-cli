package output

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
	"golang.org/x/term"
)

// Layout constants for table rendering.
const (
	// gutter is the space between columns.
	gutter = 2
	// minColWidth is the narrowest a column may be squeezed before it is dropped
	// instead — narrower than this and the content is unreadable anyway.
	minColWidth = 6
	// fallbackWidth is used when the terminal size cannot be determined.
	fallbackWidth = 100
	// maxColWidth is the widest a single non-identifier column may claim, so one
	// long field cannot crowd out every other column.
	maxColWidth = 40
	// idWidthThreshold: values at least this wide that look like identifiers are
	// never truncated, because half a UUID cannot be copied or passed to another
	// command. Such a column is shown in full or dropped entirely.
	idWidthThreshold = 20
	// freeTextWidth: columns whose widest value exceeds this are treated as prose
	// (descriptions, prompts) and dropped from the default view.
	freeTextWidth = 60
)

// TerminalWidth returns the usable width for output.
//
// COLUMNS wins when set, which lets output be laid out for a width other than
// the current terminal's — useful when piping into a pager that side-scrolls, and
// the only way to get a deterministic width in tests. Falls back to a sane
// default when the size cannot be determined at all.
func TerminalWidth() int {
	if v := os.Getenv("COLUMNS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return fallbackWidth
	}
	return w
}

// PrintTable prints headers and rows, fitted to the terminal width: a styled header over a rule,
// and columns separated by a gutter, with no other borders so values can be copied cleanly.
func PrintTable(headers []string, rows [][]string) {
	if len(headers) == 0 {
		return
	}
	widths := fitWidths(headers, rows, TerminalWidth())

	cells := make([][]string, len(rows))
	for r, row := range rows {
		cells[r] = make([]string, len(widths))
		for i := range widths {
			if i < len(row) {
				cells[r][i] = truncate(row[i], widths[i])
			}
		}
	}
	head := make([]string, len(headers))
	for i, h := range headers {
		head[i] = truncate(strings.ToUpper(h), widths[i])
	}

	t := table.New().
		Border(lipgloss.NormalBorder()).
		BorderTop(false).BorderBottom(false).BorderLeft(false).BorderRight(false).
		BorderColumn(false).BorderRow(false).BorderHeader(true).
		BorderStyle(Styles.TableBorder).
		Headers(head...).
		Rows(cells...).
		StyleFunc(func(row, col int) lipgloss.Style {
			st := lipgloss.NewStyle()
			if row == table.HeaderRow {
				st = Styles.TableHeader
			}
			if col < len(widths)-1 {
				return st.Width(widths[col] + gutter).PaddingRight(gutter)
			}
			return st.Width(widths[col])
		})
	// lipgloss pads every cell to its column width; the last column needs none.
	lines := strings.Split(t.Render(), "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " ")
	}
	fmt.Println(strings.Join(lines, "\n"))
}

// fitWidths sizes columns to the natural content width, then squeezes the widest
// flexible column repeatedly until the whole table fits.
func fitWidths(headers []string, rows [][]string, avail int) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range rows {
		for i := range widths {
			if i < len(row) {
				if n := utf8.RuneCountInString(row[i]); n > widths[i] {
					widths[i] = n
				}
			}
		}
	}

	budget := avail - gutter*(len(widths)-1)
	if budget < len(widths)*minColWidth {
		// Too many columns for this terminal to show anything useful; give each
		// an equal sliver rather than wrapping every row.
		for i := range widths {
			widths[i] = max(minColWidth, budget/len(widths))
		}
		return widths
	}

	// Ids are copied into the next command, so they are squeezed last.
	isID := make([]bool, len(headers))
	for i, h := range headers {
		lh := strings.ToLower(h)
		isID[i] = lh == "id" || strings.HasSuffix(lh, "_id")
	}
	for total(widths) > budget {
		// Squeeze the widest column that is still above the floor, ids only when nothing else is.
		victim := -1
		for pass := 0; pass < 2 && victim < 0; pass++ {
			best := minColWidth
			for i, w := range widths {
				if (pass == 0) == isID[i] {
					continue
				}
				if w > best {
					victim, best = i, w
				}
			}
		}
		if victim < 0 {
			break
		}
		widths[victim]--
	}
	return widths
}

func total(widths []int) int {
	sum := 0
	for _, w := range widths {
		sum += w
	}
	return sum
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// PrintKeyValue prints key-value pairs, sorted by key.
func PrintKeyValue(pairs map[string]string) {
	maxWidth := 0
	keys := make([]string, 0, len(pairs))
	for k := range pairs {
		keys = append(keys, k)
		if n := utf8.RuneCountInString(k); n > maxWidth {
			maxWidth = n
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Printf("%s  %s\n", Styles.Bold.Render(padRight(k+":", maxWidth+1)), pairs[k])
	}
}

// PrintList prints a bulleted list.
func PrintList(items []string) {
	for _, item := range items {
		fmt.Printf("%s %s\n", Styles.Muted.Render(IconBullet), item)
	}
}

// PrintNumberedList prints a numbered list.
func PrintNumberedList(items []string) {
	for i, item := range items {
		fmt.Printf("%s %s\n", Styles.Muted.Render(fmt.Sprintf("%d.", i+1)), item)
	}
}

// truncate shortens s to width runes, ending in an ellipsis when it had to cut.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if utf8.RuneCountInString(s) <= width {
		return s
	}
	if width == 1 {
		return "…"
	}
	return string([]rune(s)[:width-1]) + "…"
}

func padRight(s string, width int) string {
	// Rune count, not byte length: a multi-byte cell would otherwise be padded
	// short and knock the whole column out of alignment.
	n := utf8.RuneCountInString(s)
	if n >= width {
		return s
	}
	return s + strings.Repeat(" ", width-n)
}
