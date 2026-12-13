package platform

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHTTPServerRegistersRoute(t *testing.T) {
	cfg := Config{HTTPAddr: ":0"}
	srv := NewHTTPServer(cfg)

	// Register a test route to prove the router is wired
	srv.Router.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	srv.Router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("expected 'ok', got %q", rec.Body.String())
	}
}
