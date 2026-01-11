# Traceability Agent for Go

Guide for implementing distributed tracing in Go services.

## Quick Start

Use `rules.md` as system prompt for tracing guidance in Go.

## Essential Go Tracing Libraries

- **go.opentelemetry.io/otel**: OpenTelemetry SDK
- **go.opentelemetry.io/otel/propagation**: Trace propagation
- **go.opentelemetry.io/otel/exporters/otlp**: Send to collectors
- **go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp**: HTTP tracing

## Common Go Tracing Patterns

### Initialize Tracer
```go
exporter, _ := otlptracehttp.New(ctx)
tp := tracesdk.NewTracerProvider(
    tracesdk.WithBatcher(exporter),
)
defer tp.Shutdown(ctx)
otel.SetTracerProvider(tp)
```

### Create Spans
```go
tracer := otel.Tracer("myapp")
ctx, span := tracer.Start(ctx, "operation_name")
defer span.End()

// Add attributes
span.SetAttributes(
    attribute.String("user.id", userID),
    attribute.String("order.id", orderID),
)

// Record events
span.AddEvent("payment processed", 
    trace.WithAttributes(
        attribute.String("method", "credit_card"),
    ),
)
```

### HTTP Instrumentation
```go
otelhttp.NewClient() // Auto-instruments HTTP calls
otelhttp.NewHandler(mux, "myapp") // Instruments handlers
```

## Traceability Checklist

- [ ] Trace context propagated to all services
- [ ] Request correlation IDs generated
- [ ] All external calls traced
- [ ] Database operations traced
- [ ] Error details included in spans
- [ ] Trace ID logged with every entry
- [ ] Audit trail for sensitive operations
- [ ] Trace retention configured
