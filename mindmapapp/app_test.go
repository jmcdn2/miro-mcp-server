package mindmapapp

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fetch(method, path string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	Handler().ServeHTTP(w, httptest.NewRequest(method, path, nil))
	return w
}

func TestHandlerServesApp(t *testing.T) {
	for path, want := range map[string]string{
		Path:                 "text/html",
		Path + "index.html":  "text/html",
		Path + "app.mjs":     "text/javascript",
		Path + "mindmap.mjs": "text/javascript",
	} {
		w := fetch(http.MethodGet, path)
		if w.Code != http.StatusOK || !strings.HasPrefix(w.Header().Get("Content-Type"), want) || w.Body.Len() == 0 {
			t.Errorf("%s: code %d, type %q, %d bytes", path, w.Code, w.Header().Get("Content-Type"), w.Body.Len())
		}
		csp := w.Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "default-src 'none'") || !strings.Contains(csp, "frame-ancestors https://miro.com") {
			t.Errorf("%s: weak policy %q", path, csp)
		}
	}
}

func TestHandlerServesNothingElse(t *testing.T) {
	for _, path := range []string{"mindmap.test.mjs", "../app.go", "static/index.html", "x"} {
		if w := fetch(http.MethodGet, Path+path); w.Code != http.StatusNotFound {
			t.Errorf("%s: code %d, want 404", path, w.Code)
		}
	}
	if w := fetch(http.MethodPost, Path); w.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST: code %d, want 405", w.Code)
	}
}
