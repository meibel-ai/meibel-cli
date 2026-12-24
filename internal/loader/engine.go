package loader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"sync"
	"sync/atomic"
	"time"
)

// FileOutcome is what Meibel reports about one file of an upload.
type FileOutcome struct {
	Stored bool
	Failed bool
	Error  string
}

// UploadStatus is an upload's progress: per file, by the name it was sent as, and whether Meibel
// has finished with the upload.
type UploadStatus struct {
	Done  bool
	Files map[string]FileOutcome
}

// StatusFunc reads an upload's status.
type StatusFunc func(ctx context.Context, uploadID string) (*UploadStatus, error)

// Options tunes a load.
type Options struct {
	Concurrency     int           // requests in flight at once
	TargetDuration  time.Duration // how long one request should take at the measured speed
	RequestLimit    time.Duration // the most one request may take before the network cuts it off
	MaxFiles        int           // files per request
	MaxRequestBytes int64         // bytes per request
	StatusWait      time.Duration // how long to wait for Meibel to confirm storage after the last byte
	PollEvery       time.Duration
}

// DefaultOptions fit the public API: the load balancer in front of it ends any request after five
// minutes, so requests aim for about a minute.
func DefaultOptions() Options {
	return Options{
		Concurrency:     4,
		TargetDuration:  60 * time.Second,
		RequestLimit:    300 * time.Second,
		MaxFiles:        50, // Meibel replies only once a request's files are stored, so small requests keep progress moving
		MaxRequestBytes: 2_000_000_000,
		StatusWait:      3 * time.Minute,
		PollEvery:       3 * time.Second,
	}
}

// Failure is a file that did not make it, and why.
type Failure struct {
	Rel    string `json:"file"`
	Reason string `json:"reason"`
}

// Stats is a snapshot of a load in progress.
type Stats struct {
	TotalFiles  int       `json:"files"`
	TotalBytes  int64     `json:"bytes"`
	SentFiles   int       `json:"sent"`
	SentBytes   int64     `json:"sent_bytes"`
	Stored      int       `json:"stored"`
	Failed      int       `json:"failed"`
	Unconfirmed int       `json:"unconfirmed"`
	Failures    []Failure `json:"failures,omitempty"`
	Recent      []string  `json:"-"`
	InFlight    int       `json:"-"`
	Rate        float64   `json:"bytes_per_second"`
	Started     time.Time `json:"-"`
	Done        bool      `json:"-"`
}

// Engine runs one load.
type Engine struct {
	up      *Uploader
	dsID    string
	man     *Manifest
	status  StatusFunc
	opts    Options
	sent    atomic.Int64
	mu      sync.Mutex
	queue   []File
	stats   Stats
	rate    float64 // bytes per second on one connection, smoothed
	pending map[string][]File
	firstAt time.Time
}

// NewEngine prepares a load of files into a data source.
func NewEngine(up *Uploader, datasourceID string, man *Manifest, status StatusFunc, files []File, opts Options) *Engine {
	e := &Engine{up: up, dsID: datasourceID, man: man, status: status, opts: opts, pending: map[string][]File{}}
	e.queue = append(e.queue, files...)
	for _, f := range files {
		e.stats.TotalFiles++
		e.stats.TotalBytes += f.Size
	}
	return e
}

// Snapshot returns the load's progress so far.
func (e *Engine) Snapshot() Stats {
	e.mu.Lock()
	defer e.mu.Unlock()
	s := e.stats
	s.SentBytes = e.sent.Load()
	if !e.firstAt.IsZero() {
		if secs := time.Since(e.firstAt).Seconds(); secs > 0 {
			s.Rate = float64(s.SentBytes) / secs
		}
	}
	s.Failures = append([]Failure(nil), e.stats.Failures...)
	s.Recent = append([]string(nil), e.stats.Recent...)
	return s
}

