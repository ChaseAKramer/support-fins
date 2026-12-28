package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func changelog(v string) string { return `{"releases":[{"version":"0.0.1"},{"version":"` + v + `"}]}` }

func builtin(t *testing.T) *zip.Reader {
	z, err := zip.NewReader(bytes.NewReader(webZip), int64(len(webZip)))
	if err != nil {
		t.Fatal(err)
	}
	return z
}

func serve(t *testing.T, version string, extra map[string]string) {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	files := map[string]string{"web/index.html": "<body></body>", "web/app.js": "", "web/style.css": "", "web/fins.js": "",
		"web/changelog.json": changelog(version), "LICENSE": "MIT", "tests/no.js": "x"}
	for k, v := range extra {
		files[k] = v
	}
	for k, v := range files {
		w, _ := z.Create("support-fins-live/" + k)
		w.Write([]byte(v))
	}
	z.Close()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/zip" {
			w.Write(buf.Bytes())
		} else {
			w.Write([]byte(changelog(version)))
		}
	}))
	t.Cleanup(s.Close)
	liveChangelog, liveZip = s.URL+"/log", s.URL+"/zip"
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LocalAppData", t.TempDir())
}

func TestUpdate(t *testing.T) {
	serve(t, "99.0.0", nil)
	_, now := newestWeb(builtin(t))
	if now == "" {
		t.Fatal("no built-in version")
	}
	if v, err := fetchUpdate(now); v != "99.0.0" || err != nil {
		t.Fatal(v, err)
	}
	if _, v := newestWeb(builtin(t)); v != "99.0.0" {
		t.Fatal("update not used:", v)
	}
	if _, err := os.Stat(filepath.Join(versionsDir(), "99.0.0", "no.js")); err == nil {
		t.Fatal("unpacked more than web/")
	}
	if v, err := fetchUpdate("99.0.0"); v != "" || err != nil {
		t.Fatal("same version downloaded again", v, err)
	}
}

func TestUnsafeAndOlder(t *testing.T) {
	serve(t, "99.0.0", map[string]string{"web/../../evil.js": "x"})
	if _, err := fetchUpdate("1.0.0"); err == nil {
		t.Fatal("unsafe path accepted")
	}
	serve(t, "1.0.9", nil)
	if v, _ := fetchUpdate("1.0.10"); v != "" {
		t.Fatal("went back to", v)
	}
}

func TestPatch(t *testing.T) {
	b, _ := fs.ReadFile(builtin(t), patchedFile)
	out, err := applyPatch(string(b), fillPatch)
	if err != nil || !strings.Contains(out, "function laneOrder") {
		t.Fatal(err)
	}
	if _, err := applyPatch("something else", fillPatch); err == nil {
		t.Fatal("patched an unknown file")
	}
}
