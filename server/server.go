package server

import (
	"context"
	"crypto/tls"
	"log"
	"net"
	"net/http"
	"time"
)

type Server struct {
	*http.Server
}

func ContextBackground() context.Context {
	return context.Background()
}

func NewServer(addr string, handler http.Handler) *Server {
	return &Server{
		Server: &http.Server{
			Addr:         addr,
			Handler:      handler,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
			TLSConfig:    &tls.Config{MinVersion: tls.VersionTLS12},
		},
	}
}

func (s *Server) GracefulShutdown(ctx context.Context, timeout time.Duration) {
	<-ctx.Done()
	log.Println("Shutting down server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := s.Server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v\n", err)
	}
}

func ListenTCP(addr string) (net.Listener, error) {
	return net.Listen("tcp", addr)
}
