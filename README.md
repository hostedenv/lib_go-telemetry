# lib_go-telemetry

OpenTelemetry bootstrap for Hostedenv Go services.

It configures global trace, metric, and log providers. W3C Trace Context and Baggage propagation are enabled. `Shutdown` is safe when no exporters were configured.

## Install

```bash
go get github.com/hostedenv/lib_go-telemetry
```

## Usage

```go
tel, err := telemetry.NewOtel(
    telemetry.WithOtlpOverGrpcTraceProvider(),
    telemetry.WithOtlpOverGrpcMetricProvider(),
    telemetry.WithOtlpOverGrpcLogProvider(),
)
defer tel.Shutdown(ctx)
```

Import path: `github.com/hostedenv/lib_go-telemetry/pkg/telemetry`.

OTLP endpoints and TLS follow the OpenTelemetry environment variables.

## License

MIT. See [LICENSE](LICENSE).
