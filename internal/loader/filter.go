package loader

import (
	"bufio"
	"fmt"
	"os"
	"path"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

// Filter decides which files a load sends. Patterns use forward slashes and are matched against the
// name a file is sent as (its path relative to the folder it was found in, folder name included).
type Filter struct {
	include []string
	exclude []string
	ignore  []ignoreRule
	maxSize int64
}

type ignoreRule struct {
	pattern  string
	negate   bool
	dirOnly  bool
	anchored bool
	source   string
}

// NewFilter builds a filter. maxSize 0 means no limit.
func NewFilter(include, exclude []string, maxSize int64) *Filter {
	return &Filter{include: include, exclude: exclude, maxSize: maxSize}
}

// AddIgnoreFile reads ignore patterns in the .gitignore style: one per line, # comments, ! to
// re-include, a trailing / for folders, a / elsewhere to anchor the pattern to the folder's top.
// A missing file is not an error.
func (f *Filter) AddIgnoreFile(file string) error {
	fh, err := os.Open(file)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	defer fh.Close()
	scanner := bufio.NewScanner(fh)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		rule := ignoreRule{source: path.Base(file)}
		if strings.HasPrefix(line, "!") {
			rule.negate = true
			line = line[1:]
		}
		if strings.HasSuffix(line, "/") {
			rule.dirOnly = true
			line = strings.TrimSuffix(line, "/")
		}
		if strings.Contains(line, "/") {
			rule.anchored = true
			line = strings.TrimPrefix(line, "/")
		}
		if line == "" {
			continue
		}
		rule.pattern = line
		f.ignore = append(f.ignore, rule)
	}
	return scanner.Err()
}

// SkipDir reports whether a whole folder is skipped, so discovery need not walk it.
func (f *Filter) SkipDir(rel string) (bool, string) {
	name := path.Base(rel)
	if strings.HasPrefix(name, ".") && name != "." && name != ".." {
		return true, "hidden folder"
	}
	if ok, src := f.ignored(rel, true); ok {
		return true, "matches " + src
	}
	if matchAny(f.exclude, rel) {
		return true, "excluded"
	}
	return false, ""
}

// Check reports whether a file is skipped, and why.
func (f *Filter) Check(rel string, size int64) (bool, string) {
	name := path.Base(rel)
	switch {
	case strings.HasPrefix(name, "."):
		return true, "hidden file"
	case strings.HasPrefix(name, "~$"):
		return true, "office lock file"
	case name == "Thumbs.db" || name == "desktop.ini":
		return true, "system file"
	}
	if f.maxSize > 0 && size > f.maxSize {
		return true, fmt.Sprintf("over %s", HumanBytes(f.maxSize))
	}
	if size == 0 {
		return true, "empty file"
	}
	if ok, src := f.ignored(rel, false); ok {
		return true, "matches " + src
	}
	if matchAny(f.exclude, rel) {
		return true, "excluded"
	}
	if len(f.include) > 0 && !matchAny(f.include, rel) {
		return true, "not included"
	}
	return false, ""
}

// ignored applies the ignore rules in order, so a later ! rule can re-include a file.
func (f *Filter) ignored(rel string, isDir bool) (bool, string) {
	ignored, source := false, ""
	for _, r := range f.ignore {
		if r.dirOnly && !isDir {
			continue
		}
		if r.matches(rel) {
			ignored, source = !r.negate, r.source
		}
	}
	return ignored, source
}

func (r ignoreRule) matches(rel string) bool {
	if r.anchored {
		// Anchored to the top of the folder that was loaded, which is rel without its first segment
		// when the folder's own name leads it.
		if ok, _ := doublestar.Match(r.pattern, rel); ok {
			return true
		}
		if i := strings.Index(rel, "/"); i >= 0 {
			ok, _ := doublestar.Match(r.pattern, rel[i+1:])
			return ok
		}
		return false
	}
	ok, _ := doublestar.Match("**/"+r.pattern, rel)
	return ok
}

// matchAny matches a pattern against the whole name, or against the file name alone when the
// pattern has no slash, so --exclude '*.tmp' works at any depth.
func matchAny(patterns []string, rel string) bool {
	for _, p := range patterns {
		p = strings.TrimPrefix(p, "./")
		if ok, _ := doublestar.Match(p, rel); ok {
			return true
		}
		if !strings.Contains(p, "/") {
			if ok, _ := doublestar.Match(p, path.Base(rel)); ok {
				return true
			}
		}
		if ok, _ := doublestar.Match("**/"+p, rel); ok {
			return true
		}
	}
	return false
}

// HumanBytes formats a size the way the loader prints it.
func HumanBytes(n int64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "kMGTPE"[exp])
}

// ParseSize reads sizes such as 500MB, 2GB or 1048576.
func ParseSize(s string) (int64, error) {
	s = strings.TrimSpace(strings.ToUpper(s))
	if s == "" || s == "0" {
		return 0, nil
	}
	mult := int64(1)
	for _, u := range []struct {
		suffix string
		mult   int64
	}{{"TB", 1e12}, {"GB", 1e9}, {"MB", 1e6}, {"KB", 1e3}, {"B", 1}} {
		if strings.HasSuffix(s, u.suffix) {
			mult = u.mult
			s = strings.TrimSpace(strings.TrimSuffix(s, u.suffix))
			break
		}
	}
	var v float64
	if _, err := fmt.Sscanf(s, "%g", &v); err != nil {
		return 0, fmt.Errorf("can't read size %q (try 500MB or 2GB)", s)
	}
	return int64(v * float64(mult)), nil
}
