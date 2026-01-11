# Observability Agent for Go

Guide for implementing observability in Go services.

## Quick Start

Use `rules.md` as system prompt for Go observability guidance.

## Key Go Observability Libraries

- **slog**: Structured logging (Go 1.21+)
- **log/slog**: Standard structured logging
- **prometheus/client_golang**: Prometheus metrics
- **otelhttp**: OpenTelemetry HTTP instrumentation
- **go.opentelemetry.io/trace**: Distributed tracing

## Common Go Observability Patterns

### Structured Logging with slog
```go
logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
logger.InfoContext(ctx, "payment processed",
    slog.String("payment_id", id),
    slog.Float64("amount", amount),
)
```

### Prometheus Metrics
```go
// Counter
requests.WithLabelValues("success").Inc()

// Histogram
duration := histogram.WithLabelValues("database")
defer duration.Observe(time.Since(start).Seconds())

// Gauge
goroutines.Set(float64(runtime.NumGoroutine()))
```

### Trace Context
```go
func ProcessOrder(ctx context.Context, order Order) error {
    tracer := otel.Tracer("order-service")
    _, span := tracer.Start(ctx, "process_order")
    defer span.End()
    
    span.SetAttributes(
        attribute.String("order.id", order.ID),
        attribute.Float64("order.amount", order.Amount),
    )
    // Process order...
}
```

## Observability Checklist

- [ ] Structured logging implemented
- [ ] Request tracing (context propagation)
- [ ] Prometheus metrics exported
- [ ] Health check endpoint
- [ ] Resource metrics (Go runtime)
- [ ] Error rates tracked
- [ ] Latency percentiles measured
- [ ] Graceful shutdown with metric flush
