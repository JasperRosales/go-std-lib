package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/JasperRosales/go-std-be/handlers"
	"github.com/JasperRosales/go-std-be/listener"
	"github.com/JasperRosales/go-std-be/middleware"
	"github.com/JasperRosales/go-std-be/server"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/version", handlers.VersionHandler)
	mux.HandleFunc("/health", handlers.HealthHandler)

	var handler http.Handler = mux
	handler = middleware.MaxBodySizeMiddleware(1 << 20)(handler)       
	handler = middleware.RateLimitMiddleware(10, time.Second)(handler) 
	handler = middleware.LoggingMiddleware(handler)

	srv := server.NewServer(":8080", handler) 

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	go srv.GracefulShutdown(ctx, 10*time.Second)

	ln, err := server.ListenTCP(srv.Addr)
	if err != nil {
		log.Fatalf("listen error: %v", err)
	}

	limitedLn := listener.LimitedListener(ln, 100) 

	log.Println("Starting HTTP server on :8080")
	if err := srv.Serve(limitedLn); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}

	log.Println("Server stopped cleanly")
}
