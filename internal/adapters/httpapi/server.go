package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type Server struct {
	server *http.Server
}

func New(address string, handler http.Handler) ports.HTTPServer {
	server := http.Server{
		Addr:              address,
		Handler:           http.MaxBytesHandler(handler, 1<<20),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	return &Server{
		server: &server,
	}
}

func (s *Server) Run(ctx context.Context) error {
	errCh := make(chan error, 1)
	go func() {
		errCh <- s.server.ListenAndServe()
	}()

	select {
	case msg := <-errCh:
		if errors.Is(msg, http.ErrServerClosed) {
			return nil
		}
		return apperrors.Wrap("server", "Run", msg)

	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return s.Shutdown(shutdownCtx)
	}
}

func (s *Server) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		return apperrors.Wrap("server", "Shutdown", err)
	}

	return nil
}
