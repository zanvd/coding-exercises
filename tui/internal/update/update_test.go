package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"go.yaml.in/yaml/v3"
)

func TestParseRepo(t *testing.T) {
	tests := []struct {
		repo    string
		want    Repo
		wantErr bool
	}{
		{repo: "https://github.com/zanvd/coding-exercises", want: Repo{"zanvd", "coding-exercises"}},
		{repo: "https://github.com/zanvd/coding-exercises/", want: Repo{"zanvd", "coding-exercises"}},
		{repo: "https://github.com/zanvd/coding-exercises.git", want: Repo{"zanvd", "coding-exercises"}},
		{repo: "https://github.com/zanvd/coding-exercises.git/", want: Repo{"zanvd", "coding-exercises"}},
		{repo: "https://github.com/a/b.c", want: Repo{"a", "b.c"}},
		{repo: "http://github.com/a/b", wantErr: true},
		{repo: "https://gitlab.com/a/b", wantErr: true},
		{repo: "github.com/a/b", wantErr: true},
		{repo: "https://github.com/a", wantErr: true},
		{repo: "https://github.com/a/", wantErr: true},
		{repo: "https://github.com//b", wantErr: true},
		{repo: "https://github.com/a/b/c", wantErr: true},
		{repo: "https://github.com/a/b/tree/main", wantErr: true},
		{repo: "https://github.com/a.b/c", wantErr: true},
		{repo: "https://github.com/a/.git", wantErr: true},
		{repo: "https://github.com/a/.hidden", wantErr: true},
		{repo: "https://github.com/a/b.git.git", want: Repo{"a", "b.git"}},
		{repo: "", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.repo, func(t *testing.T) {
			got, err := ParseRepo(tt.repo)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseRepo(%q) error = %v; wantErr %v", tt.repo, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseRepo(%q) = %v; want %v", tt.repo, got, tt.want)
			}
		})
	}
}

func TestAssetName(t *testing.T) {
	tests := []struct{ goos, goarch, want string }{
		{"linux", "amd64", "exercises_linux_amd64"},
		{"linux", "arm64", "exercises_linux_arm64"},
		{"darwin", "amd64", "exercises_darwin_amd64"},
		{"darwin", "arm64", "exercises_darwin_arm64"},
	}
	for _, tt := range tests {
		if got := AssetName(tt.goos, tt.goarch); got != tt.want {
			t.Errorf("AssetName(%q, %q) = %q; want %q", tt.goos, tt.goarch, got, tt.want)
		}
	}
}

func TestLatest(t *testing.T) {
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		fmt.Fprint(w, `{
			"tag_name": "v1.2.3",
			"html_url": "https://github.com/o/n/releases/tag/v1.2.3",
			"assets": [
				{"name": "exercises_linux_amd64", "browser_download_url": "https://dl/bin"},
				{"name": "checksums.txt", "browser_download_url": "https://dl/sums"}
			]
		}`)
	}))
	defer srv.Close()

	c := &Client{API: srv.URL}
	got, err := c.Latest(t.Context(), Repo{"o", "n"})
	if err != nil {
		t.Fatal(err)
	}
	want := Release{
		Tag: "v1.2.3",
		URL: "https://github.com/o/n/releases/tag/v1.2.3",
		Assets: map[string]string{
			"exercises_linux_amd64": "https://dl/bin",
			"checksums.txt":         "https://dl/sums",
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("release mismatch (-want +got):\n%s", diff)
	}
	if want := "/repos/o/n/releases/latest"; path != want {
		t.Errorf("requested %q; want %q", path, want)
	}
}

func TestLatestErrors(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		wantIs  error
	}{
		{
			name: "rate limited with 403",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-RateLimit-Remaining", "0")
				w.WriteHeader(403)
			},
			wantIs: ErrRateLimited,
		},
		{
			name:    "rate limited with 429",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) },
			wantIs:  ErrRateLimited,
		},
		{
			name:    "plain 403 is not a rate limit",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(403) },
		},
		{
			name:    "no releases",
			handler: func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(404) },
		},
		{
			name:    "malformed body",
			handler: func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "not json") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(tt.handler)
			defer srv.Close()
			_, err := (&Client{API: srv.URL}).Latest(t.Context(), Repo{"o", "n"})
			if err == nil {
				t.Fatal("expected an error")
			}
			if tt.wantIs != nil && !errors.Is(err, tt.wantIs) {
				t.Errorf("error = %v; want %v", err, tt.wantIs)
			}
			if tt.wantIs == nil && errors.Is(err, ErrRateLimited) {
				t.Errorf("error = %v; must not be a rate limit", err)
			}
		})
	}
}

func TestLatestOffline(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	api := srv.URL
	srv.Close()
	_, err := (&Client{API: api}).Latest(t.Context(), Repo{"o", "n"})
	if !errors.Is(err, ErrOffline) {
		t.Errorf("error = %v; want ErrOffline", err)
	}
}

func TestLatestCancelled(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := (&Client{API: srv.URL}).Latest(ctx, Repo{"o", "n"})
	if !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v; want context.Canceled", err)
	}
}

// release serves the given binary and checksums.txt content and returns a Release pointing at them.
func release(t *testing.T, binary []byte, sums string) Release {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/bin", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(binary) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, sums) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return Release{
		Tag: "v2.0.0",
		Assets: map[string]string{
			"exercises_linux_amd64": srv.URL + "/bin",
			"checksums.txt":         srv.URL + "/sums",
		},
	}
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// installTarget writes an old binary into a temp dir and returns its path.
func installTarget(t *testing.T) string {
	t.Helper()
	dest := filepath.Join(t.TempDir(), "exercises")
	if err := os.WriteFile(dest, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	return dest
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Errorf("%s = %q; want %q", path, got, want)
	}
}

