package loader

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/bmatcuk/doublestar/v4"
)

// File is one file a load may send.
type File struct {
	// Rel is the name it is sent as: forward slashes, folders kept ("signed/2024/MSA.pdf").
	Rel string
	// Path is where it is read from on this machine; for a file inside a zip, the zip's path.
	Path    string
	Size    int64
	ModTime time.Time
	open    func() (io.ReadCloser, error)
}

// Open opens the file's content.
func (f File) Open() (io.ReadCloser, error) {
	if f.open != nil {
		return f.open()
	}
	return os.Open(f.Path)
}

// Type is the file's extension, lower-case and without the dot ("pdf"), or "other".
func (f File) Type() string {
	ext := strings.TrimPrefix(strings.ToLower(path.Ext(f.Rel)), ".")
	if ext == "" {
		return "other"
	}
	return ext
}

// Skipped is a file a load leaves out, with the reason.
type Skipped struct {
	Rel    string
	Size   int64
	Reason string
}

// Discovery is what a set of sources contains.
type Discovery struct {
	Files   []File
	Skipped []Skipped
	closers []io.Closer
	tempDir string
	onFile  func(File)
	onSkip  func(Skipped)
}

func (d *Discovery) add(f File) {
	if d.onFile != nil {
		d.onFile(f)
		return
	}
	d.Files = append(d.Files, f)
}

func (d *Discovery) skip(s Skipped) {
	if d.onSkip != nil {
		d.onSkip(s)
		return
	}
	d.Skipped = append(d.Skipped, s)
}

// Close releases open archives and removes unpacked tar files.
func (d *Discovery) Close() {
	for _, c := range d.closers {
		c.Close()
	}
	if d.tempDir != "" {
		os.RemoveAll(d.tempDir)
	}
}

// DiscoverOptions configures Discover.
type DiscoverOptions struct {
	Filter *Filter
	// Stdin is read for paths, one per line, when a source is "-".
	Stdin io.Reader
	// Archives unpacks .zip, .tar, .tar.gz and .tgz files and loads what is inside.
	Archives bool
	// OnFile and OnSkip, when set, receive each file as it is found, in the order found, instead of
	// Discovery.Files and Discovery.Skipped collecting them, so a load can start before the walk ends.
	OnFile func(File)
	OnSkip func(Skipped)
	// Context, when set, stops the walk when it is cancelled.
	Context context.Context
}

// Discover lists the files in sources: files, folders (recursively), glob patterns, "-" for a list on
// standard input, and archives. A folder named with a relative path keeps that path in the names it
// sends ("./signed" sends "signed/…"); anything outside the current folder is named from its last
// folder down.
func Discover(sources []string, opts DiscoverOptions) (*Discovery, error) {
	if opts.Filter == nil {
		opts.Filter = NewFilter(nil, nil, 0)
	}
	d := &Discovery{onFile: opts.OnFile, onSkip: opts.OnSkip}
	seen := map[string]bool{}
	var walk func(src string) error
	walk = func(src string) error {
		if src == "-" {
			if opts.Stdin == nil {
				return fmt.Errorf("- reads paths from standard input, but there is none")
			}
			scanner := bufio.NewScanner(opts.Stdin)
			for scanner.Scan() {
				if line := strings.TrimSpace(scanner.Text()); line != "" {
					if err := walk(line); err != nil {
						return err
					}
				}
			}
			return scanner.Err()
		}
		if strings.ContainsAny(src, "*?[{") {
			matches, err := doublestar.FilepathGlob(src)
			if err != nil {
				return fmt.Errorf("pattern %q: %w", src, err)
			}
			if len(matches) == 0 {
				return fmt.Errorf("nothing matches %q", src)
			}
			for _, m := range matches {
				if err := walk(m); err != nil {
					return err
				}
			}
			return nil
		}
		info, err := os.Stat(src)
		if err != nil {
			return fmt.Errorf("can't read %s: %w", src, err)
		}
		if info.IsDir() {
			return d.walkDir(src, sendName(src), opts, seen)
		}
		return d.addFile(src, sendName(src), info, opts, seen)
	}
	for _, src := range sources {
		if err := walk(src); err != nil {
			d.Close()
			return nil, err
		}
	}
	sort.Slice(d.Files, func(i, j int) bool { return d.Files[i].Rel < d.Files[j].Rel })
	return d, nil
}

// sendName is the name a source is sent under: its relative path when it is inside the current
// folder, else its base name.
func sendName(src string) string {
	clean := filepath.Clean(src)
	if !filepath.IsAbs(clean) && clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		if clean == "." {
			return ""
		}
		return filepath.ToSlash(clean)
	}
	return filepath.Base(clean)
}

func joinRel(prefix, rel string) string {
	if prefix == "" {
		return rel
	}
	if rel == "" {
		return prefix
	}
	return prefix + "/" + rel
}