// Run sends every file and follows each upload until Meibel confirms it, the wait runs out, or ctx
// is cancelled. Files not confirmed are left for the next run, which the manifest makes resumable.
func (e *Engine) Run(ctx context.Context) error {
	e.mu.Lock()
	e.stats.Started = time.Now()
	e.mu.Unlock()

	pollCtx, stopPolling := context.WithCancel(context.Background())
	polled := make(chan struct{})
	go func() { defer close(polled); e.poll(pollCtx) }()

	var wg sync.WaitGroup
	for i := 0; i < max(1, e.opts.Concurrency); i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for ctx.Err() == nil {
				batch := e.next()
				if batch == nil {
					return
				}
				e.send(ctx, batch)
			}
		}()
	}
	wg.Wait()

	// Wait for Meibel to confirm what was sent.
	deadline := time.Now().Add(e.opts.StatusWait)
	for ctx.Err() == nil && time.Now().Before(deadline) {
		e.mu.Lock()
		left := len(e.pending)
		e.mu.Unlock()
		if left == 0 {
			break
		}
		time.Sleep(e.opts.PollEvery)
	}
	stopPolling()
	<-polled

	e.mu.Lock()
	for _, files := range e.pending {
		e.stats.Unconfirmed += len(files)
	}
	e.stats.Done = true
	e.mu.Unlock()
	if e.man != nil {
		e.man.Save()
	}
	return ctx.Err()
}

// next takes the next request's files: as many as fit the target size for the measured speed.
func (e *Engine) next() []File {
	e.mu.Lock()
	defer e.mu.Unlock()
	target := e.targetBytes()
	// Leave work for the other requests in flight: a short queue of small files is split across them.
	maxFiles := min(e.opts.MaxFiles, max(1, (len(e.queue)+e.opts.Concurrency-1)/max(1, e.opts.Concurrency)))
	var batch []File
	var bytes int64
	for len(e.queue) > 0 {
		f := e.queue[0]
		if e.rate > 0 {
			if secs := float64(f.Size) / e.rate; secs > 0.8*e.opts.RequestLimit.Seconds() {
				e.queue = e.queue[1:]
				e.failLocked(f, fmt.Sprintf("too large to send in one request at the measured speed (%s/s): it would take %s, and a request may take at most %s",
					HumanBytes(int64(e.rate)), (time.Duration(secs)*time.Second).Round(time.Second), e.opts.RequestLimit))
				continue
			}
		}
		if len(batch) > 0 && (bytes+f.Size > target || len(batch) >= maxFiles) {
			break
		}
		batch = append(batch, f)
		bytes += f.Size
		e.queue = e.queue[1:]
	}
	if len(batch) > 0 {
		e.stats.InFlight++
	}
	return batch
}

func (e *Engine) targetBytes() int64 {
	if e.rate <= 0 {
		return min(16_000_000, e.opts.MaxRequestBytes) // the first requests measure the speed
	}
	t := int64(e.rate * e.opts.TargetDuration.Seconds())
	return min(max(t, 4_000_000), e.opts.MaxRequestBytes)
}

func (e *Engine) send(ctx context.Context, batch []File) {
	defer func() {
		e.mu.Lock()
		e.stats.InFlight--
		e.mu.Unlock()
	}()
	var size int64
	for _, f := range batch {
		size += f.Size
	}
	backoff := []time.Duration{2 * time.Second, 8 * time.Second, 20 * time.Second}
	for attempt := 0; ; attempt++ {
		var counted atomic.Int64
		e.mu.Lock()
		if e.firstAt.IsZero() {
			e.firstAt = time.Now()
		}
		e.mu.Unlock()
		start := time.Now()
		reqCtx, cancel := context.WithTimeout(ctx, e.opts.RequestLimit+30*time.Second)
		uploadID, err := e.up.Send(reqCtx, e.dsID, batch, func(n int64) { counted.Add(n); e.sent.Add(n) })
		cancel()
		if err == nil {
			e.accepted(batch, uploadID, size, time.Since(start))
			return
		}
		e.sent.Add(-counted.Load()) // those bytes have to go again
		if ctx.Err() != nil {
			e.requeue(batch) // stopped: the next run sends them
			return
		}
		var ue *UploadError
		if errors.As(err, &ue) && ue.Status == http.StatusRequestEntityTooLarge && len(batch) > 1 {
			// Smaller requests from now on, so the halves are not put back together.
			e.mu.Lock()
			e.opts.MaxFiles = min(e.opts.MaxFiles, max(1, len(batch)/2))
			e.opts.MaxRequestBytes = min(e.opts.MaxRequestBytes, max(1, size/2))
			e.mu.Unlock()
			e.requeue(batch)
			return
		}
		retryable := errors.As(err, &ue) && ue.Retryable
		if retryable && attempt < len(backoff) {
			select {
			case <-time.After(backoff[attempt]):
				continue
			case <-ctx.Done():
				e.requeue(batch)
				return
			}
		}
		e.mu.Lock()
		for _, f := range batch {
			e.failLocked(f, err.Error())
		}
		e.mu.Unlock()
		return
	}
}