// assertNoTemp checks that no temp file is left next to the binary.
func assertNoTemp(t *testing.T, dest string) {
	t.Helper()
	entries, err := os.ReadDir(filepath.Dir(dest))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("directory holds %d entries; want only the binary", len(entries))
	}
}

func TestInstall(t *testing.T) {
	bin := []byte("new binary")
	sums := fmt.Sprintf("%s  exercises_darwin_arm64\n%s  exercises_linux_amd64\n", sha([]byte("x")), sha(bin))
	rel := release(t, bin, sums)
	dest := installTarget(t)

	if err := (&Client{}).Install(t.Context(), rel, "linux", "amd64", dest); err != nil {
		t.Fatal(err)
	}
	assertContent(t, dest, "new binary")
	if got := perm(t, dest); got != 0o755 {
		t.Errorf("mode = %v; want 0755", got)
	}
	assertNoTemp(t, dest)
}

func TestInstallBinaryModeChecksumLine(t *testing.T) {
	bin := []byte("new binary")
	rel := release(t, bin, sha(bin)+" *exercises_linux_amd64\n")
	dest := installTarget(t)
	if err := (&Client{}).Install(t.Context(), rel, "linux", "amd64", dest); err != nil {
		t.Fatal(err)
	}
	assertContent(t, dest, "new binary")
}

func TestInstallFailureKeepsBinary(t *testing.T) {
	bin := []byte("new binary")
	tests := []struct {
		name   string
		rel    func() Release
		wantIs error
	}{
		{
			name:   "checksum mismatch",
			rel:    func() Release { return release(t, bin, sha([]byte("something else"))+"  exercises_linux_amd64\n") },
			wantIs: ErrChecksum,
		},
		{
			name:   "no checksum line for the platform",
			rel:    func() Release { return release(t, bin, sha(bin)+"  exercises_darwin_arm64\n") },
			wantIs: ErrNoAsset,
		},
		{
			name: "no binary asset for the platform",
			rel: func() Release {
				r := release(t, bin, sha(bin)+"  exercises_linux_amd64\n")
				delete(r.Assets, "exercises_linux_amd64")
				return r
			},
			wantIs: ErrNoAsset,
		},
		{
			name: "no checksums asset",
			rel: func() Release {
				r := release(t, bin, "")
				delete(r.Assets, "checksums.txt")
				return r
			},
			wantIs: ErrNoAsset,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dest := installTarget(t)
			err := (&Client{}).Install(t.Context(), tt.rel(), "linux", "amd64", dest)
			if !errors.Is(err, tt.wantIs) {
				t.Errorf("error = %v; want %v", err, tt.wantIs)
			}
			assertContent(t, dest, "old")
			assertNoTemp(t, dest)
		})
	}
}

// brokenBinaryRelease serves a valid checksums.txt for bin, but a /bin handler that is given by the test.
func brokenBinaryRelease(t *testing.T, bin []byte, binHandler http.HandlerFunc) Release {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/bin", binHandler)
	mux.HandleFunc("/sums", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprintf(w, "%s  exercises_linux_amd64\n", sha(bin))
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return Release{Assets: map[string]string{
		"exercises_linux_amd64": srv.URL + "/bin",
		"checksums.txt":         srv.URL + "/sums",
	}}
}

func TestInstallBinaryDownloadFails(t *testing.T) {
	bin := []byte("new binary")
	rel := brokenBinaryRelease(t, bin, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	dest := installTarget(t)

	if err := (&Client{}).Install(t.Context(), rel, "linux", "amd64", dest); err == nil {
		t.Fatal("expected an error")
	}
	assertContent(t, dest, "old")
	assertNoTemp(t, dest)
}

func TestInstallCutOffDownload(t *testing.T) {
	bin := []byte("new binary")
	// Declares more bytes than it sends, so the server drops the connection mid-body.
	rel := brokenBinaryRelease(t, bin, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(bin)))
		_, _ = w.Write(bin[:4])
	})
	dest := installTarget(t)

	if err := (&Client{}).Install(t.Context(), rel, "linux", "amd64", dest); err == nil {
		t.Fatal("expected an error")
	}
	assertContent(t, dest, "old")
	assertNoTemp(t, dest)
}

func TestInstallNoPermission(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	bin := []byte("new binary")
	rel := release(t, bin, sha(bin)+"  exercises_linux_amd64\n")
	dest := installTarget(t)
	dir := filepath.Dir(dest)
	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	err := (&Client{}).Install(t.Context(), rel, "linux", "amd64", dest)
	if !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("error = %v; want a permission error", err)
	}
	if !strings.Contains(err.Error(), "make install") {
		t.Errorf("error = %q; want a hint to use make install", err)
	}
	assertContent(t, dest, "old")
}

func perm(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

func TestRepo_UnmarshalYAML(t *testing.T) {
	var got struct {
		Repo Repo `yaml:"repo"`
	}
	if err := yaml.Unmarshal([]byte("repo: https://github.com/zanvd/coding-exercises\n"), &got); err != nil {
		t.Fatal(err)
	}
	if want := (Repo{"zanvd", "coding-exercises"}); got.Repo != want {
		t.Errorf("got %v, want %v", got.Repo, want)
	}
}

func TestRepo_UnmarshalYAML_Errors(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		wantErr string // a substring, or "" for any error
	}{
		{
			name:    "invalid URL names its line",
			data:    "\nrepo: https://gitlab.com/a/b\n",
			wantErr: "line 2: invalid repository URL",
		},
		{name: "not a string", data: "repo: [a, b]\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got struct {
				Repo Repo `yaml:"repo"`
			}
			err := yaml.Unmarshal([]byte(tt.data), &got)
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("got %v, want an error containing %q", err, tt.wantErr)
			}
		})
	}
}
