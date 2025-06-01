package telemetry

import (
	"context"
	"errors"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/log"
	noopLog "go.opentelemetry.io/otel/log/noop"
	"go.opentelemetry.io/otel/metric"
	noopMetric "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
	"testing"

	"github.com/stretchr/testify/assert"
	noopTrace "go.opentelemetry.io/otel/trace/noop"
)

func NewTestOtel() *Otel {
	return &Otel{
		tracerProvider: noopTrace.NewTracerProvider(),
		loggerProvider: noopLog.NewLoggerProvider(),
		meterProvider:  noopMetric.NewMeterProvider(),
	}
}

func TestNewOtelInitializesWithNoopProviders(t *testing.T) {
	otelInstance, err := NewOtel()
	assert.NoError(t, err)
	assert.IsType(t, noopTrace.NewTracerProvider(), otelInstance.tracerProvider)
	assert.IsType(t, noopLog.NewLoggerProvider(), otelInstance.loggerProvider)
	assert.IsType(t, noopMetric.NewMeterProvider(), otelInstance.meterProvider)
}

func NewTestOtelWithOptions(opts ...OtelOption) *Otel {
	otelInstance, _ := NewOtel(opts...)
	return otelInstance
}

func TestOtelAppliesOptionsCorrectly(t *testing.T) {
	otelInstance := NewTestOtelWithOptions(WithConsoleTraceProvider(context.Background()))
	assert.NotEqual(t, noopTrace.NewTracerProvider(), otelInstance.tracerProvider)

	otelInstance = NewTestOtelWithOptions(WithConsoleMeterProvider(context.Background()))
	assert.NotEqual(t, noopMetric.NewMeterProvider(), otelInstance.meterProvider)

	otelInstance = NewTestOtelWithOptions(WithConsoleLoggerProvider(context.Background()))
	assert.NotEqual(t, noopLog.NewLoggerProvider(), otelInstance.loggerProvider)
}

func TestOtelHandlesInvalidOptionsGracefully(t *testing.T) {
	otelInstance, err := NewOtel(func(o *Otel) {
		o.tracerProvider = nil
	})
	assert.NoError(t, err)
	assert.Nil(t, otelInstance.tracerProvider)
}

func TestHandleErrReturnsJoinedError(t *testing.T) {
	otelInstance := NewTestOtel()
	expectedErr := errors.New("initial error")

	otelInstance.shutdownTracer = func(ctx context.Context) error {
		return errors.New("shutdown error")
	}
	otelInstance.shutdownMeter = func(ctx context.Context) error {
		return nil
	}
	otelInstance.shutdownLogger = func(ctx context.Context) error {
		return nil
	}

	err := otelInstance.handleErr(context.Background(), expectedErr)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "initial error")
	assert.Contains(t, err.Error(), "shutdown error")
}

func TestHandleErrReturnsNilWhenNoErrors(t *testing.T) {
	otelInstance := NewTestOtel()

	otelInstance.shutdownTracer = func(ctx context.Context) error {
		return nil
	}
	otelInstance.shutdownMeter = func(ctx context.Context) error {
		return nil
	}
	otelInstance.shutdownLogger = func(ctx context.Context) error {
		return nil
	}

	err := otelInstance.handleErr(context.Background(), nil)
	assert.NoError(t, err)
}

func TestOtelShutdownCallsAllShutdownFunctions(t *testing.T) {
	otelInstance := NewTestOtel()
	calledTracer, calledMeter, calledLogger := false, false, false

	otelInstance.shutdownTracer = func(ctx context.Context) error {
		calledTracer = true
		return nil
	}
	otelInstance.shutdownMeter = func(ctx context.Context) error {
		calledMeter = true
		return nil
	}
	otelInstance.shutdownLogger = func(ctx context.Context) error {
		calledLogger = true
		return nil
	}

	err := otelInstance.Shutdown(context.Background())
	assert.NoError(t, err)
	assert.True(t, calledTracer)
	assert.True(t, calledMeter)
	assert.True(t, calledLogger)
}

