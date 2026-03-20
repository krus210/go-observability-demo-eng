package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	delivery "go-observability-demo/internal/delivery/http"
	"go-observability-demo/internal/metrics"
	"go-observability-demo/internal/simulator"
	"go-observability-demo/internal/usecase"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	// Structured JSON logger — Promtail automatically parses these fields.
	logHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})
	logger := slog.New(logHandler).With("service", "demo")

	// Pre-initialize all metric labels so that Prometheus returns zeros
	// instead of missing values right after startup.
	metrics.InitLabels()

	// Business logic layer (usecase)
	svc := usecase.NewService(logger)

	// Delivery layer (HTTP handlers)
	handler := delivery.NewHandler(svc, logger)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	// Wrap with middleware: recovery first, then logging.
	wrapped := delivery.RecoveryMiddleware(logger,
		delivery.LoggingMiddleware(logger, mux),
	)

	appServer := &http.Server{Addr: ":8080", Handler: wrapped}

	// Metrics server on a separate port — Prometheus scrapes it.
	metricsServer := &http.Server{Addr: ":9091", Handler: promhttp.Handler()}

	// Start the metrics server
	go func() {
		logger.Info("starting metrics server", "addr", ":9091")
		if err := metricsServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("metrics server error", "error", err)
		}
	}()

	// Start the HTTP server
	go func() {
		logger.Info("starting http server", "addr", ":8080")
		if err := appServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("http server error", "error", err)
		}
	}()

	// Start the traffic simulator so dashboards display data immediately.
	go simulator.Run(ctx, svc, logger)

	logger.Info("service started successfully")

	// ========================
	// Graceful shutdown
	// ========================

	<-ctx.Done()
	logger.Info("shutdown signal received, starting graceful shutdown")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Stop accepting new requests
	if err := appServer.Shutdown(shutdownCtx); err != nil {
		logger.Error("failed to shutdown http server", "err", err)
	}

	// Shut down the metrics server
	metricsCtx, metricsCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer metricsCancel()
	if err := metricsServer.Shutdown(metricsCtx); err != nil {
		logger.Error("failed to shutdown metrics server", "err", err)
	}

	logger.Info("graceful shutdown completed")
}
