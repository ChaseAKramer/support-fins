package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Updates come from the original project's `live` branch: the version that
// printfins.com itself runs. Only its web app is taken, never the launcher.
var (
	liveChangelog = "https://raw.githubusercontent.com/gittrahan/support-fins/live/web/changelog.json"
	liveZip       = "https://codeload.github.com/gittrahan/support-fins/zip/refs/heads/live"
)

const (
	maxDownload = 200 << 20
	maxUnpacked = 500 << 20
)

var versionRE = regexp.MustCompile(`^\d{1,6}\.\d{1,6}\.\d{1,6}$`)

func dataDir() string {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	return filepath.Join(dir, "PrintFins")
}

func versionsDir() string { return filepath.Join(dataDir(), "versions") }

// versionIn reads the newest release (the last one listed) from a changelog.json.
func versionIn(b []byte) string {
	var c struct {
		Releases []struct {
			Version string `json:"version"`
		} `json:"releases"`
	}
	if json.Unmarshal(b, &c) != nil || len(c.Releases) == 0 {
		return ""
	}
	if v := c.Releases[len(c.Releases)-1].Version; versionRE.MatchString(v) {
		return v
	}
	return ""
}

func versionOf(web fs.FS) string {
	b, err := fs.ReadFile(web, "changelog.json")
	if err != nil {
		return ""
	}
	return versionIn(b)
}

func newer(a, b string) bool {
	if a == "" || b == "" {
		return a != ""
	}
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range x {
		m, _ := strconv.Atoi(x[i])
		n, _ := strconv.Atoi(y[i])
		if m != n {
			return m > n
		}
	}
	return false
}

func complete(web fs.FS) bool {
	for _, f := range []string{"index.html", "app.js", "style.css", "fins.js", "changelog.json"} {
		if _, err := fs.Stat(web, f); err != nil {
			return false
		}
	}
	return true
}

// newestWeb picks the newest downloaded version, or the built-in one, and clears old ones.
func newestWeb(builtin fs.FS) (fs.FS, string) {
	web, version, dir := builtin, versionOf(builtin), ""
	entries, _ := os.ReadDir(versionsDir())
	for _, e := range entries {
		d := filepath.Join(versionsDir(), e.Name())
		if f := os.DirFS(d); complete(f) && versionOf(f) == e.Name() && newer(e.Name(), version) {
			web, version, dir = f, e.Name(), d
		}
	}
	for _, e := range entries {
		if d := filepath.Join(versionsDir(), e.Name()); d != dir {
			os.RemoveAll(d)
		}
	}
	return web, version
}

func get(url string, limit int64, timeout time.Duration) ([]byte, error) {
	res, err := (&http.Client{Timeout: timeout}).Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, errors.New(res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = errors.New("download too large")
	}
	return b, err
}

// fetchUpdate downloads the live version if it is newer than `current`, ready for
// the next start. It returns "" when there is nothing newer.
func fetchUpdate(current string) (string, error) {
	b, err := get(liveChangelog, 10<<20, 20*time.Second)
	if err != nil {
		return "", err
	}
	if !newer(versionIn(b), current) {
		return "", nil
	}
	if b, err = get(liveZip, maxDownload, 10*time.Minute); err != nil {
		return "", err
	}
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(versionsDir(), 0o755); err != nil {
		return "", err
	}
	tmp, err := os.MkdirTemp(versionsDir(), "download-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmp)
	if err := unpackWeb(z, tmp); err != nil {
		return "", err
	}
	web := os.DirFS(tmp)
	version := versionOf(web) // the zip's own, in case a release landed in between
	if !complete(web) || !newer(version, current) {
		return "", errors.New("the download is incomplete")
	}
	return version, os.Rename(tmp, filepath.Join(versionsDir(), version))
}

// unpackWeb writes the archive's <top>/web/ files, and its LICENSE, into dir.
func unpackWeb(z *zip.Reader, dir string) error {
	total := int64(0)
	for _, f := range z.File {
		_, name, _ := strings.Cut(f.Name, "/")
		if name == "LICENSE" {
			name = "LICENSE.txt"
		} else if rest, ok := strings.CutPrefix(name, "web/"); ok {
			name = rest
		} else {
			continue
		}
		if name == "" || !f.Mode().IsRegular() {
			continue
		}
		if !filepath.IsLocal(filepath.FromSlash(name)) {
			return fmt.Errorf("unsafe path %q", f.Name)
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(io.LimitReader(r, maxUnpacked-total+1))
		r.Close()
		if err != nil {
			return err
		}
		if total += int64(len(b)); total > maxUnpacked {
			return errors.New("the download unpacks too large")
		}
		to := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(to, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
