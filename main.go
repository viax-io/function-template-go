package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	cloudevents "github.com/cloudevents/sdk-go/v2"
)

// newHandler exposes the function and its health checks over HTTP.
func newHandler(ctx context.Context) (http.Handler, error) {
	protocol, err := cloudevents.NewHTTP()
	if err != nil {
		return nil, fmt.Errorf("create CloudEvents protocol: %w", err)
	}
	function, err := cloudevents.NewHTTPReceiveHandler(ctx, protocol, handle)
	if err != nil {
		return nil, fmt.Errorf("create CloudEvents handler: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/{$}", function)
	mux.HandleFunc("GET /health/liveness", healthy)
	mux.HandleFunc("GET /health/readiness", healthy)
	return mux, nil
}

// healthy reports that the function is up. Replace it with your own checks if
// the function depends on other services.
func healthy(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, "OK")
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	handler, err := newHandler(context.Background())
	if err != nil {
		return err
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- server.ListenAndServe() }()
	log.Printf("starting on :%s", port)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	// let in-flight requests finish before exiting
	log.Println("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		return err
	}
	if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Fatalf("server stopped: %v", err)
	}
}
