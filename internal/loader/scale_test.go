package loader

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestManifestAppendsAndKeepsEachFilesLastLine(t *testing.T) {
	dir := t.TempDir()
	f := File{Rel: "a.pdf", Size: 4, ModTime: time.Unix(100, 0)}
	m, _ := OpenManifest(dir, "ds_1")
	m.Mark(f, StatusSent, "u1", "")
	m.Mark(f, StatusStored, "u1", "")
	m.Mark(File{Rel: "b.pdf", Size: 2, ModTime: time.Unix(100, 0)}, StatusFailed, "", "boom")
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(m.Path())
	if n := strings.Count(string(data), "\n"); n != 3 {
		t.Fatalf("%d lines, want one per change:\n%s", n, data)
	}
	// A line cut short by a crash is ignored.
	os.WriteFile(m.Path(), append(data, []byte(`{"file":"c.pdf","si`)...), 0o644)

	m, err := OpenManifest(dir, "ds_1")
	if err != nil {
		t.Fatal(err)
	}
	if !m.AlreadySent(f) || m.Files["a.pdf"].Status != StatusStored {
		t.Errorf("a.pdf = %+v", m.Files["a.pdf"])
	}
	if m.Files["b.pdf"].Error != "boom" || len(m.Files) != 2 {
		t.Errorf("files = %v", m.Files)
	}
}

func TestManifestCarriesOverTheOldFormatAndCompacts(t *testing.T) {
	dir := t.TempDir()
	loads := filepath.Join(dir, ".meibel", "loads")
	os.MkdirAll(loads, 0o755)
	os.WriteFile(filepath.Join(loads, "ds_1.json"),
		[]byte(`{"datasource_id":"ds_1","files":{"old.pdf":{"size":4,"mod_time":100,"status":"stored"}}}`), 0o644)
	m, err := OpenManifest(dir, "ds_1")
	if err != nil {
		t.Fatal(err)
	}
	if !m.AlreadySent(File{Rel: "old.pdf", Size: 4, ModTime: time.Unix(100, 0)}) {
		t.Fatal("the old record was not carried over")
	}
	if _, err := os.Stat(filepath.Join(loads, "ds_1.json")); !os.IsNotExist(err) {
		t.Error("the old record is still there")
	}

	// Many changes to one file are compacted to one line on the next open.
	f := File{Rel: "busy.pdf", Size: 1, ModTime: time.Unix(1, 0)}
	for i := 0; i < 3000; i++ {
		m.Mark(f, StatusSent, fmt.Sprint(i), "")
	}
	m.Close()
	m, _ = OpenManifest(dir, "ds_1")
	m.Close()
	data, _ := os.ReadFile(m.Path())
	if n := strings.Count(string(data), "\n"); n != 2 {
		t.Fatalf("%d lines after compaction, want 2", n)
	}
	if m.Files["busy.pdf"].UploadID != "2999" {
		t.Errorf("busy.pdf = %+v", m.Files["busy.pdf"])
	}
}

func TestEngineSendsFilesAddedWhileItRuns(t *testing.T) {
	dir, files := testFiles(t, 30)
	fake := newFake()
	srv := httptest.NewServer(fake)
	defer srv.Close()
	m, _ := OpenManifest(dir, "ds_1")
	defer m.Close()
	up := &Uploader{BaseURL: srv.URL + "/v2", Headers: map[string]string{"Meibel-API-Key": "key"}, HTTP: srv.Client()}
	o := fastOptions()
	o.MaxFiles = 10
	e := NewEngine(up, "ds_1", m, fake.status, nil, o)
	var mu sync.Mutex
	outcomes := map[string]string{}
	e.OnOutcome(func(o Outcome) { mu.Lock(); outcomes[o.Rel] = o.Status; mu.Unlock() })
	e.StartAdding()
	go func() {
		for _, f := range files {
			e.Add(f)
			time.Sleep(2 * time.Millisecond)
		}
		e.DoneAdding()
	}()
	if err := e.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s := e.Snapshot(); s.Stored != 30 || s.TotalFiles != 30 || s.Finding {
		t.Fatalf("stored %d of %d, finding %v", s.Stored, s.TotalFiles, s.Finding)
	}
	// While files were still coming, requests waited for a full request rather than going one by one.
	if fake.requests > 6 {
		t.Errorf("%d requests for 30 files of at most 10", fake.requests)
	}
	if len(outcomes) != 30 {
		t.Errorf("%d outcomes reported", len(outcomes))
	}
	for rel, st := range outcomes {
		if st != OutcomeStored {
			t.Errorf("%s: %s", rel, st)
		}
	}
}

