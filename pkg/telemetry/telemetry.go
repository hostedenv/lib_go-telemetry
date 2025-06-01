package telemetry

import (
	"context"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// Telemetry interface defines methods for obtaining loggers, meters, and tracers,
// as well as a method for shutting down the telemetry system.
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
