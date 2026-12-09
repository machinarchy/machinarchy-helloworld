package web

import (
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
)

//go:embed assets/*
var embeddedAssets embed.FS

// NewHandler builds the small public HTTP surface for the Hello World app.
func NewHandler() http.Handler {
	staticFiles, err := fs.Sub(embeddedAssets, "assets")
	if err != nil {
		panic("web assets are missing: " + err.Error())
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, embeddedAssets, "assets/index.html")
	})
	mux.Handle("GET /assets/", http.StripPrefix("/assets/", http.FileServer(http.FS(staticFiles))))
	mux.HandleFunc("GET /healthz", healthHandler)

	return securityHeaders(mux)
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
