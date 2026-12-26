package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/machinarchy/machinarchy-helloworld/internal/web"
)

// version is set when the app is built: see VERSION in the Makefile.
var version = "dev"

func main() {
	addr := flag.String("addr", envOr("HTTP_ADDR", ":8080"), "HTTP listen address")
	flag.Parse()
	run(*addr)
}

func run(addr string) {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	host, err := os.Hostname()
	if err != nil {
		logger.Warn("the host has no name", "error", err)
		host = "an unnamed host"
	}

	server := &http.Server{
		Addr:              addr,
		Handler:           web.NewHandler(web.App{Host: host, Version: version, Started: time.Now()}),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("Machinarchy Hello World is online", "address", addr, "version", version)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server stopped unexpectedly", "error", err)
			os.Exit(1)
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("graceful shutdown failed", "error", err)
			os.Exit(1)
		}
		logger.Info("Machinarchy Hello World shut down")
	}
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
