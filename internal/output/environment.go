package output

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"golang.org/x/term"
)

// EnvironmentName names the API environment baseURL points at, or "" when it is the production
// API (defaultURL) or unset: "dev" for api.dev.example.com beside api.example.com, "local" for
// localhost, else the host.
func EnvironmentName(baseURL, defaultURL string) string {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" || base == strings.TrimRight(defaultURL, "/") {
		return ""
	}
	u, err := url.Parse(base)
	if err != nil || u.Hostname() == "" {
		return base
	}
	host := u.Hostname()
	if host == "localhost" || strings.HasPrefix(host, "127.") || host == "::1" {
		return "local"
	}
	if d, err := url.Parse(defaultURL); err == nil {
		// api.meibel.ai → api.dev.meibel.ai: the label between is the environment.
		if first, rest, ok := strings.Cut(d.Hostname(), "."); ok {
			if mid, ok := strings.CutPrefix(host, first+"."); ok {
				if env, ok := strings.CutSuffix(mid, "."+rest); ok && env != "" && !strings.Contains(env, ".") {
					return env
				}
			}
		}
	}
	return host
}

// PrintEnvironment marks, on the terminal, that commands are going to an API other than
// production: one line on stderr, so it never mixes into output a script reads. It names the
// organization and project when project returns them ("Acme / Production"), else the API host. It
// prints nothing for production, or when stderr is not a terminal; project is only called when
// the line is printed.
func PrintEnvironment(baseURL, defaultURL string, project func() string) {
	name := EnvironmentName(baseURL, defaultURL)
	if name == "" || !term.IsTerminal(int(os.Stderr.Fd())) {
		return
	}
	line := Styles.Warning.Render("● " + name)
	label := ""
	if project != nil {
		label = project()
	}
	if label == "" {
		if u, err := url.Parse(baseURL); err == nil && u.Hostname() != "" && u.Hostname() != name {
			label = u.Hostname()
		}
	}
	if label != "" {
		line += Styles.Muted.Render(" · " + label)
	}
	fmt.Fprintln(os.Stderr, line)
}
