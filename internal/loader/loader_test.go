package loader

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func write(t *testing.T, root, rel, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func chdir(t *testing.T, dir string) {
	t.Helper()
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chdir(old) })
}

func rels(files []File) []string {
	var out []string
	for _, f := range files {
		out = append(out, f.Rel)
	}
	sort.Strings(out)
	return out
}

func TestDiscoverKeepsFoldersAndSkipsWhatItShould(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)
	write(t, dir, "signed/2024/MSA.pdf", "pdf one")
	write(t, dir, "signed/2024/SOW.docx", "docx")
	write(t, dir, "signed/drafts/old.pdf", "draft")
	write(t, dir, "signed/.DS_Store", "x")
	write(t, dir, "signed/~$lock.docx", "x")
	write(t, dir, "signed/empty.pdf", "")
	write(t, dir, "signed/.hidden/secret.pdf", "x")
	write(t, dir, "signed/big.pdf", strings.Repeat("x", 2000))
	write(t, dir, "signed/.meibelignore", "*.tmp\n")
	write(t, dir, "signed/scratch.tmp", "x")

	f := NewFilter(nil, []string{"**/drafts/**"}, 1000)
	d, err := Discover([]string{"./signed"}, DiscoverOptions{Filter: f})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got := rels(d.Files)
	want := []string{"signed/2024/MSA.pdf", "signed/2024/SOW.docx"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("files = %v, want %v", got, want)
	}
	reasons := map[string]string{}
	for _, s := range d.Skipped {
		reasons[s.Rel] = s.Reason
	}
	for rel, want := range map[string]string{
		"signed/.DS_Store":   "hidden file",
		"signed/~$lock.docx": "office lock file",
		"signed/empty.pdf":   "empty file",
		"signed/big.pdf":     "over 1.0 kB",
		"signed/scratch.tmp": "matches .meibelignore",
	} {
		if reasons[rel] != want {
			t.Errorf("%s skipped for %q, want %q", rel, reasons[rel], want)
		}
	}
}

func TestDiscoverGlobStdinAndOutsidePaths(t *testing.T) {
	dir := t.TempDir()
	outside := t.TempDir()
	chdir(t, dir)
	write(t, dir, "a/one.pdf", "1")
	write(t, dir, "a/two.txt", "2")
	write(t, dir, "b/three.pdf", "3")
	write(t, outside, "exports/four.pdf", "4")

	d, err := Discover([]string{"**/*.pdf", "-"}, DiscoverOptions{Stdin: strings.NewReader(filepath.Join(outside, "exports") + "\n")})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got := strings.Join(rels(d.Files), ",")
	if got != "a/one.pdf,b/three.pdf,exports/four.pdf" {
		t.Fatalf("files = %s", got)
	}
}

func TestDiscoverUnpacksArchivesAndRefusesEscapes(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)
	zf, _ := os.Create(filepath.Join(dir, "batch.zip"))
	zw := zip.NewWriter(zf)
	for name, body := range map[string]string{"inner/one.pdf": "one", "../escape.pdf": "bad", "two.pdf": "two"} {
		w, _ := zw.Create(name)
		w.Write([]byte(body))
	}
	zw.Close()
	zf.Close()

	tf, _ := os.Create(filepath.Join(dir, "more.tar.gz"))
	gz := gzip.NewWriter(tf)
	tw := tar.NewWriter(gz)
	for name, body := range map[string]string{"x/three.pdf": "three", "/abs.pdf": "abs"} {
		tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(body)), Typeflag: tar.TypeReg, ModTime: time.Now()})
		tw.Write([]byte(body))
	}
	tw.Close()
	gz.Close()
	tf.Close()

	d, err := Discover([]string{"batch.zip", "more.tar.gz"}, DiscoverOptions{Archives: true})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	got := strings.Join(rels(d.Files), ",")
	if got != "batch/escape.pdf,batch/inner/one.pdf,batch/two.pdf,more/abs.pdf,more/x/three.pdf" {
		t.Fatalf("files = %s", got)
	}
	for _, f := range d.Files {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(rc)
		rc.Close()
		if int64(len(b)) != f.Size {
			t.Errorf("%s: read %d bytes, size %d", f.Rel, len(b), f.Size)
		}
	}
}

