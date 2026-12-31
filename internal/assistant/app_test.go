package assistant

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

// A chat with a turn under way, as the stream would leave it, without a network.
func appWithTurn() *App {
	a := NewApp(&API{BaseURL: "http://unused"}, "s1", "Acme / Contracts", "dev", true, false)
	a.Update(tea.WindowSizeMsg{Width: 140, Height: 40})
	a.turn = &liveTurn{status: "Thinking"}
	return a
}

func view(a *App) string { return ansi.Strip(a.View()) }

func key(a *App, k string) tea.Cmd {
	var msg tea.KeyMsg
	switch k {
	case "right":
		msg = tea.KeyMsg{Type: tea.KeyRight}
	case "enter":
		msg = tea.KeyMsg{Type: tea.KeyEnter}
	case "down":
		msg = tea.KeyMsg{Type: tea.KeyDown}
	default:
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
	}
	_, cmd := a.Update(msg)
	return cmd
}

func TestAnApprovalBecomesTheNeedsYourOKCardAndItsDecisionMarksTheStep(t *testing.T) {
	a := appWithTurn()
	a.event(map[string]any{"type": "tool_call", "tool_id": "t1", "tool_name": "meibel_builder__save_schema",
		"arguments": map[string]any{"display_name": "Probe"}})
	a.event(map[string]any{"type": "tool_approval_request", "data": map[string]any{
		"tool_call_id": "t1", "tool_name": "save_schema", "message": "Allow the agent to save an artifact schema?",
		"arguments": map[string]any{"display_name": "Probe", "schema_def": map[string]any{
			"properties": map[string]any{"note": map[string]any{"type": "string"}}}}}})
	v := view(a)
	for _, want := range []string{"Needs your OK", "Allow the agent to save an artifact schema?", "note · string", "Approve", "Decline"} {
		if !strings.Contains(v, want) {
			t.Fatalf("missing %q in:\n%s", want, v)
		}
	}
	key(a, "right")
	key(a, "right")
	if cmd := key(a, "enter"); cmd == nil {
		t.Fatal("no answer sent")
	}
	if a.card != nil || a.turn.tools[0].decided != "declined" {
		t.Fatalf("card=%v decided=%q", a.card, a.turn.tools[0].decided)
	}
}

func TestAPlanBecomesThePlanCard(t *testing.T) {
	a := appWithTurn()
	a.event(map[string]any{"type": "tool_approval_request", "data": map[string]any{
		"tool_call_id": "p1", "tool_name": "propose_plan", "arguments": map[string]any{
			"summary":    "You want one record per drug label.",
			"evidence":   "10 of 1,998 labels",
			"datasource": map[string]any{"name": "Drug labels", "integration": "SamplesSite"},
			"table": map[string]any{"name": "Label basics", "columns": []any{
				map[string]any{"name": "active_ingredients", "type": "list", "description": "Each ingredient"},
				map[string]any{"name": "drug_name", "type": "text", "description": "The product's name"},
			}},
		}}})
	v := view(a)
	for _, want := range []string{"Here's what I'll build", "1  Data source", "Drug labels", "2  Table", "Label basics · 2 fields",
		"active_ingredients  list", "Based on 10 of 1,998 labels", "Build it?", "Change it"} {
		if !strings.Contains(v, want) {
			t.Fatalf("missing %q in:\n%s", want, v)
		}
	}
	key(a, "e")
	if !a.card.changing {
		t.Fatal("e should open the change field")
	}
}

func TestChoicesArePickedWithTheArrowKeys(t *testing.T) {
	a := appWithTurn()
	a.complete(map[string]any{"message": "Where are they?\n\n```meibel:choices\n" +
		`{"question":"Where are the invoices?","options":[{"label":"Attach here"},{"label":"SharePoint"}]}` + "\n```"})
	if a.choices == nil {
		t.Fatal("no picker")
	}
	key(a, "down")
	if got := a.choices.reply(); got != "SharePoint" {
		t.Fatalf("reply %q", got)
	}
}

func TestTheAnswerKeepsOnlyTheQuestionWhenThePickerShowsTheOptions(t *testing.T) {
	md, _ := AppMarkdown("```meibel:choices\n" + `{"question":"Which?","options":[{"label":"A"},{"label":"B"}]}` + "\n```")
	if strings.Contains(md, "1. A") || !strings.Contains(md, "**Which?**") {
		t.Fatalf("%q", md)
	}
}

func TestAMessageTypedWhileItWorksIsQueued(t *testing.T) {
	a := appWithTurn()
	a.composer.SetValue("also add the due date")
	key(a, "enter")
	if len(a.queue) != 1 || a.queue[0] != "also add the due date" {
		t.Fatalf("queue %v", a.queue)
	}
}
