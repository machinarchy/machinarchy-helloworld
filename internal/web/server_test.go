package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"runtime"
	"strings"
	"testing"
	"time"
)

func get(t *testing.T, app App, path string) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	NewHandler(app).ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
	return recorder
}

func TestHomePage(t *testing.T) {
	app := App{Host: "web-01", Version: "v1.2.3", Started: time.Now().Add(-90 * time.Second)}
	response := get(t, app, "/")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	if got := response.Header().Get("Content-Type"); !strings.Contains(got, "text/html") {
		t.Fatalf("Content-Type = %q, want HTML", got)
	}
	for _, expected := range []string{
		"<title>Hello from web-01</title>",
		"v1.2.3",
		runtime.Version(),
		runtime.GOOS + "/" + runtime.GOARCH,
		"1 min ",
		app.Started.UTC().Format("2 Jan 2006, 15:04:05") + " UTC",
	} {
		if !strings.Contains(response.Body.String(), expected) {
			t.Errorf("home page does not contain %q", expected)
		}
	}
}

func TestHomePageEscapesTheHostName(t *testing.T) {
	body := get(t, App{Host: "<script>web-01"}, "/").Body.String()

	if strings.Contains(body, "<script>") || !strings.Contains(body, "&lt;script&gt;web-01") {
		t.Fatal("the host name is not escaped")
	}
}

func TestRunning(t *testing.T) {
	for want, d := range map[string]time.Duration{
		"0 s":        300 * time.Millisecond,
		"59 s":       59 * time.Second,
		"1 min 0 s":  time.Minute,
		"3 min 12 s": 3*time.Minute + 12*time.Second,
		"2 h 5 min":  2*time.Hour + 5*time.Minute + 40*time.Second,
		"4 d 3 h":    4*24*time.Hour + 3*time.Hour + 59*time.Minute,
	} {
		if got := running(d); got != want {
			t.Errorf("running(%s) = %q, want %q", d, got, want)
		}
	}
}

func TestAssets(t *testing.T) {
	for path, contentType := range map[string]string{
		"/assets/styles.css":                   "text/css",
		"/assets/favicon.svg":                  "image/svg+xml",
		"/assets/fonts/chakra-petch-600.woff2": "font/woff2",
		"/assets/fonts/figtree-400.woff2":      "font/woff2",
		"/assets/fonts/figtree-600.woff2":      "font/woff2",
		"/assets/fonts/martian-mono-400.woff2": "font/woff2",
	} {
		response := get(t, App{}, path)
		if response.Code != http.StatusOK {
			t.Errorf("%s: status = %d, want %d", path, response.Code, http.StatusOK)
		}
		if got := response.Header().Get("Content-Type"); !strings.HasPrefix(got, contentType) {
			t.Errorf("%s: Content-Type = %q, want %q", path, got, contentType)
		}
	}
}

func TestAssetsAreNotListed(t *testing.T) {
	for _, path := range []string{"/assets/", "/assets/fonts/", "/assets/missing.css"} {
		if response := get(t, App{}, path); response.Code != http.StatusNotFound {
			t.Errorf("%s: status = %d, want %d", path, response.Code, http.StatusNotFound)
		}
	}
	if body := get(t, App{}, "/assets/index.html").Body.String(); strings.Contains(body, "{{") {
		t.Error("the page is served without its facts")
	}
}

func TestHealthEndpoint(t *testing.T) {
	response := get(t, App{}, "/healthz")

	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusOK)
	}
	var body map[string]string
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode health response: %v", err)
	}
	if body["status"] != "ok" || body["service"] != "machinarchy-helloworld" {
		t.Fatalf("unexpected health response: %#v", body)
	}
}

func TestSecurityHeaders(t *testing.T) {
	response := get(t, App{}, "/")

	for header, expected := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
	} {
		if got := response.Header().Get(header); got != expected {
			t.Errorf("%s = %q, want %q", header, got, expected)
		}
	}
	if got := response.Header().Get("Content-Security-Policy"); got == "" {
		t.Error("Content-Security-Policy header is missing")
	}
}

func TestUnknownRoute(t *testing.T) {
	if response := get(t, App{}, "/does-not-exist"); response.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNotFound)
	}
}
