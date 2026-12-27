package tree

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Identity is who requests are made as: the API key's organization and project (GET /me).
type Identity struct {
	OrgID       string `json:"org_id"`
	OrgName     string `json:"org_name,omitempty"`
	ProjectID   string `json:"project_id,omitempty"`
	ProjectName string `json:"project_name,omitempty"`
}

// Label is "Acme / Production", or "" when the names are unknown.
func (i Identity) Label() string {
	switch {
	case i.OrgName != "" && i.ProjectName != "":
		return i.OrgName + " / " + i.ProjectName
	case i.ProjectName != "":
		return i.ProjectName
	default:
		return i.OrgName
	}
}

// identityTTL is how long a key's identity is kept on disk. A key never changes project; names
// rarely change. missingTTL is how long an API without GET /me is remembered as such, so commands
// don't ask it again each time.
const (
	identityTTL = 24 * time.Hour
	missingTTL  = time.Hour
)

// errNoMe is fetchMe's error when the API has no GET /me.
var errNoMe = errors.New("GET /me: not found")

// Me returns the API key's identity, from a cache on disk when it is fresh, else from GET /me.
// It returns false when neither has it, such as when the API can't be reached. Call it after the
// root command has configured the API (Configure).
func Me(ctx context.Context) (Identity, bool) {
	if baseURL == "" || len(headers) == 0 {
		return Identity{}, false
	}
	path := identityCachePath()
	if path != "" {
		if b, err := os.ReadFile(path); err == nil {
			var c struct {
				Identity
				At      time.Time `json:"at"`
				Missing bool      `json:"missing,omitempty"`
			}
			if json.Unmarshal(b, &c) == nil {
				if c.Missing && time.Since(c.At) < missingTTL {
					return Identity{}, false
				}
				if time.Since(c.At) < identityTTL && c.OrgID != "" {
					return c.Identity, true
				}
			}
		}
	}
	id, err := fetchMe(ctx)
	if errors.Is(err, errNoMe) {
		saveIdentity(path, Identity{}, true)
	}
	if err != nil {
		return Identity{}, false
	}
	if id.OrgName != "" {
		saveIdentity(path, id, false)
	}
	return id, true
}

func saveIdentity(path string, id Identity, missing bool) {
	if path == "" {
		return
	}
	b, _ := json.Marshal(struct {
		Identity
		At      time.Time `json:"at"`
		Missing bool      `json:"missing,omitempty"`
	}{id, time.Now(), missing})
	if os.MkdirAll(filepath.Dir(path), 0o700) == nil {
		_ = os.WriteFile(path, b, 0o600)
	}
}

func fetchMe(ctx context.Context) (Identity, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/me", nil)
	if err != nil {
		return Identity{}, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return Identity{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Identity{}, errNoMe
	}
	if resp.StatusCode != http.StatusOK {
		return Identity{}, fmt.Errorf("GET /me: %s", resp.Status)
	}
	var body struct {
		Organization struct {
			ID   string  `json:"id"`
			Name *string `json:"name"`
		} `json:"organization"`
		Project *struct {
			ID   string  `json:"id"`
			Name *string `json:"name"`
		} `json:"project"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Identity{}, err
	}
	id := Identity{OrgID: body.Organization.ID}
	if body.Organization.Name != nil {
		id.OrgName = *body.Organization.Name
	}
	if body.Project != nil {
		id.ProjectID = body.Project.ID
		if body.Project.Name != nil {
			id.ProjectName = *body.Project.Name
		}
	}
	return id, nil
}

// identityCachePath is a file per API address and credential, named by their hash so the key
// itself is never written. "" when there is no credential or no home directory.
func identityCachePath() string {
	var cred []string
	for k, v := range headers {
		cred = append(cred, k+"="+v)
	}
	if len(cred) == 0 {
		return ""
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return ""
	}
	sum := sha256.Sum256([]byte(baseURL + "\n" + strings.Join(sortedStrings(cred), "\n")))
	return filepath.Join(dir, "meibel", "identity-"+hex.EncodeToString(sum[:8])+".json")
}

func sortedStrings(s []string) []string {
	out := append([]string(nil), s...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
