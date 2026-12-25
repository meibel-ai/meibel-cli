package loader

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

// Uploader sends files to a data source through the public upload route, several files per request.
// It builds the multipart body itself, streamed from disk with an exact length, because the SDK's
// upload method takes one file per call.
type Uploader struct {
	BaseURL string            // ends in /v2
	Headers map[string]string // authentication
	HTTP    *http.Client
}

// UploadError is a failed request, with whether trying again may help.
type UploadError struct {
	Status    int
	Message   string
	Retryable bool
}

func (e *UploadError) Error() string {
	if e.Status == 0 {
		return e.Message
	}
	return fmt.Sprintf("%d: %s", e.Status, e.Message)
}

// FileError is a file that couldn't be read while it was being sent. Only that file fails; the
// others in its request can go again.
type FileError struct {
	Rel string
	Err error
}

func (e *FileError) Error() string { return e.Rel + ": " + e.Err.Error() }
func (e *FileError) Unwrap() error { return e.Err }

// Send uploads files in one request and returns the upload id. sent is called as bytes go out.
func (u *Uploader) Send(ctx context.Context, datasourceID string, files []File, sent func(int64)) (string, error) {
	boundary := randomBoundary()
	body, length := multipartBody(boundary, files, sent)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		strings.TrimSuffix(u.BaseURL, "/")+"/datasources/"+datasourceID+"/content", body)
	if err != nil {
		return "", err
	}
	req.ContentLength = length
	req.Header.Set("Content-Type", "multipart/form-data; boundary="+boundary)
	req.Header.Set("Accept", "application/json")
	for k, v := range u.Headers {
		req.Header.Set(k, v)
	}
	resp, err := u.HTTP.Do(req)
	if err != nil {
		var fe *FileError
		if errors.Is(err, context.Canceled) || errors.As(err, &fe) {
			return "", err
		}
		return "", &UploadError{Message: err.Error(), Retryable: true}
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode >= 300 {
		return "", &UploadError{
			Status:    resp.StatusCode,
			Message:   errorMessage(data),
			Retryable: resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests,
		}
	}
	var out struct {
		UploadID string `json:"upload_id"`
	}
	if err := json.Unmarshal(data, &out); err != nil || out.UploadID == "" {
		return "", &UploadError{Status: resp.StatusCode, Message: "unexpected reply: " + truncate(string(data), 200)}
	}
	return out.UploadID, nil
}

// ListFolder lists the files directly in one folder of a data source ("" for the top), by file
// name, with their sizes, from the content route: it reads storage, so a file shows there as soon
// as it is stored, before Meibel has read and indexed it.
func (u *Uploader) ListFolder(ctx context.Context, datasourceID, folder string) (map[string]int64, error) {
	files := map[string]int64{}
	token := ""
	for {
		q := url.Values{"limit": {"1000"}}
		if folder != "" {
			q.Set("prefix", folder)
		}
		if token != "" {
			q.Set("continuation_token", token)
		}
		data, err := u.get(ctx, "/datasources/"+datasourceID+"/content?"+q.Encode())
		if err != nil {
			return nil, err
		}
		var page struct {
			Items []struct {
				Name string `json:"name"`
				Type string `json:"type"`
				Size *int64 `json:"size"`
			} `json:"items"`
			ContinuationToken string `json:"continuation_token"`
		}
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("unexpected reply: %s", truncate(string(data), 200))
		}
		for _, it := range page.Items {
			if it.Type == "directory" {
				continue
			}
			size := int64(-1)
			if it.Size != nil {
				size = *it.Size
			}
			files[it.Name] = size
		}
		if page.ContinuationToken == "" || len(page.Items) == 0 {
			return files, nil
		}
		token = page.ContinuationToken
	}
}

