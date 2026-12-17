package webui

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func get(t *testing.T, h http.Handler, method, target string) *http.Response {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, target, nil))
	return rec.Result()
}

func body(t *testing.T, resp *http.Response) string {
	t.Helper()
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(raw)
}

func TestSPAHandlerServesAssetsAndFallsBackToIndex(t *testing.T) {
	files := fstest.MapFS{
		"index.html":        {Data: []byte("<html>spa-index</html>")},
		"favicon.svg":       {Data: []byte("<svg/>")},
		"assets/app-123.js": {Data: []byte("console.log('app')")},
	}
	h := NewHandler(files)

	// Root and client-side routes return index.html without caching.
	for _, target := range []string{"/", "/presupuesto", "/movimientos?month=2026-12"} {
		resp := get(t, h, http.MethodGet, target)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("%s: want 200, got %d", target, resp.StatusCode)
		}
		if cc := resp.Header.Get("Cache-Control"); cc != "no-cache" {
			t.Errorf("%s: want Cache-Control no-cache, got %q", target, cc)
		}
		if b := body(t, resp); !strings.Contains(b, "spa-index") {
			t.Errorf("%s: expected index.html, got %q", target, b)
		}
	}

	// Fingerprinted assets are served with immutable caching.
	resp := get(t, h, http.MethodGet, "/assets/app-123.js")
	if resp.StatusCode != http.StatusOK || !strings.Contains(resp.Header.Get("Cache-Control"), "immutable") {
		t.Fatalf("asset: want 200 + immutable cache, got %d %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	if b := body(t, resp); !strings.Contains(b, "console.log") {
		t.Errorf("asset body mismatch: %q", b)
	}

	// Missing files with an extension are real 404s, not the SPA.
	if resp := get(t, h, http.MethodGet, "/assets/missing.js"); resp.StatusCode != http.StatusNotFound {
		t.Errorf("missing asset: want 404, got %d", resp.StatusCode)
	}

	// Unknown API routes answer JSON, never HTML.
	resp = get(t, h, http.MethodGet, "/api/unknown")
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(resp.Header.Get("Content-Type"), "application/json") {
		t.Errorf("unknown api: want JSON 404, got %d %q", resp.StatusCode, resp.Header.Get("Content-Type"))
	}

	// Non-GET methods outside the API are rejected.
	if resp := get(t, h, http.MethodPost, "/presupuesto"); resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("POST page: want 405, got %d", resp.StatusCode)
	}
}

func TestSPAHandlerPlaceholderWithoutBuild(t *testing.T) {
	h := NewHandler(fstest.MapFS{".gitkeep": {Data: []byte{}}})
	resp := get(t, h, http.MethodGet, "/")
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("want 503 placeholder, got %d", resp.StatusCode)
	}
	if b := body(t, resp); !strings.Contains(b, "make build-web") {
		t.Errorf("placeholder should explain how to build the frontend, got %q", b)
	}
}

func TestEmbeddedHandlerInitializes(t *testing.T) {
	// The real embed must always be loadable (dist/.gitkeep is tracked).
	if Handler() == nil {
		t.Fatal("Handler() returned nil")
	}
}
