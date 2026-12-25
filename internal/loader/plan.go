package loader

import (
	"path"
	"sort"
	"strings"
	"sync"
)

// Remote is what the data source already holds: each file's path and size.
type Remote struct {
	byName map[string][]remoteFile
	Count  int
}

type remoteFile struct {
	path string
	size int64 // -1 when unknown
}

// NewRemote indexes the data source's files by their file name.
func NewRemote() *Remote { return &Remote{byName: map[string][]remoteFile{}} }

// Add records one file the data source holds. size < 0 means unknown.
func (r *Remote) Add(p string, size int64) {
	p = strings.TrimPrefix(p, "/")
	name := path.Base(p)
	r.byName[name] = append(r.byName[name], remoteFile{path: p, size: size})
	r.Count++
}

// Has reports whether the data source already holds this file: the same name at the end of its
// path, and the same size when the size is known. Meibel stores files under its own prefix, so a
// path ending in "/signed/2024/MSA.pdf" matches "signed/2024/MSA.pdf".
func (r *Remote) Has(f File) bool {
	for _, c := range r.byName[path.Base(f.Rel)] {
		if c.path != f.Rel && !strings.HasSuffix(c.path, "/"+f.Rel) {
			continue
		}
		if c.size < 0 || c.size == f.Size {
			return true
		}
	}
	return false
}

// Plan is what a load will do.
type Plan struct {
	ToSend      []File
	AlreadyHere []File // the data source holds them
	AlreadySent []File // this folder sent them before
	Skipped     []Skipped
	SendBytes   int64
	FoundFiles  int
	FoundBytes  int64
}

// Decision is what a load does with one file.
type Decision int

const (
	Send        Decision = iota
	AlreadySent          // this folder sent it before
	AlreadyHere          // the data source holds it
)

// Decide says whether to send a file. m and remote may be nil.
func Decide(f File, m *Manifest, remote *Remote) Decision {
	switch {
	case m != nil && m.AlreadySent(f):
		return AlreadySent
	case remote != nil && remote.Has(f):
		return AlreadyHere
	}
	return Send
}

// MakePlan sorts discovered files into what to send and what to leave. remote may be nil.
func MakePlan(d *Discovery, m *Manifest, remote *Remote) *Plan {
	p := &Plan{Skipped: d.Skipped}
	for _, f := range d.Files {
		p.FoundFiles++
		p.FoundBytes += f.Size
		switch Decide(f, m, remote) {
		case AlreadySent:
			p.AlreadySent = append(p.AlreadySent, f)
		case AlreadyHere:
			p.AlreadyHere = append(p.AlreadyHere, f)
		default:
			p.ToSend = append(p.ToSend, f)
			p.SendBytes += f.Size
		}
	}
	return p
}

// TypeCount is how many files of one type a plan sends.
type TypeCount struct {
	Type  string
	Files int
	Bytes int64
}

// ByType counts the files to send by type, largest first.
func (p *Plan) ByType() []TypeCount {
	counts := map[string]*TypeCount{}
	for _, f := range p.ToSend {
		t := f.Type()
		if counts[t] == nil {
			counts[t] = &TypeCount{Type: t}
		}
		counts[t].Files++
		counts[t].Bytes += f.Size
	}
	out := make([]TypeCount, 0, len(counts))
	for _, c := range counts {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Files > out[j].Files })
	return out
}

// SkipReasons counts skipped files by reason, most common first.
func (p *Plan) SkipReasons() []TypeCount {
	counts := map[string]*TypeCount{}
	for _, s := range p.Skipped {
		if counts[s.Reason] == nil {
			counts[s.Reason] = &TypeCount{Type: s.Reason}
		}
		counts[s.Reason].Files++
		counts[s.Reason].Bytes += s.Size
	}
	out := make([]TypeCount, 0, len(counts))
	for _, c := range counts {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Files > out[j].Files })
	return out
}

// Tally counts what a load found and what it decided, as files are found.
type Tally struct {
	mu          sync.Mutex
	Found       int
	FoundBytes  int64
	AlreadyHere int
	AlreadySent int
	New         int
	NewBytes    int64
	skipped     map[string]int
}

// Count records one found file and the decision about it.
func (t *Tally) Count(f File, d Decision) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.Found++
	t.FoundBytes += f.Size
	switch d {
	case AlreadyHere:
		t.AlreadyHere++
	case AlreadySent:
		t.AlreadySent++
	default:
		t.New++
		t.NewBytes += f.Size
	}
}

// Skip records a file left out.
func (t *Tally) Skip(s Skipped) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.skipped == nil {
		t.skipped = map[string]int{}
	}
	t.skipped[s.Reason]++
}

// SkipReasons counts skipped files by reason, most common first.
func (t *Tally) SkipReasons() []TypeCount {
	t.mu.Lock()
	defer t.mu.Unlock()
	out := make([]TypeCount, 0, len(t.skipped))
	for reason, n := range t.skipped {
		out = append(out, TypeCount{Type: reason, Files: n})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Files > out[j].Files })
	return out
}

// Tally counts the plan.
func (p *Plan) Tally() *Tally {
	t := &Tally{}
	for _, f := range p.AlreadyHere {
		t.Count(f, AlreadyHere)
	}
	for _, f := range p.AlreadySent {
		t.Count(f, AlreadySent)
	}
	for _, f := range p.ToSend {
		t.Count(f, Send)
	}
	for _, s := range p.Skipped {
		t.Skip(s)
	}
	return t
}