func TestEngineStopsWhileWaitingForFiles(t *testing.T) {
	_, files := testFiles(t, 3)
	e := NewEngine(&Uploader{}, "ds_1", nil, nil, nil, fastOptions())
	var notSent int
	e.OnOutcome(func(o Outcome) {
		if o.Status == OutcomeNotSent {
			notSent++
		}
	})
	e.StartAdding()
	e.Add(files[0]) // fewer than a full request, so no request goes
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error)
	go func() { done <- e.Run(ctx) }()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if err != context.Canceled {
			t.Fatalf("Run = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Run kept waiting for files after it was stopped")
	}
	if s := e.Snapshot(); s.NotSent != 1 || notSent != 1 {
		t.Fatalf("not sent %d, reported %d", s.NotSent, notSent)
	}
}

func TestEngineKeepsTheFailureCountButBoundsTheList(t *testing.T) {
	e := NewEngine(&Uploader{}, "ds_1", nil, nil, nil, fastOptions())
	e.mu.Lock()
	for i := 0; i < failuresKept+5; i++ {
		e.failLocked(File{Rel: fmt.Sprint(i)}, "no")
	}
	e.mu.Unlock()
	if s := e.Snapshot(); s.Failed != failuresKept+5 || len(s.Failures) != failuresKept {
		t.Fatalf("failed %d, listed %d", s.Failed, len(s.Failures))
	}
}

