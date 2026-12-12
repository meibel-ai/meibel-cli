package loader

import (
	"encoding/json"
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

// Manifest records, per data source, what this folder has sent, so a later run sends only what is
// new, changed or failed. It lives in .meibel/loads/<datasource-id>.json.
type Manifest struct {
	mu           sync.Mutex
	path         string
	DatasourceID string            `json:"datasource_id"`
	Files        map[string]*Entry `json:"files"`
}

// OpenManifest reads the manifest for a data source under dir, or starts an empty one.
func OpenManifest(dir, datasourceID string) (*Manifest, error) {
	m := &Manifest{
		path:         filepath.Join(dir, ".meibel", "loads", datasourceID+".json"),
		DatasourceID: datasourceID,
		Files:        map[string]*Entry{},
	}
	data, err := os.ReadFile(m.path)
	if os.IsNotExist(err) {
		return m, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, err
	}
	if m.Files == nil {
		m.Files = map[string]*Entry{}
	}
	return m, nil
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

// Mark records a file's status.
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
}

// Save writes the manifest atomically.
func (m *Manifest) Save() error {
	m.mu.Lock()
	data, err := json.MarshalIndent(m, "", " ")
	m.mu.Unlock()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(m.path), 0o755); err != nil {
		return err
	}
	tmp := m.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, m.path)
}