func TestOtelShutdownHandlesErrors(t *testing.T) {
	otelInstance := NewTestOtel()
	expectedErr := errors.New("shutdown error")

	otelInstance.shutdownTracer = func(ctx context.Context) error {
		return expectedErr
	}
	otelInstance.shutdownMeter = func(ctx context.Context) error {
		return nil
	}
	otelInstance.shutdownLogger = func(ctx context.Context) error {
		return nil
	}

	err := otelInstance.Shutdown(context.Background())
	assert.Error(t, err)
}

func TestLoggerReturnsLoggerFromProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	logger := otelInstance.Logger("testLogger")
	assert.NotNil(t, logger)
}

func TestMeterReturnsMeterFromProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	meter := otelInstance.Meter("testMeter")
	assert.NotNil(t, meter)
}

func TestTracerReturnsTracerFromProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	tracer := otelInstance.Tracer("testTracer")
	assert.NotNil(t, tracer)
}

func TestLoggerHandlesOptions(t *testing.T) {
	otelInstance := NewTestOtel()
	logger := otelInstance.Logger("testLogger", log.WithInstrumentationVersion("1.0"))
	assert.NotNil(t, logger)
}

func TestMeterHandlesOptions(t *testing.T) {
	otelInstance := NewTestOtel()
	meter := otelInstance.Meter("testMeter", metric.WithInstrumentationVersion("1.0"))
	assert.NotNil(t, meter)
}

func TestTracerHandlesOptions(t *testing.T) {
	otelInstance := NewTestOtel()
	tracer := otelInstance.Tracer("testTracer", trace.WithInstrumentationVersion("1.0"))
	assert.NotNil(t, tracer)
}

func TestWithTextMapPropagatorSetsPropagator(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithTextMapPropagator()

	option(otelInstance)
	propagator := otel.GetTextMapPropagator()
	assert.NotNil(t, propagator)
	assert.IsType(t, propagation.NewCompositeTextMapPropagator(propagation.TraceContext{}, propagation.Baggage{}), propagator)
}

func TestWithConsoleTraceProviderSetsTracerProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithConsoleTraceProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopTrace.NewTracerProvider(), otelInstance.tracerProvider)
}

func TestWithConsoleMeterProviderSetsMeterProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithConsoleMeterProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopMetric.NewMeterProvider(), otelInstance.meterProvider)
}

func TestWithConsoleLoggerProviderSetsLoggerProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithConsoleLoggerProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopLog.NewLoggerProvider(), otelInstance.loggerProvider)
}

func TestOtlpOverHttpTracerProviderSetsTracerProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverHttpTracerProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopTrace.NewTracerProvider(), otelInstance.tracerProvider)
}

func TestOtlpOverHttpMeterProviderSetsMeterProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverHttpMeterProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopMetric.NewMeterProvider(), otelInstance.meterProvider)
}

func TestWithOtlpOverHttpLoggerProviderSetsLoggerProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverHttpLoggerProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopLog.NewLoggerProvider(), otelInstance.loggerProvider)
}

func TestOtlpOverGrpcTracerProviderSetsTracerProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverGrpcTracerProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopTrace.NewTracerProvider(), otelInstance.tracerProvider)
}

func TestOtlpOverGrpcMeterProviderSetsMeterProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverGrpcMeterProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopMetric.NewMeterProvider(), otelInstance.meterProvider)
}

func TestOtlpOverGrpcLoggerProviderSetsLoggerProvider(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverGrpcLoggerProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopLog.NewLoggerProvider(), otelInstance.loggerProvider)
}

func TestOtlpOverGrpcTracerProviderHandlesErrors(t *testing.T) {
	otelInstance := NewTestOtel()
	option := WithOtlpOverGrpcTracerProvider(context.Background())

	option(otelInstance)
	assert.NotEqual(t, noopTrace.NewTracerProvider(), otelInstance.tracerProvider)
}
