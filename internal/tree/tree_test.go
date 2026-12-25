package tree

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestLookupResolvesNamesAndPassesIDs(t *testing.T) {
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("Meibel-API-Key") != "key" || r.URL.Query().Get("page_size") != "1000" {
			http.Error(w, `{"detail":"bad request"}`, 400)
			return
		}
		w.Write([]byte(`{"datasources":[{"id":"ds_1","name":"Contracts"},{"id":"ds_2","name":"Twins"},{"id":"ds_3","name":"twins"}],"next_cursor":null}`))
	}))
	defer srv.Close()
	Configure(srv.URL+"/v2/", map[string]string{"Meibel-API-Key": "key"})
	l := &Lookup{Noun: "data source", Path: "/datasources", Query: map[string]string{"page_size": "1000"},
		ID: "id", NameFields: []string{"name"}, IDPattern: "^ds_", List: "meibel datasources list"}
	ctx := context.Background()

	if id, err := l.Resolve(ctx, "ds_9"); id != "ds_9" || err != nil || calls != 0 {
		t.Fatalf("an id: %q %v after %d calls", id, err, calls)
	}
	if id, err := l.Resolve(ctx, "contracts"); id != "ds_1" || err != nil {
		t.Fatalf("a name: %q %v", id, err)
	}
	if _, err := l.Resolve(ctx, "Nope"); err == nil || !strings.Contains(err.Error(), "`meibel datasources list` lists them") {
		t.Fatalf("no match: %v", err)
	}
	if _, err := l.Resolve(ctx, "TWINS"); err == nil || !strings.Contains(err.Error(), "ds_2, ds_3") {
		t.Fatalf("two matches: %v", err)
	}
	if names, _ := l.Names(ctx); strings.Join(names, ",") != "Contracts,Twins,twins" {
		t.Fatalf("names: %v", names)
	}
}

func TestWrapReordersArgumentsAndSharesFlags(t *testing.T) {
	var got []string
	var verbose bool
	target := &cobra.Command{
		Use:  "get <file-id> <datasource-id>",
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			got = args
			verbose, _ = cmd.Flags().GetBool("verbose")
			return nil
		},
	}
	target.Flags().Bool("verbose", false, "")
	root := &cobra.Command{Use: "meibel"}
	ds := &cobra.Command{Use: "datasources"}
	root.AddCommand(ds)
	ds.AddCommand(Wrap(target, Spec{Use: "file DATASOURCE FILE", Args: []Arg{{Target: 1}, {Target: 0}}}))
	Alias(root, []string{"datasources", "data-elements", "get"}, target, "meibel datasources file")

	root.SetArgs([]string{"datasources", "file", "ds_1", "f_1", "--verbose"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "f_1,ds_1" || !verbose {
		t.Fatalf("args %v verbose %v", got, verbose)
	}

	root.SetArgs([]string{"datasources", "file", "ds_1"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "needs FILE") {
		t.Fatalf("missing argument: %v", err)
	}

	// The previous name runs the same command with its own argument order, and is hidden.
	root.SetArgs([]string{"datasources", "data-elements", "get", "f_2", "ds_2"})
	if err := root.Execute(); err != nil || strings.Join(got, ",") != "f_2,ds_2" {
		t.Fatalf("alias: %v %v", got, err)
	}
	for _, c := range ds.Commands() {
		if c.Name() == "data-elements" && c.IsAvailableCommand() {
			t.Error("the previous group shows in help")
		}
	}
}

func TestBodyFlagsFillTheRequestBody(t *testing.T) {
	// A fresh tree per run: pflag remembers which flags a previous Execute set.
	build := func(data *string) *cobra.Command {
		target := &cobra.Command{
			Use:  "create <agent-id>",
			Args: cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error { return nil },
		}
		target.Flags().StringVarP(data, "data", "d", "", "JSON data for the request body")
		root := &cobra.Command{Use: "meibel"}
		root.AddCommand(Wrap(target, Spec{
			Use:  "create AGENT",
			Args: []Arg{{Target: 0}},
			Body: []BodyFlag{
				{Name: "deployment", Field: "deployment", Kind: "string"},
				{Name: "max-iterations", Field: "max_iterations", Kind: "int"},
				{Name: "policy-ids", Field: "policy_ids", Kind: "strings"},
			},
		}))
		return root
	}

	var data string
	root := build(&data)
	root.SetArgs([]string{"create", "a_1", "--deployment", "prod", "--max-iterations", "5", "--policy-ids", "p1,p2", "-d", `{"prompt":"hi","deployment":"old"}`})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(data), &got); err != nil {
		t.Fatalf("%q: %v", data, err)
	}
	if got["deployment"] != "prod" || got["max_iterations"] != float64(5) || got["prompt"] != "hi" || len(got["policy_ids"].([]any)) != 2 {
		t.Fatalf("body %v", got)
	}

	var untouched string
	root = build(&untouched)
	root.SetArgs([]string{"create", "a_1"})
	if err := root.Execute(); err != nil || untouched != "" {
		t.Fatalf("no body flags set --data to %q (%v)", untouched, err)
	}
}

func TestAGroupRefusesAnUnknownCommand(t *testing.T) {
	root := &cobra.Command{Use: "meibel"}
	ds := &cobra.Command{Use: "datasources", RunE: UnknownSubcommand}
	ds.AddCommand(&cobra.Command{Use: "show", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(ds)
	root.SetArgs([]string{"datasources", "shwo", "x"})
	err := root.Execute()
	if err == nil || !strings.Contains(err.Error(), `unknown command "shwo" for "meibel datasources"`) || !strings.Contains(err.Error(), "Did you mean show?") {
		t.Fatalf("%v", err)
	}
}
