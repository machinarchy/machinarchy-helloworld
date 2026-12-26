package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"runtime"
	"strings"
	"time"
)

//go:embed assets/*
var embeddedAssets embed.FS

// App is what the page says about the copy that answered. All of it is real, so
// the page shows which host was reached and which version runs there.
type App struct {
	Host    string
	Version string
	Started time.Time
}

// NewHandler builds the small public HTTP surface for the Hello World app.
func NewHandler(app App) http.Handler {
	staticFiles, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		panic("web assets are missing: " + err.Error())
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", homeHandler(app))
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", assetsHandler(staticFiles)))
	mux.HandleFunc("GET /healthz", healthHandler)

	return securityHeaders(mux)
}

// homeHandler fills in the page for every request: how long the app runs
// changes, and a page from a cache would show an old answer.
func homeHandler(app App) http.HandlerFunc {
	page := template.Must(template.ParseFS(embeddedAssets, "assets/index.html"))

	return func(w http.ResponseWriter, _ *http.Request) {
		started := app.Started.UTC()
		var body bytes.Buffer
		if err := page.Execute(&body, map[string]string{
			"Host":    app.Host,
			"Version": app.Version,
			"Go":      runtime.Version(),
			"System":  runtime.GOOS + "/" + runtime.GOARCH,
			"Running": running(time.Since(started)),
			"Started": started.Format("2 Jan 2006, 15:04:05"),
			"Stamp":   started.Format(time.RFC3339),
		}); err != nil {
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		// The client may have gone away; there is nothing useful left to do.
		if _, err := w.Write(body.Bytes()); err != nil {
			return
		}
	}
}

// running says how long the app runs, in the two units that matter: "3 min 12 s".
func running(d time.Duration) string {
	seconds := int(d.Seconds())
	minutes, hours, days := seconds/60, seconds/3600, seconds/86400
	switch {
	case days > 0:
		return fmt.Sprintf("%d d %d h", days, hours%24)
	case hours > 0:
		return fmt.Sprintf("%d h %d min", hours, minutes%60)
	case minutes > 0:
		return fmt.Sprintf("%d min %d s", minutes, seconds%60)
	default:
		return fmt.Sprintf("%d s", seconds)
	}
}

// assetsHandler serves the embedded files, but no list of them: a folder is
// "not found", and so is the page, which only the home handler can fill in.
func assetsHandler(files fs.FS) http.Handler {
	server := http.FileServer(http.FS(files))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "" || strings.HasSuffix(r.URL.Path, "/") {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "fonts/") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		server.ServeHTTP(w, r)
	})
}

func healthHandler(w http.ResponseWriter, _ *http.Request) {
	body, err := json.Marshal(map[string]string{
		"service": "machinarchy-helloworld",
		"status":  "ok",
	})
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	// The client may have gone away; there is nothing useful left to do.
	if _, err := w.Write(append(body, '\n')); err != nil {
		return
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self'; object-src 'none'; base-uri 'self'; frame-ancestors 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		next.ServeHTTP(w, r)
	})
}
