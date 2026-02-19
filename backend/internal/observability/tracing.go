package observability

import (
	"context"
	"log"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.24.0"
)

// InitTracer initializes the OpenTelemetry tracer provider.
// Principle: Configure the exporter (Tempo) and resource (Service Name) globally.
func InitTracer(ctx context.Context, serviceName string, collectorURL string) (*sdktrace.TracerProvider, error) {
	// 1. Create OTLP Exporter (HTTP)
	// Tempo is listening on port 4318 for HTTP.
	exporter, err := otlptracehttp.New(ctx,
		otlptracehttp.WithEndpoint(collectorURL),
		otlptracehttp.WithInsecure(), // Dev only: disable TLS
	)
	if err != nil {
		return nil, err
	}

	// 2. Create Resource (metadata about this service)
	res, err := resource.New(ctx,
		resource.WithAttributes(
			semconv.ServiceNameKey.String(serviceName),
		),
	)
	if err != nil {
		return nil, err
	}

	// 3. Create Tracer Provider
	tp := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter), // Send spans in batches for performance
		sdktrace.WithResource(res),
	)

	// 4. Set Global Provider and Propagator
	// This allows libraries (like otelgin) to find the tracer automatically.
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{}, // W3C Trace Context
		propagation.Baggage{},
	))

	log.Printf("Observability: Tracer initialized for %s -> %s", serviceName, collectorURL)
	return tp, nil
}
