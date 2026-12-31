package assistant

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestReadEventsKeepsTheirTypeAndData(t *testing.T) {
	stream := "event: connected\ndata: {\"signal_id\": \"s1\"}\n\n" +
		"event: keepalive\ndata: {}\n\n" +
		"event: tool_approval_request\ndata: {\"type\": \"tool_approval_request\", \"data\": {\"tool_call_id\": \"t1\"}}\n\n"
	out := make(chan map[string]any, 10)
	if err := readEvents(strings.NewReader(stream), out); err != nil {
		t.Fatal(err)
	}
	close(out)
	var types []string
	for e := range out {
		types = append(types, str(e, "type"))
	}
	if strings.Join(types, ",") != "connected,keepalive,tool_approval_request" {
		t.Fatalf("types = %v", types)
	}
}

func TestBlocksBecomeMarkdownAndChoicesAreAnsweredByNumber(t *testing.T) {
	answer := "Which outcome?\n\n```meibel:choices\n" +
		`{"question":"What should Meibel do?","options":[{"label":"Ask"},{"label":"Extract","detail":"Same fields"}]}` +
		"\n```\n\n```meibel:open\n{\"page\":\"api_keys\",\"label\":\"Create API key\"}\n```"
	md, choices := Markdown(answer)
	for _, want := range []string{"**What should Meibel do?**", "1. Ask", "2. Extract — Same fields", "→ **Create API key** (in the dashboard: api keys)"} {
		if !strings.Contains(md, want) {
			t.Errorf("missing %q in:\n%s", want, md)
		}
	}
	if choices == nil {
		t.Fatal("no choices")
	}
	if got := choices.Reply("2"); got != "Extract" {
		t.Errorf(`Reply("2") = %q`, got)
	}
	if got := choices.Reply("1,2"); got != "1,2" {
		t.Errorf("one choice only: %q", got)
	}
	if got := choices.Reply("both please"); got != "both please" {
		t.Errorf("free text: %q", got)
	}
	choices.Multiple = true
	if got := choices.Reply("1,2"); got != "Ask, Extract" {
		t.Errorf("several: %q", got)
	}
}

func TestAnUnreadableBlockIsShownAsItCame(t *testing.T) {
	md, _ := Markdown("```meibel:choices\n{not json\n```")
	if !strings.Contains(md, "{not json") {
		t.Fatal(md)
	}
}

