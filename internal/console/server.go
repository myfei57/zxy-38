package console

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Server runs the console HTTP service.
type Server struct {
	api  *API
	srv  *http.Server
	ln   net.Listener
	addr string
}

// NewServer returns a Server listening on addr.
func NewServer(addr string, deps Deps) *Server {
	return &Server{api: NewAPI(deps), addr: addr}
}

// Start binds the listener and serves HTTP in a background goroutine.
func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.addr)
	if err != nil {
		return fmt.Errorf("console: listen: %w", err)
	}
	s.ln = ln
	s.srv = &http.Server{
		Handler:           s.api.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}
	go func() {
		_ = s.srv.Serve(ln)
	}()
	return nil
}

// Addr returns the bound address of the server.
func (s *Server) Addr() string {
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// Shutdown stops the server gracefully.
func (s *Server) Shutdown(ctx context.Context) error {
	if s.srv == nil {
		return nil
	}
	return s.srv.Shutdown(ctx)
}
