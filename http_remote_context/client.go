package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.21.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var clientTracer oteltrace.Tracer

func initClientTracer() func() {
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		log.Fatal("failed to create OTLP exporter:", err)
	}

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String("tracing-demo-client"),
			semconv.ServiceVersionKey.String("1.0.0"),
		)),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))

	clientTracer = otel.Tracer("client-service")

	return func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}
}

func makeRequest(ctx context.Context, url string, description string) {
	_, span := clientTracer.Start(ctx, description)
	defer span.End()

	span.SetAttributes(
		attribute.String("http.url", url),
		attribute.String("http.method", "GET"),
	)

	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
		Timeout:   10 * time.Second,
	}

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		span.SetAttributes(attribute.String("error", err.Error()))
		log.Printf("Error creating request: %v", err)
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		span.SetAttributes(attribute.String("error", err.Error()))
		log.Printf("Error making request: %v", err)
		return
	}
	defer resp.Body.Close()

	span.SetAttributes(
		attribute.Int("http.status_code", resp.StatusCode),
		attribute.String("http.status", resp.Status),
	)

	var result interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		span.SetAttributes(attribute.String("decode.error", err.Error()))
		log.Printf("Error decoding response: %v", err)
		return
	}

	fmt.Printf("Response from %s: %+v\n", url, result)
}

func simulateUserJourney() {
	shutdown := initClientTracer()
	defer shutdown()

	ctx := context.Background()

	ctx, journeySpan := clientTracer.Start(ctx, "user_journey")
	defer journeySpan.End()

	journeySpan.SetAttributes(
		attribute.String("journey.type", "complete_purchase"),
		attribute.String("user.id", "user123"),
	)

	fmt.Println("=== Starting User Journey ===")

	fmt.Println("\n1. Fetching user information...")
	makeRequest(ctx, "http://localhost:8082/user", "fetch_user_info")

	time.Sleep(100 * time.Millisecond)

	fmt.Println("\n2. Creating order...")
	makeRequest(ctx, "http://localhost:8082/order", "create_user_order")

	fmt.Println("\n=== User Journey Complete ===")
}

func main() {
	fmt.Println("Client making requests to demonstrate distributed tracing...")
	simulateUserJourney()
}

