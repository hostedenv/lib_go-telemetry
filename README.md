# Go Telemetry Library

A Go library that provides a simple, unified interface for OpenTelemetry instrumentation, supporting logs, metrics, and traces.

## Overview

This library wraps the OpenTelemetry Go SDK to provide a simplified interface for instrumenting Go applications with telemetry capabilities. It supports:

- **Logging**: Structured logging through OpenTelemetry's logging API
- **Metrics**: Collection and export of application metrics
- **Tracing**: Distributed tracing for request flows across services
- **Multiple export protocols**: Console, OTLP over HTTP, and OTLP over gRPC

## Installation

```bash
go get github.com/hostedenv/lib_go-telemetry
```

Requires Go 1.24 or later.

## Usage

### Basic Setup

```go
package main

import (
    "context"
    "github.com/hostedenv/lib_go-telemetry/pkg/telemetry"
)

func main() {
    // Create a new telemetry instance with console exporters
    ctx := context.Background()
    tel, err := telemetry.NewOtel(
        telemetry.WithConsoleTraceProvider(ctx),
        telemetry.WithConsoleMeterProvider(ctx),
        telemetry.WithConsoleLoggerProvider(ctx),
        telemetry.WithTextMapPropagator(),
    )
    if err != nil {
        panic(err)
    }
    
    // Ensure telemetry is properly shut down
    defer tel.Shutdown(ctx)
    
    // Get a logger
    logger := tel.Logger("my-service")
    logger.Info(ctx, "Service started")
    
    // Get a meter for metrics
    meter := tel.Meter("my-service")
    counter, _ := meter.Int64Counter("requests")
    counter.Add(ctx, 1)
    
    // Get a tracer
    tracer := tel.Tracer("my-service")
    ctx, span := tracer.Start(ctx, "operation")
    defer span.End()
    
    // Your application logic here
}
```

### OTLP Exporters

For production environments, you'll typically want to use OTLP exporters to send telemetry data to a collector:

```go
// Using OTLP over gRPC
tel, err := telemetry.NewOtel(
    telemetry.WithOtlpOverGrpcTracerProvider(ctx),
    telemetry.WithOtlpOverGrpcMeterProvider(ctx),
    telemetry.WithOtlpOverGrpcLoggerProvider(ctx),
)

// Or using OTLP over HTTP
tel, err := telemetry.NewOtel(
    telemetry.WithOtlpOverHttpTracerProvider(ctx),
    telemetry.WithOtlpOverHttpMeterProvider(ctx),
    telemetry.WithOtlpOverHttpLoggerProvider(ctx),
)
```

By default, the OTLP exporters will use the standard environment variables for configuration:
- `OTEL_EXPORTER_OTLP_ENDPOINT`
- `OTEL_EXPORTER_OTLP_HEADERS`
- `OTEL_EXPORTER_OTLP_TIMEOUT`
- etc.

## API Reference

### Telemetry Interface

The core interface provided by this library:

```go
type Telemetry interface {
    // Logger returns a logger with the specified name and options.
    Logger(name string, opts ...log.LoggerOption) log.Logger

    // Meter returns a meter with the specified name and options.
    Meter(name string, opts ...metric.MeterOption) metric.Meter

    // Tracer returns a tracer with the specified name and options.
    Tracer(name string, opts ...trace.TracerOption) trace.Tracer

    // Shutdown gracefully shuts down the telemetry system.
    Shutdown(ctx context.Context) error
}
```

### Configuration Options

The library provides several configuration options:

| Option | Description |
|--------|-------------|
| `WithTextMapPropagator()` | Sets up context propagation for distributed tracing |
| `WithConsoleTraceProvider(ctx)` | Configures tracing with console output |
| `WithConsoleMeterProvider(ctx)` | Configures metrics with console output |
| `WithConsoleLoggerProvider(ctx)` | Configures logging with console output |
| `WithOtlpOverHttpTracerProvider(ctx)` | Configures tracing with OTLP over HTTP |
| `WithOtlpOverHttpMeterProvider(ctx)` | Configures metrics with OTLP over HTTP |
| `WithOtlpOverHttpLoggerProvider(ctx)` | Configures logging with OTLP over HTTP |
| `WithOtlpOverGrpcTracerProvider(ctx)` | Configures tracing with OTLP over gRPC |
| `WithOtlpOverGrpcMeterProvider(ctx)` | Configures metrics with OTLP over gRPC |
| `WithOtlpOverGrpcLoggerProvider(ctx)` | Configures logging with OTLP over gRPC |

## Dependencies

This library depends on:

- Go 1.24+
- OpenTelemetry Go SDK v1.36.0
- OpenTelemetry exporters for various protocols
