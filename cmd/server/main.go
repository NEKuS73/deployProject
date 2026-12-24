package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"

	"deployProj/internal/flagstore"
	"deployProj/internal/handlers"
	"deployProj/internal/logging"
	"deployProj/internal/metrics"
)

func main() {
	logger := logging.New()
	logger.Info("starting feature flag service",
		"student_name", getenv("STUDENT_NAME", "Nikita Kuznetsov"),
		"student_id", getenv("STUDENT_ID", "20232022044"),
		"service", "featureflags",
	)

	store := flagstore.New()
	m := metrics.New()
	h := handlers.New(store, m, logger)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /flags", h.CreateOrUpdateFlag)
	mux.HandleFunc("GET /flags", h.ListFlags)
	mux.HandleFunc("GET /flags/{name}/evaluate", h.EvaluateFlag)
	mux.HandleFunc("GET /health", h.Health)
	mux.Handle("GET /metrics", promhttp.HandlerFor(m.Registry, promhttp.HandlerOpts{}))

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("http server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server failed", "error", err.Error())
			os.Exit(1)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	logger.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = srv.Shutdown(ctx)
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
