package platform

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

// HTTPServer wraps chi router with server configuration.
type HTTPServer struct {
	Router *chi.Mux
	Server *http.Server
}

// NewHTTPServer creates a new HTTP server with standard middleware.
func NewHTTPServer(cfg Config) *HTTPServer {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(cfg.ReadTimeout))

	srv := &http.Server{
		Addr:         cfg.HTTPAddr,
		Handler:      r,
		ReadHeaderTimeout: 10 * time.Second,
	}

	return &HTTPServer{
		Router: r,
		Server: srv,
	}
}

// Start begins listening and serving HTTP requests.
func (s *HTTPServer) Start() error {
	return s.Server.ListenAndServe()
}

// Shutdown gracefully shuts down the HTTP server.
func (s *HTTPServer) Shutdown(ctx context.Context) error {
	return s.Server.Shutdown(ctx)
}
