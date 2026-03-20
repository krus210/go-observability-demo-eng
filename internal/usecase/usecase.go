package usecase

import (
	"context"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"time"

	"go-observability-demo/internal/metrics"
)

// Service contains the business logic layer.
// In a real project this would have dependencies on repositories, API clients, etc.
type Service struct {
	logger *slog.Logger
}

func NewService(logger *slog.Logger) *Service {
	return &Service{logger: logger}
}

// HandleMessage simulates processing a user message:
// records duration, context size, and occasionally returns an error.
func (s *Service) HandleMessage(ctx context.Context, text string) (string, error) {
	const api = "Usecase.HandleMessage"

	start := time.Now()

	// Simulate variable processing latency (0.5–15s)
	latency := 500 + rand.IntN(14500)
	select {
	case <-time.After(time.Duration(latency) * time.Millisecond):
	case <-ctx.Done():
		metrics.ErrorsTotal.WithLabelValues(metrics.TimeoutError).Inc()
		return "", fmt.Errorf("%s: %w", api, ctx.Err())
	}

	metrics.RequestDuration.Observe(time.Since(start).Seconds())

	// Simulate context size (1–50 messages)
	contextSize := 1 + rand.IntN(50)
	metrics.ContextMessages.Observe(float64(contextSize))
	metrics.RequestsTotal.WithLabelValues(metrics.EndpointMessage).Inc()

	// ~5% chance of a processing error
	if rand.IntN(100) < 5 {
		metrics.ErrorsTotal.WithLabelValues(metrics.ProcessingError).Inc()
		s.logger.Error(api, "err", "simulated processing error", "text_len", len(text))
		return "", fmt.Errorf("%s: simulated processing error", api)
	}

	s.logger.Info(api, "text_len", len(text), "context_size", contextSize, "latency_ms", latency)
	return fmt.Sprintf("Processed message with %d context messages in %dms", contextSize, latency), nil
}

// RegisterUser simulates registering a new user.
func (s *Service) RegisterUser(ctx context.Context) error {
	const api = "Usecase.RegisterUser"

	metrics.NewUsersTotal.Inc()
	metrics.RequestsTotal.WithLabelValues(metrics.EndpointRegister).Inc()

	// ~3% chance of a request error
	if rand.IntN(100) < 3 {
		metrics.ErrorsTotal.WithLabelValues(metrics.RequestError).Inc()
		s.logger.Error(api, "err", "simulated registration error")
		return fmt.Errorf("%s: simulated registration error", api)
	}

	s.logger.Info(api, "status", "registered")
	return nil
}

// ClearChat simulates clearing a chat session.
func (s *Service) ClearChat(ctx context.Context) error {
	const api = "Usecase.ClearChat"

	metrics.ClearTotal.WithLabelValues(metrics.ClearType).Inc()
	metrics.RequestsTotal.WithLabelValues(metrics.EndpointClear).Inc()

	s.logger.Info(api, "status", "cleared")
	return nil
}
