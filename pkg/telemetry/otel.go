package telemetry

import (
	"context"
	"errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutlog"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/log"
	"go.opentelemetry.io/otel/log/global"
	noopLog "go.opentelemetry.io/otel/log/noop"
	"go.opentelemetry.io/otel/metric"
	noopMetric "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	sdkLog "go.opentelemetry.io/otel/sdk/log"
	sdkMetric "go.opentelemetry.io/otel/sdk/metric"
	sdkTrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	noopTrace "go.opentelemetry.io/otel/trace/noop"
)

// OtelOption defines a function type for configuring the Otel struct.
type OtelOption func(*Otel)

// Otel struct holds the providers and shutdown functions for OpenTelemetry.
type Otel struct {
	tracerProvider trace.TracerProvider
	shutdownTracer func(context.Context) error
	meterProvider  metric.MeterProvider
	shutdownMeter  func(context.Context) error
	loggerProvider log.LoggerProvider
	shutdownLogger func(context.Context) error
}

// NewOtel initializes a new Otel instance with the provided options.
func NewOtel(opts ...OtelOption) (*Otel, error) {
	otelInstance := &Otel{
		tracerProvider: noopTrace.NewTracerProvider(),
		loggerProvider: noopLog.NewLoggerProvider(),
		meterProvider:  noopMetric.NewMeterProvider(),
	}
	otel.SetTracerProvider(otelInstance.tracerProvider)
	otel.SetMeterProvider(otelInstance.meterProvider)
	global.SetLoggerProvider(otelInstance.loggerProvider)

	for _, option := range opts {
		option(otelInstance)
	}

	return otelInstance, nil
}

// handleErr combines the provided error with any errors from the shutdown functions.
func (o Otel) handleErr(ctx context.Context, err error) error {
	return errors.Join(err, o.Shutdown(ctx))
}

// Shutdown calls the shutdown functions for the tracer, meter, and logger providers.
func (o Otel) Shutdown(ctx context.Context) error {
	var err error
	for _, fn := range []func(context.Context) error{o.shutdownTracer, o.shutdownMeter, o.shutdownLogger} {
		if fn == nil {
			continue
		}
		err = errors.Join(err, fn(ctx))
	}
	return err
}

// Logger returns a logger from the logger provider.
func (o Otel) Logger(name string, opts ...log.LoggerOption) log.Logger {
	return o.loggerProvider.Logger(name, opts...)
}

// Meter returns a meter from the meter provider.
func (o Otel) Meter(name string, opts ...metric.MeterOption) metric.Meter {
	return o.meterProvider.Meter(name, opts...)
}

// Tracer returns a tracer from the tracer provider.
func (o Otel) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	return o.tracerProvider.Tracer(name, opts...)
}

// WithTextMapPropagator sets the text map propagator for OpenTelemetry.
func WithTextMapPropagator() OtelOption {
	return func(o *Otel) {
		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		))
	}
}

// WithConsoleTraceProvider sets the tracer provider to use the console exporter.
func WithConsoleTraceProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := stdouttrace.New()
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		tracerProvider := sdkTrace.NewTracerProvider(sdkTrace.WithBatcher(exporter))
		otel.SetTracerProvider(tracerProvider)
		o.tracerProvider = tracerProvider
		o.shutdownTracer = tracerProvider.Shutdown
	}
}

// WithConsoleMeterProvider sets the meter provider to use the console exporter.
func WithConsoleMeterProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := stdoutmetric.New()
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		meterProvider := sdkMetric.NewMeterProvider(sdkMetric.WithReader(sdkMetric.NewPeriodicReader(exporter)))
		otel.SetMeterProvider(meterProvider)
		o.meterProvider = meterProvider
		o.shutdownMeter = meterProvider.Shutdown
	}
}

// WithConsoleLoggerProvider sets the logger provider to use the console exporter.
func WithConsoleLoggerProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := stdoutlog.New()
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		loggerProvider := sdkLog.NewLoggerProvider(sdkLog.WithProcessor(sdkLog.NewBatchProcessor(exporter)))
		global.SetLoggerProvider(loggerProvider)
		o.loggerProvider = loggerProvider
		o.shutdownLogger = loggerProvider.Shutdown
	}
}

// WithOtlpOverHttpTracerProvider sets the tracer provider to use the OTLP over HTTP exporter.
func WithOtlpOverHttpTracerProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := otlptracehttp.New(ctx)
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		tracerProvider := sdkTrace.NewTracerProvider(sdkTrace.WithBatcher(exporter))
		otel.SetTracerProvider(tracerProvider)
		o.tracerProvider = tracerProvider
		o.shutdownTracer = tracerProvider.Shutdown
	}
}

// WithOtlpOverHttpMeterProvider sets the meter provider to use the OTLP over HTTP exporter.
func WithOtlpOverHttpMeterProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := otlpmetrichttp.New(ctx)
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		meterProvider := sdkMetric.NewMeterProvider(sdkMetric.WithReader(sdkMetric.NewPeriodicReader(exporter)))
		otel.SetMeterProvider(meterProvider)
		o.meterProvider = meterProvider
		o.shutdownMeter = meterProvider.Shutdown
	}
}

// WithOtlpOverHttpLoggerProvider sets the logger provider to use the OTLP over HTTP exporter.
func WithOtlpOverHttpLoggerProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := otlploghttp.New(ctx)
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		loggerProvider := sdkLog.NewLoggerProvider(sdkLog.WithProcessor(sdkLog.NewBatchProcessor(exporter)))
		global.SetLoggerProvider(loggerProvider)
		o.loggerProvider = loggerProvider
		o.shutdownLogger = loggerProvider.Shutdown
	}
}

// WithOtlpOverGrpcTracerProvider sets the tracer provider to use the OTLP over gRPC exporter.
func WithOtlpOverGrpcTracerProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := otlptracegrpc.New(ctx)
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		tracerProvider := sdkTrace.NewTracerProvider(sdkTrace.WithBatcher(exporter))
		otel.SetTracerProvider(tracerProvider)
		o.tracerProvider = tracerProvider
		o.shutdownTracer = tracerProvider.Shutdown
	}
}

// WithOtlpOverGrpcMeterProvider sets the meter provider to use the OTLP over gRPC exporter.
func WithOtlpOverGrpcMeterProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := otlpmetricgrpc.New(ctx)
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		meterProvider := sdkMetric.NewMeterProvider(sdkMetric.WithReader(sdkMetric.NewPeriodicReader(exporter)))
		otel.SetMeterProvider(meterProvider)
		o.meterProvider = meterProvider
		o.shutdownMeter = meterProvider.Shutdown
	}
}

// WithOtlpOverGrpcLoggerProvider sets the logger provider to use the OTLP over gRPC exporter.
func WithOtlpOverGrpcLoggerProvider(ctx context.Context) OtelOption {
	return func(o *Otel) {
		exporter, err := otlploggrpc.New(ctx)
		if err != nil {
			err = o.handleErr(ctx, err)
		}
		loggerProvider := sdkLog.NewLoggerProvider(sdkLog.WithProcessor(sdkLog.NewBatchProcessor(exporter)))
		global.SetLoggerProvider(loggerProvider)
		o.loggerProvider = loggerProvider
		o.shutdownLogger = loggerProvider.Shutdown
	}
}