func TestATurnAsksAboutAnApprovalAndSendsTheAnswer(t *testing.T) {
	var answered map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/run/stream"):
			if r.Header.Get("Meibel-API-Key") != "k" {
				t.Errorf("no key")
			}
			w.Header().Set("Content-Type", "text/event-stream")
			io.WriteString(w, "event: tool_approval_request\ndata: "+
				`{"type":"tool_approval_request","data":{"tool_call_id":"t1","tool_name":"save_schema","arguments":{"display_name":"probe"},"message":"Allow the agent to save an artifact schema?"}}`+"\n\n")
			io.WriteString(w, "event: completion\ndata: "+`{"type":"completion","data":{"message":"Saved.","success":true}}`+"\n\n")
		case r.URL.Path == "/sessions/s1/approvals/t1":
			json.NewDecoder(r.Body).Decode(&answered)
			io.WriteString(w, `{"tool_call_id":"t1","decision":"approve","duplicate":false}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	var out bytes.Buffer
	chat := &Chat{
		API:     &API{BaseURL: server.URL, Headers: map[string]string{"Meibel-API-Key": "k"}},
		Session: "s1",
		In:      bufio.NewReader(strings.NewReader("y\n")),
		Out:     &out,
		Log:     io.Discard,
		Ask:     true,
	}
	if err := chat.Turn(context.Background(), "make a schema"); err != nil {
		t.Fatal(err)
	}
	if answered["decision"] != "approve" {
		t.Fatalf("answered %v", answered)
	}
	if !strings.Contains(out.String(), "Allow the agent to save an artifact schema?") || !strings.Contains(out.String(), "Saved.") {
		t.Fatalf("out:\n%s", out.String())
	}
}

func TestAFormIsFilledInAndItsAnswersApproveIt(t *testing.T) {
	form := map[string]any{
		"title": "Which files?",
		"fields": []any{
			map[string]any{"id": "name", "label": "Table name", "kind": "text", "required": true, "default": "Quotes"},
			map[string]any{"id": "kind", "label": "Kind", "kind": "choice", "required": true,
				"options": []any{map[string]any{"value": "a", "label": "A"}, map[string]any{"value": "b", "label": "B"}}},
			map[string]any{"id": "files", "label": "Files", "kind": "files", "required": false,
				"files": []any{map[string]any{"id": "f1", "name": "one.pdf"}, map[string]any{"id": "f2", "name": "two.pdf"}}},
		},
	}
	chat := &Chat{In: bufio.NewReader(strings.NewReader("\n3\n2\nall\n")), Out: io.Discard, Log: io.Discard}
	d, err := chat.askForm(form)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(d)
	want := `{"decision":"approve","answers":{"files":["f1","f2"],"kind":"b","name":"Quotes"}}`
	if string(got) != want {
		t.Fatalf("got %s", got)
	}
}

func TestAPlanCanBeChangedInWords(t *testing.T) {
	chat := &Chat{In: bufio.NewReader(strings.NewReader("add a column for the due date\n")), Out: io.Discard, Log: io.Discard}
	d, err := chat.askPlan(map[string]any{"summary": "You want one row per invoice"})
	if err != nil {
		t.Fatal(err)
	}
	if d.Decision != "deny" || d.Reason != "add a column for the due date" {
		t.Fatalf("%+v", d)
	}
}

func TestRefusalsKeepTheirCode(t *testing.T) {
	err := apiError(403, []byte(`{"detail":{"code":"agent_platform_v2_not_enabled","message":"not enabled"}}`))
	apiErr, ok := err.(*APIError)
	if !ok || apiErr.Code != NotEnabled || apiErr.Message != "not enabled" {
		t.Fatalf("%#v", err)
	}
	if apiError(404, []byte(`{"detail":"Session not found."}`)).Error() != "Session not found." {
		t.Fatal("text detail")
	}
}

func TestAReopenedChatAsksTheApprovalLeftWaitingAndShowsTheAnswer(t *testing.T) {
	PollInterval = time.Millisecond
	answered := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/sessions/s1/turns/latest":
			if !answered {
				io.WriteString(w, `{"signal_id":"sig","status":"input_required","pending_approvals":[`+
					`{"tool_call_id":"t1","tool_name":"save_schema","arguments":{"display_name":"Probe"},"message":"Allow?"}]}`)
				return
			}
			io.WriteString(w, `{"signal_id":"sig","status":"completed","completion":{"assistant_response":"Saved.",`+
				`"response":{"message":"Saved.","success":true}}}`)
		case r.URL.Path == "/sessions/s1/approvals/t1":
			answered = true
			io.WriteString(w, `{"tool_call_id":"t1","decision":"approve","duplicate":false}`)
		default:
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
	}))
	defer server.Close()

	var out bytes.Buffer
	chat := &Chat{API: &API{BaseURL: server.URL}, Session: "s1", In: bufio.NewReader(strings.NewReader("y\n")),
		Out: &out, Log: io.Discard, Ask: true}
	if err := chat.PickUp(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !answered || !strings.Contains(out.String(), "Allow?") || !strings.Contains(out.String(), "Saved.") {
		t.Fatalf("answered=%v out:\n%s", answered, out.String())
	}
}

func TestAReopenedChatWithNothingGoingOnNeedsNothing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/sessions/new/turns/latest" {
			w.WriteHeader(http.StatusNotFound)
			io.WriteString(w, `{"detail":"no message yet"}`)
			return
		}
		io.WriteString(w, `{"signal_id":"sig","status":"completed","completion":{"assistant_response":"Old."}}`)
	}))
	defer server.Close()
	for _, session := range []string{"new", "done"} {
		var out bytes.Buffer
		chat := &Chat{API: &API{BaseURL: server.URL}, Session: session, In: bufio.NewReader(strings.NewReader("")),
			Out: &out, Log: io.Discard, Ask: true}
		if err := chat.PickUp(context.Background()); err != nil || out.Len() != 0 {
			t.Fatalf("%s: err=%v out=%q", session, err, out.String())
		}
	}
}