func TestPlanSkipsWhatWasSentAndWhatIsAlreadyThere(t *testing.T) {
	dir := t.TempDir()
	chdir(t, dir)
	write(t, dir, "signed/a.pdf", "aaaa")
	write(t, dir, "signed/b.pdf", "bbbb")
	write(t, dir, "signed/c.pdf", "cccc")
	write(t, dir, "signed/d.pdf", "dddd")
	d, _ := Discover([]string{"signed"}, DiscoverOptions{})
	defer d.Close()

	m, _ := OpenManifest(dir, "ds_1")
	byRel := map[string]File{}
	for _, f := range d.Files {
		byRel[f.Rel] = f
	}
	m.Mark(byRel["signed/a.pdf"], StatusStored, "u1", "")
	m.Mark(byRel["signed/b.pdf"], StatusFailed, "u1", "boom")
	if err := m.Save(); err != nil {
		t.Fatal(err)
	}
	m, _ = OpenManifest(dir, "ds_1")

	remote := NewRemote()
	remote.Add("uploads/2024-12/signed/c.pdf", 4) // same file, under Meibel's prefix
	remote.Add("other/signed/d.pdf", 99)          // same name, different size: not the same file
	p := MakePlan(d, m, remote)
	if got := strings.Join(rels(p.AlreadySent), ","); got != "signed/a.pdf" {
		t.Errorf("already sent = %s", got)
	}
	if got := strings.Join(rels(p.AlreadyHere), ","); got != "signed/c.pdf" {
		t.Errorf("already here = %s", got)
	}
	if got := strings.Join(rels(p.ToSend), ","); got != "signed/b.pdf,signed/d.pdf" {
		t.Errorf("to send = %s (a failed file is sent again)", got)
	}
}

// fakeMeibel is the public upload route and the upload status route.
type fakeMeibel struct {
	mu        sync.Mutex
	requests  int
	received  map[string]string // name -> content
	uploads   map[string][]string
	failFirst int32 // fail this many requests with 503
	tooLarge  int   // reply 413 when a request has more files than this
	rejected  map[string]string
}

func newFake() *fakeMeibel {
	return &fakeMeibel{received: map[string]string{}, uploads: map[string][]string{}, rejected: map[string]string{}}
}

func (f *fakeMeibel) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("Meibel-API-Key") != "key" {
		http.Error(w, `{"detail":"no key"}`, 401)
		return
	}
	if atomic.AddInt32(&f.failFirst, -1) >= 0 {
		http.Error(w, `{"detail":"busy"}`, 503)
		return
	}
	_, params, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	mr := multipart.NewReader(r.Body, params["boundary"])
	var names []string
	got := map[string]string{}
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		// part.FileName() drops folders; the real route keeps them, so read the header as sent.
		_, disp, _ := mime.ParseMediaType(part.Header.Get("Content-Disposition"))
		b, _ := io.ReadAll(part)
		got[disp["filename"]] = string(b)
		names = append(names, disp["filename"])
	}
	if f.tooLarge > 0 && len(names) > f.tooLarge {
		http.Error(w, `{"detail":"request too large"}`, 413)
		return
	}
	f.mu.Lock()
	f.requests++
	id := fmt.Sprintf("u%d", f.requests)
	for k, v := range got {
		f.received[k] = v
	}
	f.uploads[id] = names
	f.mu.Unlock()
	json.NewEncoder(w).Encode(map[string]any{"upload_id": id, "success": true})
}

func (f *fakeMeibel) status(ctx context.Context, id string) (*UploadStatus, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	st := &UploadStatus{Done: true, Files: map[string]FileOutcome{}}
	for _, n := range f.uploads[id] {
		if reason, bad := f.rejected[n]; bad {
			st.Files[n] = FileOutcome{Failed: true, Error: reason}
		} else {
			st.Files[n] = FileOutcome{Stored: true}
		}
	}
	return st, nil
}

func testFiles(t *testing.T, n int) (string, []File) {
	dir := t.TempDir()
	chdir(t, dir)
	for i := 0; i < n; i++ {
		write(t, dir, fmt.Sprintf("docs/f%02d.pdf", i), strings.Repeat(fmt.Sprintf("%d", i%10), 100+i))
	}
	d, err := Discover([]string{"docs"}, DiscoverOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Close)
	return dir, d.Files
}

func fastOptions() Options {
	o := DefaultOptions()
	o.PollEvery = 10 * time.Millisecond
	o.StatusWait = 2 * time.Second
	o.MaxFiles = 4
	return o
}