func (d *Discovery) walkDir(root, prefix string, opts DiscoverOptions, seen map[string]bool) error {
	opts.Filter.AddIgnoreFile(filepath.Join(root, ".meibelignore"))
	opts.Filter.AddIgnoreFile(filepath.Join(root, ".gitignore"))
	return filepath.WalkDir(root, func(p string, entry fs.DirEntry, err error) error {
		if opts.Context != nil && opts.Context.Err() != nil {
			return opts.Context.Err()
		}
		if err != nil {
			d.skip(Skipped{Rel: p, Reason: "can't read: " + err.Error()})
			return nil
		}
		inside, _ := filepath.Rel(root, p)
		rel := joinRel(prefix, filepath.ToSlash(inside))
		if inside == "." {
			rel = prefix
		}
		if entry.IsDir() {
			if p != root {
				if skip, _ := opts.Filter.SkipDir(rel); skip {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			d.skip(Skipped{Rel: rel, Reason: "can't read: " + err.Error()})
			return nil
		}
		return d.addFile(p, rel, info, opts, seen)
	})
}

func (d *Discovery) addFile(p, rel string, info os.FileInfo, opts DiscoverOptions, seen map[string]bool) error {
	abs, _ := filepath.Abs(p)
	if seen[abs] {
		return nil
	}
	seen[abs] = true
	if opts.Archives {
		lower := strings.ToLower(p)
		switch {
		case strings.HasSuffix(lower, ".zip"):
			return d.addZip(p, strings.TrimSuffix(rel, path.Ext(rel)), opts)
		case strings.HasSuffix(lower, ".tar"), strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
			return d.addTar(p, archiveBase(rel), opts, seen)
		}
	}
	if skip, reason := opts.Filter.Check(rel, info.Size()); skip {
		d.skip(Skipped{Rel: rel, Size: info.Size(), Reason: reason})
		return nil
	}
	d.add(File{Rel: rel, Path: p, Size: info.Size(), ModTime: info.ModTime()})
	return nil
}

func archiveBase(rel string) string {
	for _, ext := range []string{".tar.gz", ".tgz", ".tar"} {
		if strings.HasSuffix(strings.ToLower(rel), ext) {
			return rel[:len(rel)-len(ext)]
		}
	}
	return rel
}

// safeEntry rejects archive entries that would escape the archive's folder.
func safeEntry(name string) (string, bool) {
	name = strings.TrimPrefix(path.Clean("/"+strings.ReplaceAll(name, "\\", "/")), "/")
	if name == "" || name == "." || strings.HasPrefix(name, "../") {
		return "", false
	}
	return name, true
}

func (d *Discovery) addZip(p, prefix string, opts DiscoverOptions) error {
	zr, err := zip.OpenReader(p)
	if err != nil {
		d.skip(Skipped{Rel: prefix + ".zip", Reason: "can't open archive: " + err.Error()})
		return nil
	}
	d.closers = append(d.closers, zr)
	info, _ := os.Stat(p)
	for _, entry := range zr.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name, ok := safeEntry(entry.Name)
		if !ok {
			continue
		}
		rel := joinRel(prefix, name)
		size := int64(entry.UncompressedSize64)
		if skip, reason := opts.Filter.Check(rel, size); skip {
			d.skip(Skipped{Rel: rel, Size: size, Reason: reason})
			continue
		}
		e := entry
		d.add(File{Rel: rel, Path: p, Size: size, ModTime: info.ModTime(), open: func() (io.ReadCloser, error) { return e.Open() }})
	}
	return nil
}

// addTar unpacks a tar archive into a temporary folder, since its entries can only be read in order.
func (d *Discovery) addTar(p, prefix string, opts DiscoverOptions, seen map[string]bool) error {
	fh, err := os.Open(p)
	if err != nil {
		return err
	}
	defer fh.Close()
	var r io.Reader = fh
	if lower := strings.ToLower(p); strings.HasSuffix(lower, ".gz") || strings.HasSuffix(lower, ".tgz") {
		gz, err := gzip.NewReader(fh)
		if err != nil {
			d.skip(Skipped{Rel: prefix, Reason: "can't open archive: " + err.Error()})
			return nil
		}
		defer gz.Close()
		r = gz
	}
	if d.tempDir == "" {
		if d.tempDir, err = os.MkdirTemp("", "meibel-load-"); err != nil {
			return err
		}
	}
	dest, err := os.MkdirTemp(d.tempDir, "tar-")
	if err != nil {
		return err
	}
	tr := tar.NewReader(r)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			d.skip(Skipped{Rel: prefix, Reason: "archive cut short: " + err.Error()})
			break
		}
		if hdr.Typeflag != tar.TypeReg {
			continue
		}
		name, ok := safeEntry(hdr.Name)
		if !ok {
			continue
		}
		out := filepath.Join(dest, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
			return err
		}
		w, err := os.Create(out)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, tr)
		w.Close()
		if err != nil {
			return err
		}
		os.Chtimes(out, hdr.ModTime, hdr.ModTime)
	}
	return d.walkDir(dest, prefix, opts, seen)
}
