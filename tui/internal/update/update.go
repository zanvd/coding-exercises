// Package update checks GitHub for a newer release of the TUI and installs it over the running binary.
//
// It relies on the release contract: assets named exercises_<os>_<arch> plus a checksums.txt in sha256sum format.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"exercise-tui/internal/store"

	"go.yaml.in/yaml/v3"
)

const (
	defaultAPI     = "https://api.github.com"
	githubPrefix   = "https://github.com/"
	checksumsAsset = "checksums.txt"
	binaryMode     = 0o755
	maxChecksums   = 1 << 20 // checksums.txt is a few lines; anything bigger is not ours
)

var (
	// ErrRateLimited means GitHub refused the request because of its rate limit.
	ErrRateLimited = errors.New("GitHub API rate limit exceeded, try again later")
	// ErrNoAsset means the release has no file for this platform, or no checksums.txt.
	ErrNoAsset = errors.New("release asset not found")
	// ErrChecksum means the downloaded binary does not match its published checksum.
	ErrChecksum = errors.New("checksum mismatch")
	// ErrOffline means GitHub could not be reached: no network, DNS failure, a timeout or a dropped connection. The
	// underlying error is wrapped too, so errors.Is(err, context.Canceled) still works.
	ErrOffline = errors.New("cannot reach GitHub")
)

// Release is a GitHub release.
type Release struct {
	Tag    string            // such as v1.2.0
	URL    string            // the release page
	Assets map[string]string // download URL by asset name
}

// Client talks to the GitHub API. The zero value works: it uses http.DefaultClient and the public API.
type Client struct {
	HTTP *http.Client // nil for http.DefaultClient
	API  string       // base URL of the API, empty for GitHub's. Tests point it at a local server.
}

// Repo is a GitHub repository.
type Repo struct {
	Owner, Name string
}

// IsZero reports whether r is unset, which means updates aren't configured.
func (r Repo) IsZero() bool { return r == Repo{} }

// URL returns the address of the repository's page.
func (r Repo) URL() string { return githubPrefix + r.Owner + "/" + r.Name }

// repoRe is the one definition of a valid repository URL. scripts/install.sh repeats it in sed.
var repoRe = regexp.MustCompile(`^https://github\.com/([A-Za-z0-9-]+)/([A-Za-z0-9_-][A-Za-z0-9._-]*)$`)

// ParseRepo parses a GitHub repository URL, https://github.com/<owner>/<name>. A trailing / or .git is stripped.
// Another provider would also require changes in the rest of this package, since it uses the GitHub API.
func ParseRepo(url string) (Repo, error) {
	m := repoRe.FindStringSubmatch(strings.TrimSuffix(strings.TrimSuffix(url, "/"), ".git"))
	if m == nil {
		return Repo{}, fmt.Errorf("invalid repository URL %q, want %s<owner>/<name>", url, githubPrefix)
	}
	return Repo{Owner: m[1], Name: m[2]}, nil
}

// UnmarshalYAML parses the repository URL, so that an invalid one is an error with the line it is on.
func (r *Repo) UnmarshalYAML(node *yaml.Node) error {
	var raw string
	if err := node.Decode(&raw); err != nil {
		return err
	}
	parsed, err := ParseRepo(raw)
	if err != nil {
		return fmt.Errorf("line %d: %w", node.Line, err)
	}
	*r = parsed
	return nil
}

// AssetName returns the name of the release asset that holds the binary for a platform.
func AssetName(goos, goarch string) string {
	return "exercises_" + goos + "_" + goarch
}

// Executable returns the path of the running binary with symlinks resolved, which is the file Install should replace.
func Executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// Latest returns the latest release of repo. Network failures wrap ErrOffline, and ErrRateLimited is returned when
// GitHub refuses for that reason.
func (c *Client) Latest(ctx context.Context, repo Repo) (Release, error) {
	api := c.API
	if api == "" {
		api = defaultAPI
	}
	resp, err := c.get(ctx, fmt.Sprintf("%s/repos/%s/%s/releases/latest", api, repo.Owner, repo.Name))
	if err != nil {
		return Release{}, err
	}
	defer resp.Body.Close()

	var body struct {
		TagName string `json:"tag_name"`
		HTMLURL string `json:"html_url"`
		Assets  []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return Release{}, fmt.Errorf("decode release: %w", err)
	}
	rel := Release{Tag: body.TagName, URL: body.HTMLURL, Assets: make(map[string]string, len(body.Assets))}
	for _, a := range body.Assets {
		rel.Assets[a.Name] = a.URL
	}
	return rel, nil
}

// Install downloads the binary of rel for the platform and writes it to dest with an atomic replace, so a running
// binary can be the destination. The download is checked against the release's checksums.txt before anything is
// renamed, so a mismatch (ErrChecksum) leaves dest untouched. A missing asset is ErrNoAsset.
func (c *Client) Install(ctx context.Context, rel Release, goos, goarch, dest string) error {
	name := AssetName(goos, goarch)
	binURL, ok := rel.Assets[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoAsset, name)
	}
	sumsURL, ok := rel.Assets[checksumsAsset]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNoAsset, checksumsAsset)
	}

	want, err := c.checksum(ctx, sumsURL, name)
	if err != nil {
		return err
	}

	resp, err := c.get(ctx, binURL)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// The checksum is verified inside fill, before WriteAtomic renames anything: on mismatch the temp file is removed.
	err = store.WriteAtomic(dest, binaryMode, func(w io.Writer) error {
		h := sha256.New()
		if _, err := io.Copy(io.MultiWriter(w, h), resp.Body); err != nil {
			return err
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			return fmt.Errorf("%w for %s: got %s, want %s", ErrChecksum, name, got, want)
		}
		return nil
	})
	if errors.Is(err, fs.ErrPermission) {
		return fmt.Errorf("no permission to replace %s, try make install: %w", dest, err)
	}
	return err
}

func (c *Client) checksum(ctx context.Context, url, asset string) (string, error) {
	resp, err := c.get(ctx, url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxChecksums))
	if err != nil {
		return "", err
	}
	for line := range strings.Lines(string(data)) {
		// sha256sum format: "<hex>  <name>", with a "*" before the name in binary mode.
		fields := strings.Fields(line)
		if len(fields) == 2 && strings.TrimPrefix(fields[1], "*") == asset {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("%w: no checksum for %s", ErrNoAsset, asset)
}

// get issues a GET and returns the response for a 200. Any other status is an error and the body is closed. The caller
// closes the body otherwise.
func (c *Client) get(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	hc := c.HTTP
	if hc == nil {
		hc = http.DefaultClient
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOffline, err)
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	_ = resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusForbidden && resp.Header.Get("X-RateLimit-Remaining") == "0" {
		return nil, ErrRateLimited
	}
	return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
}