// get reads a route, waiting and trying again when Meibel is busy: a 429 waits as long as its
// Retry-After says (a second when it says nothing), a 5xx or a dropped connection backs off.
func (u *Uploader) get(ctx context.Context, route string) ([]byte, error) {
	backoff := time.Second
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, strings.TrimSuffix(u.BaseURL, "/")+route, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Accept", "application/json")
		for k, v := range u.Headers {
			req.Header.Set(k, v)
		}
		var wait time.Duration
		resp, err := u.HTTP.Do(req)
		switch {
		case err != nil:
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			wait = backoff
		default:
			data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
			resp.Body.Close()
			switch {
			case resp.StatusCode < 300:
				return data, nil
			case resp.StatusCode == http.StatusTooManyRequests:
				wait = time.Second
				if secs, perr := strconv.Atoi(resp.Header.Get("Retry-After")); perr == nil && secs > 0 {
					wait = time.Duration(min(secs, 60)) * time.Second
				}
			case resp.StatusCode >= 500:
				wait = backoff
			}
			err = &UploadError{Status: resp.StatusCode, Message: errorMessage(data)}
			if wait == 0 {
				return nil, err
			}
		}
		if attempt == 7 {
			return nil, err
		}
		backoff = min(2*backoff, 20*time.Second)
		select {
		case <-time.After(wait):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func errorMessage(data []byte) string {
	var body struct {
		Detail  interface{} `json:"detail"`
		Message string      `json:"message"`
	}
	if json.Unmarshal(data, &body) == nil {
		if s, ok := body.Detail.(string); ok && s != "" {
			return s
		}
		if body.Message != "" {
			return body.Message
		}
		if body.Detail != nil {
			b, _ := json.Marshal(body.Detail)
			return truncate(string(b), 300)
		}
	}
	return truncate(strings.TrimSpace(string(data)), 300)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func randomBoundary() string {
	b := make([]byte, 16)
	rand.Read(b)
	return "meibel-" + hex.EncodeToString(b)
}

func partHeader(boundary string, f File) string {
	ctype := mime.TypeByExtension(path.Ext(f.Rel))
	if ctype == "" {
		ctype = "application/octet-stream"
	}
	name := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\r", "", "\n", "").Replace(f.Rel)
	return fmt.Sprintf("--%s\r\nContent-Disposition: form-data; name=\"files\"; filename=\"%s\"\r\nContent-Type: %s\r\n\r\n",
		boundary, name, ctype)
}

// multipartBody returns the request body and its exact length. sent is called with each chunk of
// file content read, so progress counts file bytes only.
func multipartBody(boundary string, files []File, sent func(int64)) (io.Reader, int64) {
	var readers []io.Reader
	var length int64
	for _, f := range files {
		h := partHeader(boundary, f)
		readers = append(readers, strings.NewReader(h), &fileReader{f: f, sent: sent}, strings.NewReader("\r\n"))
		length += int64(len(h)) + f.Size + 2
	}
	end := "--" + boundary + "--\r\n"
	readers = append(readers, strings.NewReader(end))
	length += int64(len(end))
	return io.MultiReader(readers...), length
}

// fileReader opens its file on first read and checks it is still the size it was when found.
type fileReader struct {
	f    File
	sent func(int64)
	rc   io.ReadCloser
	read int64
	done bool
}

func (r *fileReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, io.EOF
	}
	if r.rc == nil {
		rc, err := r.f.Open()
		if err != nil {
			return 0, &FileError{Rel: r.f.Rel, Err: err}
		}
		r.rc = rc
	}
	if remaining := r.f.Size - r.read; int64(len(p)) > remaining {
		p = p[:remaining]
	}
	if len(p) == 0 {
		r.finish()
		return 0, io.EOF
	}
	n, err := r.rc.Read(p)
	r.read += int64(n)
	if n > 0 && r.sent != nil {
		r.sent(int64(n))
	}
	if err == io.EOF {
		if r.read < r.f.Size {
			r.finish()
			return n, &FileError{Rel: r.f.Rel, Err: errors.New("changed while it was being sent (now shorter)")}
		}
		err = nil
	}
	return n, err
}

func (r *fileReader) finish() {
	r.done = true
	if r.rc != nil {
		r.rc.Close()
	}
}
