package loader

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Statuses a file can have in the manifest.
const (
	StatusSent   = "sent"   // Meibel accepted the bytes
	StatusStored = "stored" // Meibel finished storing it
	StatusFailed = "failed"
)

// Entry is what the manifest remembers about one file.
type Entry struct {
	Size     int64     `json:"size"`
	ModTime  int64     `json:"mod_time"`
	Status   string    `json:"status"`
	UploadID string    `json:"upload_id,omitempty"`
	Error    string    `json:"error,omitempty"`
	At       time.Time `json:"at"`
}

// line is one line of the manifest file: a file's latest entry.
type line struct {
	File string `json:"file"`
	Entry
}

// Manifest records, per data source, what this folder has sent, so a later run sends only what is
// new, changed or failed. It lives in .meibel/loads/<datasource-id>.jsonl, one line per change, so
// recording a file costs one appended line however many files a load has. Opening it keeps each
// file's last line, and rewrites the file when most of its lines are out of date.
type Manifest struct {
	mu           sync.Mutex
	path         string
	DatasourceID string
	Files        map[string]*Entry
	lines        int // lines in the file, for deciding when to rewrite it
	out          *os.File
	w            *bufio.Writer
}

// OpenManifest reads the manifest for a data source under dir, or starts an empty one. A manifest
// written by an earlier version (one JSON document, .json) is read and carried over.
func OpenManifest(dir, datasourceID string) (*Manifest, error) {
	loads := filepath.Join(dir, ".meibel", "loads")
	m := &Manifest{
		path:         filepath.Join(loads, datasourceID+".jsonl"),
		DatasourceID: datasourceID,
		Files:        map[string]*Entry{},
	}
	old := filepath.Join(loads, datasourceID+".json")
	if data, err := os.ReadFile(old); err == nil {
		var doc struct {
			Files map[string]*Entry `json:"files"`
		}
		if err := json.Unmarshal(data, &doc); err != nil {
			return nil, err
		}
		for rel, e := range doc.Files {
			m.Files[rel] = e
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if err := m.read(); err != nil {
		return nil, err
	}
	if _, err := os.Stat(old); err == nil || m.lines > 2*len(m.Files)+1000 {
		if err := m.rewrite(); err != nil {
			return nil, err
		}
		os.Remove(old)
	}
	return m, nil
}

func (m *Manifest) read() error {
	fh, err := os.Open(m.path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer fh.Close()
	scanner := bufio.NewScanner(fh)
	scanner.Buffer(make([]byte, 64*1024), 1<<20)
	for scanner.Scan() {
		var l line
		// A line cut short by a crash is the last one; skip it.
		if json.Unmarshal(scanner.Bytes(), &l) != nil || l.File == "" {
			continue
		}
		e := l.Entry
		m.Files[l.File] = &e
		m.lines++
	}
	return scanner.Err()
}

// rewrite replaces the file with one line per file.
func (m *Manifest) rewrite() error {
	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
		return err
	}
	tmp := m.path + ".tmp"
	fh, err := os.Create(tmp)
	if err != nil {
		return err
	}
	w := bufio.NewWriter(fh)
	enc := json.NewEncoder(w)
	for rel, e := range m.Files {
		if err := enc.Encode(line{File: rel, Entry: *e}); err != nil {
			fh.Close()
			return err
		}
	}
	if err := errors.Join(w.Flush(), fh.Close()); err != nil {
		return err
	}
	m.lines = len(m.Files)
	return os.Rename(tmp, m.path)
}

// Path is where the manifest is kept.
func (m *Manifest) Path() string { return m.path }

// AlreadySent reports whether this exact file (same name, size and modification time) was sent
// before and not marked failed.
func (m *Manifest) AlreadySent(f File) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, ok := m.Files[f.Rel]
	return ok && e.Status != StatusFailed && e.Size == f.Size && e.ModTime == f.ModTime.Unix()
}

// Mark records a file's status. It reaches the file on the next Save.
func (m *Manifest) Mark(f File, status, uploadID, errMsg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e := m.Files[f.Rel]
	if e == nil {
		e = &Entry{}
		m.Files[f.Rel] = e
	}
	e.Size, e.ModTime, e.Status, e.At = f.Size, f.ModTime.Unix(), status, time.Now().UTC()
	if uploadID != "" {
		e.UploadID = uploadID
	}
	e.Error = errMsg
	if m.w == nil {
		if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
			return
		}
		out, err := os.OpenFile(m.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return
		}
		m.out, m.w = out, bufio.NewWriter(out)
	}
	b, _ := json.Marshal(line{File: f.Rel, Entry: *e})
	m.w.Write(append(b, '\n'))
	m.lines++
}

// Save writes what was marked since the last Save.
func (m *Manifest) Save() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.w == nil {
		return nil
	}
	return m.w.Flush()
}

// Close saves and closes the file.
func (m *Manifest) Close() error {
	err := m.Save()
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.out != nil {
		err = errors.Join(err, m.out.Close())
		m.out, m.w = nil, nil
	}
	return err
}
