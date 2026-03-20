# Go Observability Demo

A complete, working observability stack example for a Go service:
**Prometheus + Grafana + Loki + Promtail + Structured logging (slog)**.

## Quick Start

```bash
docker-compose up -d
```

Open Grafana: [http://localhost:3000](http://localhost:3000) (login: `admin` / `admin`).

Dashboards are provisioned and will show data within 1-2 minutes thanks to the built-in traffic simulator.

## What's Inside

### Observability Stack (~1 GB RAM total)

| Service    | Role                             | Memory Limit | Port |
|------------|----------------------------------|-------------|------|
| App        | Go HTTP service                  | 128 MB      | 8080 |
| Prometheus | Metrics collection (pull model)  | 512 MB      | -    |
| Grafana    | Dashboards and visualization     | 256 MB      | 3000 |
| Loki       | Log aggregation                  | 256 MB      | -    |
| Promtail   | Forwarding logs from Docker      | 64 MB       | -    |

### Demonstrated Metric Types

| Type        | Metric                           | File                           |
|-------------|----------------------------------|--------------------------------|
| Counter     | `new_users_total`                | `internal/metrics/metrics.go`  |
| CounterVec  | `errors_total{type=...}`         | `internal/metrics/metrics.go`  |
| CounterVec  | `requests_total{endpoint=...}`   | `internal/metrics/metrics.go`  |
| CounterVec  | `clear_total{type=...}`          | `internal/metrics/metrics.go`  |
| Histogram   | `request_duration_seconds`       | `internal/metrics/metrics.go`  |
| Histogram   | `context_messages`               | `internal/metrics/metrics.go`  |

### Key Patterns

- **Label pre-initialization** (`metrics.InitLabels()`) — solves the zero-value problem when using `increase()` on fresh counters
- **Structured JSON logging** (`slog.NewJSONHandler`) — Promtail automatically parses `level`, `msg`, `time` fields
- **Separate metrics port** (`:9091`) — Prometheus scrapes metrics without interfering with application traffic
- **Graceful shutdown** — correct order: stop HTTP -> stop metrics -> exit
- **Clean architecture** — handler -> usecase -> metrics layers show where metrics belong in a real project

## Architecture

```
┌─────────────────────────────────┐
│         HTTP Handlers           │  internal/delivery/http/
│  /api/register, /api/message,   │  handler.go, middleware.go
│  /api/clear, /api/health        │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│         Usecase Layer           │  internal/usecase/
│  RegisterUser, HandleMessage,   │  usecase.go
│  ClearChat                      │
└────────────┬────────────────────┘
             │
             ▼
┌─────────────────────────────────┐
│       Prometheus Metrics        │  internal/metrics/
│  Counter, CounterVec, Histogram │  metrics.go
└─────────────────────────────────┘
```

**Simulator** (`internal/simulator/simulator.go`) calls usecase methods in the background,
generating realistic traffic so that Grafana dashboards are populated with data right away.

## Grafana Dashboards

### Service Overview
New users, total requests, errors, average response time — displayed over 24h with time series graphs.

### Performance
Average/p95 response time, RPM, error breakdown, request duration heatmap.

## Key Files

| File | What to Study |
|------|---------------|
| `internal/metrics/metrics.go` | How to define Counter, CounterVec, Histogram using `promauto` |
| `internal/usecase/usecase.go` | Where to record metrics in business logic |
| `internal/delivery/http/handler.go` | HTTP handler layer that delegates to usecase |
| `internal/delivery/http/middleware.go` | Recovery + logging middleware for `net/http` |
| `internal/simulator/simulator.go` | Background traffic generation pattern |
| `cmd/service/main.go` | slog setup, metrics server, graceful shutdown |
| `config/prometheus/prometheus.yml` | Prometheus scrape configuration |
| `config/promtail/promtail-config.yaml` | Docker SD + JSON log parsing pipeline |
| `config/grafana/dashboards/*.json` | Grafana dashboard definitions with PromQL queries |

## Manual Testing

```bash
# Health check
curl http://localhost:8080/api/health

# Register a user
curl -X POST http://localhost:8080/api/register

# Send a message
curl -X POST http://localhost:8080/api/message \
  -H 'Content-Type: application/json' \
  -d '{"text": "hello"}'

# Clear chat
curl -X POST http://localhost:8080/api/clear

# View raw Prometheus metrics
curl http://localhost:9091/metrics
```

## License

MIT