func TestDiscoverHandsOutFilesAsItFindsThem(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)
	write(t, dir, "docs/a.pdf", "a")
	write(t, dir, "docs/b.pdf", "b")
	write(t, dir, "docs/.hidden", "h")
	var got []string
	var skipped int
	d, err := Discover([]string{"docs"}, DiscoverOptions{
		OnFile: func(f File) { got = append(got, f.Rel) },
		OnSkip: func(Skipped) { skipped++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if strings.Join(got, ",") != "docs/a.pdf,docs/b.pdf" || len(d.Files) != 0 || skipped != 1 {
		t.Fatalf("handed out %v, collected %d, skipped %d", got, len(d.Files), skipped)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Discover([]string{"docs"}, DiscoverOptions{Context: ctx}); err != context.Canceled {
		t.Fatalf("a stopped walk returned %v", err)
	}
}

func TestReportWritesCSVOrJSONLines(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"r.csv", "r.jsonl"} {
		p := filepath.Join(dir, name)
		r, err := CreateReport(p)
		if err != nil {
			t.Fatal(err)
		}
		r.Add(Outcome{Rel: "a, b.pdf", Size: 3, Status: OutcomeFailed, Reason: `bad "file"`})
		r.Skipped(Skipped{Rel: "c.tmp", Reason: "lock file"})
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		r.Close()
		data, _ := os.ReadFile(p)
		if strings.HasSuffix(name, ".csv") {
			rows, err := csv.NewReader(strings.NewReader(string(data))).ReadAll()
			if err != nil || len(rows) != 3 || rows[1][0] != "a, b.pdf" || rows[1][3] != `bad "file"` || rows[2][1] != ReportSkipped {
				t.Fatalf("csv %v %v", rows, err)
			}
			continue
		}
		lines := strings.Split(strings.TrimSpace(string(data)), "\n")
		var first map[string]any
		if len(lines) != 2 || json.Unmarshal([]byte(lines[0]), &first) != nil || first["status"] != OutcomeFailed {
			t.Fatalf("jsonl %q", data)
		}
	}
}

func TestEngineFailsOnlyTheFileItCantRead(t *testing.T) {
	dir, files := testFiles(t, 6)
	os.Remove(files[2].Path) // found, then gone before it is sent
	fake := newFake()
	srv := httptest.NewServer(fake)
	defer srv.Close()
	m, _ := OpenManifest(dir, "ds_1")
	defer m.Close()
	up := &Uploader{BaseURL: srv.URL + "/v2", Headers: map[string]string{"Meibel-API-Key": "key"}, HTTP: srv.Client()}
	o := fastOptions()
	o.Concurrency = 1
	o.MaxFiles = 10
	e := NewEngine(up, "ds_1", m, fake.status, files, o)
	start := time.Now()
	if err := e.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := e.Snapshot()
	if s.Stored != 5 || s.Failed != 1 || s.Failures[0].Rel != files[2].Rel || !strings.Contains(s.Failures[0].Reason, "can't read it") {
		t.Fatalf("stored %d failed %d %+v", s.Stored, s.Failed, s.Failures)
	}
	if time.Since(start) > time.Second {
		t.Errorf("took %s: a file that can't be read is not worth retrying", time.Since(start))
	}
}

func TestFolderRemoteListsEachFolderOnceAndOnlyWhenAsked(t *testing.T) {
	var mu sync.Mutex
	calls := map[string]int{}
	held := map[string]map[string]int64{
		"":            {"top.pdf": 3},
		"signed/2024": {"MSA.pdf": 10, "unknown.pdf": -1},
	}
	r := NewFolderRemote(context.Background(), func(ctx context.Context, folder string) (map[string]int64, error) {
		mu.Lock()
		calls[folder]++
		mu.Unlock()
		if folder == "broken" {
			return nil, fmt.Errorf("503")
		}
		return held[folder], nil
	})
	files := []File{
		{Rel: "top.pdf", Size: 3},
		{Rel: "signed/2024/MSA.pdf", Size: 10},
		{Rel: "signed/2024/MSA2.pdf", Size: 10},
		{Rel: "signed/2024/unknown.pdf", Size: 7},
		{Rel: "signed/2024/changed.pdf", Size: 1},
		{Rel: "broken/x.pdf", Size: 1},
	}
	r.Prefetch(files, 4)
	var wg sync.WaitGroup
	got := make([]bool, len(files))
	for i, f := range files {
		wg.Add(1)
		go func() { defer wg.Done(); got[i] = r.Has(f) }()
	}
	wg.Wait()
	if fmt.Sprint(got) != "[true true false true false false]" {
		t.Errorf("Has = %v", got)
	}
	if r.Has(File{Rel: "signed/2024/MSA.pdf", Size: 11}) {
		t.Error("a different size is a different file")
	}
	for folder, n := range calls {
		if n != 1 {
			t.Errorf("%q listed %d times", folder, n)
		}
	}
	if len(calls) != 3 || r.Failed() != 1 {
		t.Errorf("listed %v, %d failed", calls, r.Failed())
	}
}

func TestListFolderFollowsContinuationTokens(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v2/datasources/ds_1/content" || r.URL.Query().Get("prefix") != "signed/2024" {
			http.Error(w, `{"detail":"wrong route"}`, 404)
			return
		}
		switch r.URL.Query().Get("continuation_token") {
		case "":
			w.Write([]byte(`{"items":[{"name":"sub","path":"signed/2024/sub","type":"directory"},{"name":"a.pdf","type":"file","size":4}],"continuation_token":"t2"}`))
		case "t2":
			w.Write([]byte(`{"items":[{"name":"b.pdf","type":"file"}]}`))
		}
	}))
	defer srv.Close()
	up := &Uploader{BaseURL: srv.URL + "/v2", HTTP: srv.Client()}
	files, err := up.ListFolder(context.Background(), "ds_1", "signed/2024")
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(files) != "map[a.pdf:4 b.pdf:-1]" {
		t.Fatalf("files = %v", files)
	}
}

func TestListFolderWaitsWhenRateLimited(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) == 1 {
			w.Header().Set("Retry-After", "1")
			http.Error(w, `{"detail":"rate limit exceeded"}`, 429)
			return
		}
		w.Write([]byte(`{"items":[{"name":"a.pdf","type":"file","size":4}]}`))
	}))
	defer srv.Close()
	up := &Uploader{BaseURL: srv.URL + "/v2", HTTP: srv.Client()}
	files, err := up.ListFolder(context.Background(), "ds_1", "")
	if err != nil || files["a.pdf"] != 4 || calls.Load() != 2 {
		t.Fatalf("files %v, err %v, %d calls", files, err, calls.Load())
	}
}
