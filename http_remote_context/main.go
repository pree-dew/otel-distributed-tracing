package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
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

var tracer oteltrace.Tracer

func initTracer(serviceName string) func() {
	exporter, err := otlptracehttp.New(context.Background())
	if err != nil {
		log.Fatal("failed to create OTLP exporter:", err)
	}

	tp := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(serviceName),
			semconv.ServiceVersionKey.String("1.0.0"),
		)),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	))
	tracer = otel.Tracer(serviceName)

	return func() {
		if err := tp.Shutdown(context.Background()); err != nil {
			log.Printf("Error shutting down tracer provider: %v", err)
		}
	}
}

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type Order struct {
	ID     int     `json:"id"`
	UserID int     `json:"user_id"`
	Item   string  `json:"item"`
	Amount float64 `json:"amount"`
}

func userHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	_, span := tracer.Start(ctx, "get_user")
	defer span.End()

	span.SetAttributes(
		attribute.String("user.operation", "fetch"),
		attribute.String("http.method", r.Method),
		attribute.String("http.url", r.URL.String()),
	)

	time.Sleep(50 * time.Millisecond)

	user := User{
		ID:    1,
		Name:  "John Doe",
		Email: "john@example.com",
	}

	span.SetAttributes(
		attribute.Int("user.id", user.ID),
		attribute.String("user.name", user.Name),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func orderHandler(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	_, span := tracer.Start(ctx, "create_order")
	defer span.End()

	span.SetAttributes(
		attribute.String("order.operation", "create"),
		attribute.String("http.method", r.Method),
	)

	userCtx, userSpan := tracer.Start(ctx, "fetch_user_for_order")
	defer userSpan.End()

	client := &http.Client{
		Transport: otelhttp.NewTransport(http.DefaultTransport),
	}

	req, _ := http.NewRequestWithContext(userCtx, "GET", "http://localhost:8082/user", nil)

	userSpan.SetAttributes(attribute.String("http.client.url", "http://localhost:8082/user"))

	resp, err := client.Do(req)
	if err != nil {
		span.SetAttributes(attribute.String("error", err.Error()))
		http.Error(w, "Failed to fetch user", http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	var user User
	json.NewDecoder(resp.Body).Decode(&user)

	time.Sleep(30 * time.Millisecond)

	order := Order{
		ID:     123,
		UserID: user.ID,
		Item:   "Laptop",
		Amount: 999.99,
	}

	span.SetAttributes(
		attribute.Int("order.id", order.ID),
		attribute.Int("order.user_id", order.UserID),
		attribute.String("order.item", order.Item),
		attribute.Float64("order.amount", order.Amount),
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func main() {
	serviceName := "tracing-demo-server"
	if len(os.Args) > 1 {
		serviceName = os.Args[1]
	}

	shutdown := initTracer(serviceName)
	defer shutdown()

	mux := http.NewServeMux()

	mux.Handle("/user", otelhttp.NewHandler(http.HandlerFunc(userHandler), "get_user"))
	mux.Handle("/order", otelhttp.NewHandler(http.HandlerFunc(orderHandler), "create_order"))

	fmt.Printf("Starting %s server on :8082\n", serviceName)
	fmt.Println("Try these endpoints:")
	fmt.Println("  GET  http://localhost:8082/user")
	fmt.Println("  POST http://localhost:8082/order")

	log.Fatal(http.ListenAndServe(":8082", mux))
}