func (e *Engine) requeue(batch []File) {
	e.mu.Lock()
	e.queue = append(append([]File(nil), batch...), e.queue...)
	e.mu.Unlock()
}

func (e *Engine) accepted(batch []File, uploadID string, size int64, took time.Duration) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if secs := took.Seconds(); secs > 0.5 && size > 0 {
		sample := float64(size) / secs
		if e.rate == 0 {
			e.rate = sample
		} else {
			e.rate = 0.7*e.rate + 0.3*sample
		}
	}
	e.stats.SentFiles += len(batch)
	e.pending[uploadID] = batch
	for _, f := range batch {
		if e.man != nil {
			e.man.Mark(f, StatusSent, uploadID, "")
		}
		e.recentLocked(f.Rel)
	}
	if e.man != nil {
		e.man.Save()
	}
}

func (e *Engine) failLocked(f File, reason string) {
	e.stats.Failed++
	e.stats.Failures = append(e.stats.Failures, Failure{Rel: f.Rel, Reason: reason})
	if e.man != nil {
		e.man.Mark(f, StatusFailed, "", reason)
	}
}

func (e *Engine) recentLocked(rel string) {
	e.stats.Recent = append(e.stats.Recent, rel)
	if len(e.stats.Recent) > 5 {
		e.stats.Recent = e.stats.Recent[len(e.stats.Recent)-5:]
	}
}

// poll follows pending uploads and records each file Meibel stores or rejects.
func (e *Engine) poll(ctx context.Context) {
	ticker := time.NewTicker(e.opts.PollEvery)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		e.mu.Lock()
		ids := make([]string, 0, len(e.pending))
		for id := range e.pending {
			ids = append(ids, id)
		}
		e.mu.Unlock()
		for _, id := range ids {
			st, err := e.status(ctx, id)
			if err != nil || st == nil {
				continue
			}
			e.settle(id, st)
		}
		if e.man != nil && len(ids) > 0 {
			e.man.Save()
		}
	}
}

func (e *Engine) settle(uploadID string, st *UploadStatus) {
	e.mu.Lock()
	defer e.mu.Unlock()
	batch := e.pending[uploadID]
	var left []File
	for _, f := range batch {
		out, ok := st.Files[f.Rel]
		if !ok {
			out, ok = st.Files[path.Base(f.Rel)]
		}
		switch {
		case ok && out.Failed:
			reason := out.Error
			if reason == "" {
				reason = "Meibel could not store it"
			}
			e.failLocked(f, reason)
		case ok && out.Stored, st.Done && !ok:
			e.stats.Stored++
			if e.man != nil {
				e.man.Mark(f, StatusStored, uploadID, "")
			}
		default:
			left = append(left, f)
		}
	}
	if len(left) == 0 || st.Done {
		delete(e.pending, uploadID)
		if st.Done && len(left) > 0 {
			// Done, but these files were neither stored nor failed in the reply: count them stored,
			// since Meibel finished the upload without reporting a problem.
			for _, f := range left {
				e.stats.Stored++
				if e.man != nil {
					e.man.Mark(f, StatusStored, uploadID, "")
				}
			}
		}
		return
	}
	e.pending[uploadID] = left
}
