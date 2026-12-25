package loader

import (
	"context"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	styleTitle = lipgloss.NewStyle().Bold(true)
	styleMuted = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#64748B", Dark: "#7D8590"})
	styleOK    = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#9ECE6A"})
	styleBad   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F7768E"})
	styleKey   = lipgloss.NewStyle().Foreground(lipgloss.AdaptiveColor{Light: "#334155", Dark: "#C0CAF5"})
)

type tickMsg time.Time
type doneMsg struct{ err error }

type viewModel struct {
	engine   *Engine
	title    string
	sentBar  progress.Model
	storeBar progress.Model
	stats    Stats
	cancel   context.CancelFunc
	err      error
	quitting bool
}

// RunWithView runs a load while showing its progress in the terminal. Ctrl+C stops it, and it
// returns context.Canceled; what was not sent goes on the next run.
func RunWithView(ctx context.Context, e *Engine, title string) (Stats, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	m := viewModel{
		engine:   e,
		title:    title,
		sentBar:  progress.New(progress.WithDefaultGradient(), progress.WithWidth(40)),
		storeBar: progress.New(progress.WithSolidFill("#9ECE6A"), progress.WithWidth(40)),
		cancel:   cancel,
	}
	p := tea.NewProgram(m)
	go func() {
		err := e.Run(ctx)
		p.Send(doneMsg{err: err})
	}()
	final, err := p.Run()
	if err != nil {
		cancel()
		return e.Snapshot(), err
	}
	vm := final.(viewModel)
	return e.Snapshot(), vm.err
}

func (m viewModel) Init() tea.Cmd { return tick() }

func tick() tea.Cmd {
	return tea.Tick(200*time.Millisecond, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m viewModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			m.quitting = true
			m.cancel()
		}
		return m, nil
	case tickMsg:
		m.stats = m.engine.Snapshot()
		return m, tick()
	case doneMsg:
		m.stats = m.engine.Snapshot()
		m.err = msg.err // context.Canceled when stopped, so the caller can say so
		return m, tea.Quit
	case tea.WindowSizeMsg:
		w := min(max(msg.Width-50, 20), 50)
		m.sentBar.Width, m.storeBar.Width = w, w
	}
	return m, nil
}

func (m viewModel) View() string {
	s := m.stats
	var b strings.Builder
	found := fmt.Sprintf("← %d files · %s", s.TotalFiles, HumanBytes(s.TotalBytes))
	switch {
	case s.Waiting != "":
		found += " so far · " + s.Waiting + "…"
	case s.Finding:
		found += " so far, still finding files…"
	}
	fmt.Fprintf(&b, "\n  %s %s\n\n", styleTitle.Render(m.title), styleMuted.Render(found))

	sentPct := 0.0
	if s.TotalBytes > 0 {
		sentPct = float64(s.SentBytes) / float64(s.TotalBytes)
	}
	left := ""
	if s.Rate > 0 && s.SentBytes < s.TotalBytes && !s.Finding {
		left = styleMuted.Render("  ~" + (time.Duration(float64(s.TotalBytes-s.SentBytes)/s.Rate) * time.Second).Round(time.Second).String() + " left")
	}
	fmt.Fprintf(&b, "  Sent     %s  %s / %s  %s/s%s\n", m.sentBar.ViewAs(sentPct),
		HumanBytes(s.SentBytes), HumanBytes(s.TotalBytes), HumanBytes(int64(s.Rate)), left)

	storePct := 0.0
	if s.TotalFiles > 0 {
		storePct = float64(s.Stored) / float64(s.TotalFiles)
	}
	fmt.Fprintf(&b, "  Stored   %s  %d / %d files\n", m.storeBar.ViewAs(storePct), s.Stored, s.TotalFiles)

	if len(s.Recent) > 0 {
		b.WriteString("\n" + styleMuted.Render("  Latest") + "\n")
		for _, r := range s.Recent {
			fmt.Fprintf(&b, "  %s %s\n", styleOK.Render("✓"), r)
		}
	}
	if s.Failed > 0 {
		fmt.Fprintf(&b, "\n  %s\n", styleBad.Render(fmt.Sprintf("✗ %d failed", s.Failed)))
		from := max(0, len(s.Failures)-3)
		for _, f := range s.Failures[from:] {
			fmt.Fprintf(&b, "    %s %s  %s\n", styleBad.Render("•"), f.Rel, styleMuted.Render(truncate(f.Reason, 90)))
		}
	}
	if s.SentBytes >= s.TotalBytes && s.TotalFiles > 0 && !s.Done && !s.Finding {
		b.WriteString("\n" + styleMuted.Render("  All sent. Waiting for Meibel to confirm each file is stored…") + "\n")
	}
	if m.quitting {
		b.WriteString("\n" + styleMuted.Render("  Stopping. Files not yet sent go on the next run.") + "\n")
	} else {
		fmt.Fprintf(&b, "\n  %s %s\n", styleKey.Render("ctrl+c"), styleMuted.Render("pause (the next run resumes)"))
	}
	return b.String()
}

// RunPlain runs a load printing a progress line every few seconds, for logs and pipes.
func RunPlain(ctx context.Context, e *Engine, w io.Writer, every time.Duration) (Stats, error) {
	done := make(chan error, 1)
	go func() { done <- e.Run(ctx) }()
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case err := <-done:
			s := e.Snapshot()
			plainLine(w, s)
			return s, err
		case <-t.C:
			plainLine(w, e.Snapshot())
		}
	}
}

func plainLine(w io.Writer, s Stats) {
	finding := ""
	switch {
	case s.Waiting != "":
		finding = " · " + s.Waiting
	case s.Finding:
		finding = " · still finding files"
	}
	fmt.Fprintf(w, "sent %s / %s (%d / %d files) · stored %d · failed %d · %s/s%s\n",
		HumanBytes(s.SentBytes), HumanBytes(s.TotalBytes), s.SentFiles, s.TotalFiles, s.Stored, s.Failed, HumanBytes(int64(s.Rate)), finding)
}
