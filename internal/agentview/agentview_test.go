package agentview

import (
	"context"
	"encoding/json"
	"testing"
)

func TestPartialStringReadsAsFarAsTheJSONGoes(t *testing.T) {
	for in, want := range map[string]string{
		`{"artifacts":[],"message":"Hello\nwor`: "Hello\nwor",
		`{"message":"a \"quote\" and é done"}`:  `a "quote" and é done`,
		`{"message":"cut \`:                     "cut ",
		`{"message":"cut \u00`:                  "cut ",
		`{"artifacts":[{"message`:               "",
		`{"other":"x"}`:                         "",
	} {
		if got := partialString(in, "message"); got != want {
			t.Errorf("partialString(%q) = %q, want %q", in, got, want)
		}
	}
}

// Events as the run stream sends them (recorded from dev, shortened).
const run = `[
 {"signal_id":"e9e5"},
 {"type":"status","content":"Processing your question..."},
 {"type":"tool_call","tool_id":"t1","tool_name":"tag_query_ds_iszYHI8c4rd1gT94","arguments":{"natural_language_query":"Top girl names in 2010"}},
 {"type":"tool_result","tool_id":"t1","tool_name":"tag_query_ds_iszYHI8c4rd1gT94","result":{"output":"..."}},
 {"type":"partial_delta_json","content":"{\"artifacts\":[],\"mess"},
 {"type":"partial_delta_json","content":"age\":\"Isabella, Sophia"},
 {"output":{"ref":"o1"},"citation":{"n":1}},
 {"type":"completion","data":{"message":"raw","clean_message":"Isabella, Sophia and Emma.","success":true,
   "sources":[{"source_id":1,"title":"Query Results from names","datasource_id":"ds_1","page_number":null}],"citations":[]}}
]`

func events(t *testing.T) chan any {
	var evs []any
	if err := json.Unmarshal([]byte(run), &evs); err != nil {
		t.Fatal(err)
	}
	ch := make(chan any, len(evs))
	for _, e := range evs {
		ch <- e
	}
	close(ch)
	return ch
}

func TestStateFollowsARun(t *testing.T) {
	var s state
	ch := events(t)
	for ev := range ch {
		if s.apply(ev) {
			break
		}
		if s.text == "Isabella, Sophia" && (len(s.tools) != 1 || s.tools[0].name != "tag_query" || !s.tools[0].done) {
			t.Fatalf("tools %+v", s.tools)
		}
	}
	if s.status != "Processing your question..." || s.text != "Isabella, Sophia" {
		t.Errorf("status %q text %q", s.status, s.text)
	}
	if s.result == nil || s.result.Answer != "Isabella, Sophia and Emma." || len(s.result.Sources) != 1 || !s.result.Success {
		t.Fatalf("result %+v", s.result)
	}
}

func TestCollectReturnsTheAnswerOrSaysThereWasNone(t *testing.T) {
	errs := make(chan error)
	close(errs) // a closed error channel must not stop it
	r, err := Collect(context.Background(), events(t), errs)
	if err != nil || r.Answer != "Isabella, Sophia and Emma." {
		t.Fatalf("%+v %v", r, err)
	}
	empty := make(chan any)
	close(empty)
	if _, err := Collect(context.Background(), empty, nil); err != ErrNoAnswer {
		t.Fatalf("no completion: %v", err)
	}
}
