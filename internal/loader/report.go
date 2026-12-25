package loader

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"strings"
	"sync"
)

// Statuses a report gives files the load left alone, beside the Outcome statuses.
const (
	ReportAlreadyHere = "already_here" // the data source holds it
	ReportAlreadySent = "already_sent" // this folder sent it before
	ReportSkipped     = "skipped"      // left out by a filter; the reason says which
	ReportWouldSend   = "would_send"   // a dry run would send it
)

// Report writes one line per file a load considered: CSV when the path ends in .csv, else JSON
// Lines. Lines are written as files settle, so a report of a stopped load still has what happened.
type Report struct {
	mu  sync.Mutex
	fh  *os.File
	buf *bufio.Writer
	csv *csv.Writer
	enc *json.Encoder
	end bool
}

// CreateReport starts a report at path, replacing any file there.
func CreateReport(path string) (*Report, error) {
	fh, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	r := &Report{fh: fh, buf: bufio.NewWriter(fh)}
	if strings.HasSuffix(strings.ToLower(path), ".csv") {
		r.csv = csv.NewWriter(r.buf)
		r.csv.Write([]string{"file", "status", "size", "reason", "upload_id"})
	} else {
		r.enc = json.NewEncoder(r.buf)
	}
	return r, nil
}

// Add writes one file's line.
func (r *Report) Add(o Outcome) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.end {
		return
	}
	if r.csv != nil {
		r.csv.Write([]string{o.Rel, o.Status, strconv.FormatInt(o.Size, 10), o.Reason, o.UploadID})
		return
	}
	r.enc.Encode(struct {
		File     string `json:"file"`
		Status   string `json:"status"`
		Size     int64  `json:"size"`
		Reason   string `json:"reason,omitempty"`
		UploadID string `json:"upload_id,omitempty"`
	}{o.Rel, o.Status, o.Size, o.Reason, o.UploadID})
}

// Skipped writes a line for a file the load left out.
func (r *Report) Skipped(s Skipped) {
	r.Add(Outcome{Rel: s.Rel, Size: s.Size, Status: ReportSkipped, Reason: s.Reason})
}

// Close writes what is buffered and closes the file. Closing it again does nothing.
func (r *Report) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.end {
		return nil
	}
	r.end = true
	if r.csv != nil {
		r.csv.Flush()
		if err := r.csv.Error(); err != nil {
			r.fh.Close()
			return err
		}
	}
	return errors.Join(r.buf.Flush(), r.fh.Close())
}
