package tree

import (
	"context"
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