func TestEngineSendsEverythingAndRecordsIt(t *testing.T) {
	dir, files := testFiles(t, 10)
	fake := newFake()
	fake.failFirst = 1 // the first request is retried
	fake.rejected["docs/f03.pdf"] = "password protected"
	srv := httptest.NewServer(fake)
	defer srv.Close()

	m, _ := OpenManifest(dir, "ds_1")
	up := &Uploader{BaseURL: srv.URL + "/v2", Headers: map[string]string{"Meibel-API-Key": "key"}, HTTP: srv.Client()}
	e := NewEngine(up, "ds_1", m, fake.status, files, fastOptions())
	if err := e.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	s := e.Snapshot()
	if s.Stored != 9 || s.Failed != 1 || s.Unconfirmed != 0 {
		t.Fatalf("stored %d failed %d unconfirmed %d", s.Stored, s.Failed, s.Unconfirmed)
	}
	if s.Failures[0].Rel != "docs/f03.pdf" || s.Failures[0].Reason != "password protected" {
		t.Errorf("failure = %+v", s.Failures[0])
	}
	if s.SentBytes != s.TotalBytes {
		t.Errorf("sent %d of %d bytes (a retried request must not count twice)", s.SentBytes, s.TotalBytes)
	}
	for _, f := range files {
		b, _ := os.ReadFile(f.Path)
		if fake.received[f.Rel] != string(b) {
			t.Errorf("%s arrived as %q", f.Rel, fake.received[f.Rel])
		}
	}
	for _, sizes := range fake.uploads {
		if len(sizes) > 4 {
			t.Errorf("a request carried %d files, more than MaxFiles", len(sizes))
		}
	}

	// A second run sends only the failed file.
	m2, _ := OpenManifest(dir, "ds_1")
	d, _ := Discover([]string{"docs"}, DiscoverOptions{})
	defer d.Close()
	p := MakePlan(d, m2, nil)
	if got := strings.Join(rels(p.ToSend), ","); got != "docs/f03.pdf" {
		t.Errorf("second run would send %s", got)
	}
}

func TestEngineSplitsARequestThatIsTooLarge(t *testing.T) {
	dir, files := testFiles(t, 8)
	fake := newFake()
	fake.tooLarge = 2
	srv := httptest.NewServer(fake)
	defer srv.Close()
	m, _ := OpenManifest(dir, "ds_1")
	up := &Uploader{BaseURL: srv.URL + "/v2", Headers: map[string]string{"Meibel-API-Key": "key"}, HTTP: srv.Client()}
	e := NewEngine(up, "ds_1", m, fake.status, files, fastOptions())
	if err := e.Run(context.Background()); err != nil {
		t.Fatal(err)
	}
	if s := e.Snapshot(); s.Stored != 8 || s.Failed != 0 {
		t.Fatalf("stored %d failed %d", s.Stored, s.Failed)
	}
}

func TestEngineReportsAClientErrorPerFile(t *testing.T) {
	dir, files := testFiles(t, 3)
	fake := newFake()
	srv := httptest.NewServer(fake)
	defer srv.Close()
	m, _ := OpenManifest(dir, "ds_1")
	up := &Uploader{BaseURL: srv.URL + "/v2", Headers: map[string]string{"Meibel-API-Key": "wrong"}, HTTP: srv.Client()}
	e := NewEngine(up, "ds_1", m, fake.status, files, fastOptions())
	e.Run(context.Background())
	s := e.Snapshot()
	if s.Failed != 3 || !strings.Contains(s.Failures[0].Reason, "401: no key") {
		t.Fatalf("failed %d, first reason %q", s.Failed, s.Failures[0].Reason)
	}
}

func TestEngineRefusesAFileTooLargeForOneRequest(t *testing.T) {
	_, files := testFiles(t, 2)
	e := NewEngine(&Uploader{}, "ds_1", nil, nil, files, fastOptions())
	e.rate = 1 // one byte a second, so a 100-byte file needs longer than 0.8 × 10 s
	e.opts.RequestLimit = 10 * time.Second
	if batch := e.next(); len(batch) != 0 {
		t.Fatalf("sent %v", rels(batch))
	}
	if s := e.Snapshot(); s.Failed != 2 || !strings.Contains(s.Failures[0].Reason, "too large to send in one request") {
		t.Fatalf("%+v", s)
	}
}

func TestEngineSpreadsSmallFilesAcrossRequests(t *testing.T) {
	_, files := testFiles(t, 10)
	o := DefaultOptions()
	o.Concurrency = 4
	e := NewEngine(&Uploader{}, "ds_1", nil, nil, files, o)
	// Ten small files fit one request by size; each request takes a quarter of what is left, so all four have work.
	var sizes []int
	for batch := e.next(); batch != nil; batch = e.next() {
		sizes = append(sizes, len(batch))
	}
	if fmt.Sprint(sizes) != "[3 2 2 1 1 1]" {
		t.Fatalf("batch sizes %v", sizes)
	}
}

func TestMultipartLengthIsExact(t *testing.T) {
	_, files := testFiles(t, 3)
	body, length := multipartBody("b", files, nil)
	b, _ := io.ReadAll(body)
	if int64(len(b)) != length {
		t.Fatalf("declared %d, wrote %d", length, len(b))
	}
}

func TestParseSize(t *testing.T) {
	for in, want := range map[string]int64{"500MB": 500_000_000, "2gb": 2_000_000_000, "0": 0, "1048576": 1048576, "1.5 GB": 1_500_000_000} {
		got, err := ParseSize(in)
		if err != nil || got != want {
			t.Errorf("ParseSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}
