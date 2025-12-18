package tracing

import (
	"context"
	"log/slog"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/jaeger"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
)

// InitTracer initializes and returns a Jaeger tracer provider
func InitTracer(serviceName string, jaegerEndpoint string, logger *slog.Logger) (*trace.TracerProvider, error) {
	// Create Jaeger exporter
	exporter, err := jaeger.New(
		jaeger.WithAgentEndpoint(jaeger.WithAgentHost(jaegerEndpoint)),
	)
	if err != nil {
		logger.Error("Failed to create Jaeger exporter", "error", err)
		return nil, err
	}

	// Create resource with service name
	res, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion("1.0.0"),
		),
	)
	if err != nil {
		logger.Error("Failed to create resource", "error", err)
		return nil, err
	}

	// Create tracer provider
	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
	)

	// Set global tracer provider
	otel.SetTracerProvider(tp)

	logger.Info("Tracer initialized", "service", serviceName)
	return tp, nil
}

// StartSpan creates a new span with the given name
func StartSpan(ctx context.Context, operationName string) (context.Context, interface{}) {
	tracer := otel.Tracer("iot-platform")
	newCtx, span := tracer.Start(ctx, operationName)
	return newCtx, span
}

// EndSpan ends a span
func EndSpan(span interface{}) {
	if s, ok := span.(interface{ End() }); ok {
		s.End()
	}
}

// AddSpanAttributes adds attributes to a span
func AddSpanAttributes(span interface{}, attrs map[string]interface{}) {
	if s, ok := span.(interface {
		SetAttributes(...attribute.KeyValue)
	}); ok {
		var kvs []attribute.KeyValue
		for k, v := range attrs {
			switch val := v.(type) {
			case string:
				kvs = append(kvs, attribute.String(k, val))
			case int:
				kvs = append(kvs, attribute.Int(k, val))
			case int64:
				kvs = append(kvs, attribute.Int64(k, val))
			case float64:
				kvs = append(kvs, attribute.Float64(k, val))
			case bool:
				kvs = append(kvs, attribute.Bool(k, val))
			}
		}
		s.SetAttributes(kvs...)
	}
}
