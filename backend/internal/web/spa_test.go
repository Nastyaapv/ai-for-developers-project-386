package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSPAHandler(t *testing.T) {
	staticDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(staticDir, "assets"), 0o755); err != nil {
		t.Fatalf("mkdir assets: %v", err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "index.html"), []byte("<html>app</html>"), 0o644); err != nil {
		t.Fatalf("write index: %v", err)
	}
	if err := os.WriteFile(filepath.Join(staticDir, "assets", "app.js"), []byte("console.log('ok')"), 0o644); err != nil {
		t.Fatalf("write asset: %v", err)
	}

	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"path":"` + r.URL.Path + `"}`))
	})
	handler, err := NewHandler(api, staticDir)
	if err != nil {
		t.Fatalf("new handler: %v", err)
	}

	cases := []struct {
		name        string
		path        string
		wantStatus  int
		wantBody    string
		wantContent string
	}{
		{name: "root", path: "/", wantStatus: http.StatusOK, wantBody: "<html>app</html>", wantContent: "text/html"},
		{name: "spa route", path: "/booking", wantStatus: http.StatusOK, wantBody: "<html>app</html>", wantContent: "text/html"},
		{name: "admin route", path: "/admin", wantStatus: http.StatusOK, wantBody: "<html>app</html>", wantContent: "text/html"},
		{name: "asset", path: "/assets/app.js", wantStatus: http.StatusOK, wantBody: "console.log('ok')", wantContent: "text/javascript"},
		{name: "missing asset", path: "/assets/missing.js", wantStatus: http.StatusNotFound, wantContent: "text/plain"},
		{name: "health", path: "/health", wantStatus: http.StatusOK, wantBody: `{"path":"/health"}`, wantContent: "application/json"},
		{name: "api", path: "/api/event-types", wantStatus: http.StatusOK, wantBody: `{"path":"/api/event-types"}`, wantContent: "application/json"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tc.path, nil)
			handler.ServeHTTP(rec, req)

			if rec.Code != tc.wantStatus {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantBody != "" && rec.Body.String() != tc.wantBody {
				t.Fatalf("body = %q, want %q", rec.Body.String(), tc.wantBody)
			}
			if got := rec.Header().Get("Content-Type"); got != "" && !strings.Contains(got, tc.wantContent) {
				t.Fatalf("content-type = %q, want prefix %q", got, tc.wantContent)
			}
		})
	}

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/booking", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("POST /booking status = %d, want 405", rec.Code)
	}

	if _, err := NewHandler(api, filepath.Join(staticDir, "missing")); err == nil {
		t.Fatalf("missing static dir should fail")
	}
}
