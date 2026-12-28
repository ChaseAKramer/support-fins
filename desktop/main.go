// PrintFins local: serves the bundled Support Fins web app on this computer
// only, opens it in its own window, and quits when that window closes.
package main

import (
	"bytes"
	"embed"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"sync"
	"time"
)

//go:embed all:web
var files embed.FS

// The port stays fixed because browsers store saved settings per address.
const (
	firstPort = 47831
	tries     = 10
	marker    = "printfins-local"
)

// Explicit types: Windows' registry can map .js to text/plain, which stops modules loading.
var types = map[string]string{
	".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8",
	".css": "text/css; charset=utf-8", ".json": "application/json",
	".wasm": "application/wasm", ".svg": "image/svg+xml", ".png": "image/png",
	".stl": "model/stl", ".3mf": "model/3mf", ".txt": "text/plain; charset=utf-8",
}

const aliveScript = `<script>new EventSource('/__alive')</script></body>`

type tracker struct {
	mu   sync.Mutex
	open int
	last time.Time
}

func (t *tracker) add(n int) {
	t.mu.Lock()
	t.open += n
	t.last = time.Now()
	t.mu.Unlock()
}

func (t *tracker) idle() time.Duration {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.open > 0 {
		return 0
	}
	return time.Since(t.last)
}

func handler(t *tracker, host string) http.Handler {
	web, _ := fs.Sub(files, "web")
	index, err := fs.ReadFile(web, "index.html")
	if err != nil {
		panic(err)
	}
	index = bytes.Replace(index, []byte("</body>"), []byte(aliveScript), 1)
	static := http.FileServer(http.FS(web))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host { // refuse other sites that point a name at this port
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		switch r.URL.Path {
		case "/__id":
			io.WriteString(w, marker)
			return
		case "/__alive":
			w.Header().Set("Content-Type", "text/event-stream")
			w.WriteHeader(200)
			w.(http.Flusher).Flush()
			t.add(1)
			defer t.add(-1)
			<-r.Context().Done()
			return
		case "/":
			w.Header().Set("Content-Type", types[".html"])
			w.Write(index)
			return
		}
		if ct := types[path.Ext(r.URL.Path)]; ct != "" {
			w.Header().Set("Content-Type", ct)
		}
		static.ServeHTTP(w, r)
	})
}

func alreadyRunning(addr string) bool {
	c := http.Client{Timeout: time.Second}
	res, err := c.Get("http://" + addr + "/__id")
	if err != nil {
		return false
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 64))
	return string(b) == marker
}

func openWindow(url string) error {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	profile := filepath.Join(dir, "PrintFins", "profile")
	for _, b := range browsers() {
		if _, err := os.Stat(b); err != nil {
			continue
		}
		if exec.Command(b, "--app="+url, "--user-data-dir="+profile, "--no-first-run",
			"--no-default-browser-check", "--window-size=1500,950").Start() == nil {
			return nil
		}
	}
	return openDefault(url)
}

func main() {
	noOpen := os.Getenv("PRINTFINS_NO_OPEN") != ""
	for i := 0; i < tries; i++ {
		addr := "127.0.0.1:" + strconv.Itoa(firstPort+i)
		ln, err := net.Listen("tcp", addr)
		if err != nil {
			if alreadyRunning(addr) {
				openWindow("http://" + addr + "/")
				return
			}
			continue
		}
		t := &tracker{last: time.Now().Add(60 * time.Second)} // allow a slow first start
		go http.Serve(ln, handler(t, addr))
		if !noOpen {
			if err := openWindow("http://" + addr + "/"); err != nil {
				fail(fmt.Sprintf("Could not open a browser window: %v", err))
				return
			}
		}
		for t.idle() < 15*time.Second {
			time.Sleep(time.Second)
		}
		return
	}
	fail("PrintFins could not start because its ports are in use.")
}
