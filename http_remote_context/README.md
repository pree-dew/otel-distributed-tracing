# Distributed Tracing with OpenTelemetry and Go

This project demonstrates distributed tracing using OpenTelemetry in Go. It shows how trace context propagates across HTTP requests between services using OTLP HTTP export.

## What You'll Learn

- How to instrument Go applications with OpenTelemetry
- Trace context propagation across HTTP boundaries
- Creating spans and adding attributes
- Parent-child span relationships
- HTTP instrumentation with otelhttp
- OTLP HTTP exporter configuration

## Architecture

### High-Level Architecture
```
┌─────────────────┐    HTTP Requests     ┌─────────────────┐
│                 │   (with trace ctx)   │                 │
│  Client Service │ ───────────────────→ │  Server Service │
│   (client.go)   │                      │   (main.go)     │
│                 │ ←─────────────────── │                 │
└─────────────────┘    HTTP Responses    └─────────────────┘
         │                                        │
         │ OTLP Export                           │ OTLP Export
         ↓                                        ↓
┌─────────────────────────────────────────────────────────────┐
│            OpenTelemetry Backend                            │
│         (Jaeger / Zipkin / Grafana Tempo)                  │
└─────────────────────────────────────────────────────────────┘
```

### Detailed Flow Architecture
```
┌─────────────────┐                    ┌─────────────────┐
│                 │                    │                 │
│  Client Service │                    │  Server Service │
│    Port: N/A    │                    │   Port: 8082    │
│                 │                    │                 │
├─────────────────┤                    ├─────────────────┤
│                 │ ── GET /user ────→ │  /user handler  │
│  User Journey   │                    │                 │
│     Span        │ ← JSON Response ── │   get_user      │
│                 │                    │     span        │
├─────────────────┤                    ├─────────────────┤
│                 │ ── GET /order ───→ │ /order handler  │
│  HTTP Client    │                    │                 │
│  (otelhttp)     │ ← JSON Response ── │  create_order   │
│                 │                    │     span        │
│                 │                    │       │         │
│                 │                    │       ↓         │
│                 │ ← GET /user ──────────  Internal     │
│                 │                    │  HTTP Call      │
│                 │                    │ (fetch_user_    │
│                 │                    │  for_order)     │
└─────────────────┘                    └─────────────────┘
         │                                        │
         │ Traces via OTLP/HTTP                  │
         ↓                (Port 4318)            ↓
┌─────────────────────────────────────────────────────────────┐
│                OTLP Backend                                 │
│                                                             │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────┐        │
│  │   Jaeger    │  │   Zipkin    │  │ Grafana     │        │
│  │ :16686      │  │ :9411       │  │ Tempo       │        │
│  └─────────────┘  └─────────────┘  └─────────────┘        │
└─────────────────────────────────────────────────────────────┘
```

## Project Structure

- `main.go` - HTTP server with two endpoints (`/user`, `/order`)
- `client.go` - Client that makes requests to demonstrate trace propagation
- `go.mod` - Go module with OpenTelemetry dependencies

## Quick Start

1. **Install dependencies:**
   ```bash
   make deps
   ```

2. **Set up OpenTelemetry backend** (optional - for viewing traces):
   ```bash
   # Option 1: Use Jaeger with OTLP support
   docker run -d --name jaeger \
     -p 16686:16686 \
     -p 14268:14268 \
     -p 4317:4317 \
     -p 4318:4318 \
     jaegertracing/all-in-one:latest

   # Option 2: Set OTEL_EXPORTER_OTLP_ENDPOINT if using external backend
   export OTEL_EXPORTER_OTLP_ENDPOINT=http://your-backend:4318
   ```

3. **Run the demo:**

   Terminal 1 (Server on port 8082):
   ```bash
   make server
   # or: go run main.go
   ```

   Terminal 2 (Client):
   ```bash
   make client
   # or: go run client.go
   ```

## What Happens

1. **Client** creates a root span for "user_journey"
2. **Client** makes HTTP request to `/user` endpoint
3. **Server** receives request with trace context and creates child spans
4. **Client** makes HTTP request to `/order` endpoint
5. **Server** processes order and internally calls `/user` endpoint (on port 8082)
6. **Trace context** propagates through all HTTP calls
7. **Traces** are exported via OTLP HTTP to the configured backend

## Understanding the Output

**Note**: By default, traces are exported to an OTLP HTTP endpoint. To view traces:

1. **With Jaeger**: Access http://localhost:16686 after running Jaeger with OTLP support
2. **With other backends**: Configure your OTLP-compatible backend (Zipkin, etc.)
3. **No backend**: Traces will be sent to the default endpoint (may result in connection errors if no backend is running)

Look for these key elements in the trace output:

### Trace IDs
- Same `trace_id` across all related spans
- Shows the entire request flow

### Span Relationships
- `parent_span_id` links child spans to parents
- Creates the trace hierarchy

### Span Attributes
- Custom attributes like `user.id`, `order.amount`
- HTTP metadata like `http.method`, `http.status_code`

## Key Concepts Demonstrated

### 1. Context Propagation
```go
// Client sends context in HTTP headers
req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)

// Server extracts context from headers automatically
ctx := r.Context()
_, span := tracer.Start(ctx, "operation_name")
```

### 2. Span Hierarchy
```
user_journey (root)
├── fetch_user_info
│   └── get_user
└── create_user_order
    ├── create_order
    └── fetch_user_for_order
        └── get_user
```

## Distributed Trace Workflow Visualization

### Timeline View of a Complete User Journey
```
Time →  0ms    50ms   100ms  150ms  200ms  250ms  300ms
        │      │      │      │      │      │      │
┌───────────────────────────────────────────────────────────┐ Client
│ user_journey                                              │ (Root Span)
│   ┌─────────────┐                                         │
│   │fetch_user_  │                                         │
│   │info         │                                         │
│   └─────────────┘                                         │
│                   ┌─────────────────────────────────────┐ │
│                   │create_user_order                    │ │
│                   └─────────────────────────────────────┘ │
└───────────────────────────────────────────────────────────┘
        │      │      │      │      │      │      │
┌───────────────────────────────────────────────────────────┐ Server
│       ┌─────┐                                             │ (Port 8082)
│       │get_ │                                             │
│       │user │                                             │
│       └─────┘                                             │
│                   ┌─────────┐                             │
│                   │create_  │                             │
│                   │order    │                             │
│                   └─────────┘                             │
│                       ┌─────────────┐                     │
│                       │fetch_user_  │                     │
│                       │for_order    │                     │
│                       │  ┌─────┐    │                     │
│                       │  │get_ │    │                     │
│                       │  │user │    │                     │
│                       │  └─────┘    │                     │
│                       └─────────────┘                     │
└───────────────────────────────────────────────────────────┘

Trace ID: 1234567890abcdef1234567890abcdef
Parent-Child Relationships:
├─ user_journey (span_id: aaa) → fetch_user_info (span_id: bbb, parent: aaa)
│                             └─ get_user (span_id: ccc, parent: bbb)
└─ user_journey (span_id: aaa) → create_user_order (span_id: ddd, parent: aaa)
                              ├─ create_order (span_id: eee, parent: ddd)
                              └─ fetch_user_for_order (span_id: fff, parent: ddd)
                                 └─ get_user (span_id: ggg, parent: fff)
```

### Trace Context Propagation Flow
```
┌─────────────────┐               ┌─────────────────┐
│     CLIENT      │               │     SERVER      │
│                 │               │                 │
│ 1. Create Root  │               │                 │
│    Span         │               │                 │
│    trace_id=123 │               │                 │
│    span_id=aaa  │               │                 │
│                 │               │                 │
│ 2. HTTP Request │──────────────→│ 3. Extract      │
│    Headers:     │   GET /user   │    Context      │
│    traceparent: │               │    from Headers │
│    00-123-aaa-01│               │                 │
│                 │               │ 4. Create Child │
│                 │               │    Span         │
│                 │               │    trace_id=123 │
│                 │               │    span_id=bbb  │
│                 │               │    parent=aaa   │
│                 │               │                 │
│ 5. Receive      │←──────────────│ 6. Send         │
│    Response     │   JSON User   │    Response     │
│                 │               │                 │
│ 7. HTTP Request │──────────────→│ 8. Extract      │
│    Headers:     │  GET /order   │    Context      │
│    traceparent: │               │    from Headers │
│    00-123-aaa-01│               │                 │
│                 │               │ 9. Create Child │
│                 │               │    Span         │
│                 │               │    trace_id=123 │
│                 │               │    span_id=ccc  │
│                 │               │    parent=aaa   │
│                 │               │                 │
│                 │               │10. Internal     │
│                 │    Internal   │    HTTP Call    │
│                 │←──────────────│    Headers:     │
│                 │   GET /user   │    traceparent: │
│                 │               │    00-123-ccc-01│
│                 │               │                 │
│11. Process      │──────────────→│12. Child Span   │
│    Internal     │   JSON User   │    trace_id=123 │
│    Request      │               │    span_id=ddd  │
│                 │               │    parent=ccc   │
│                 │               │                 │
│13. Final        │←──────────────│14. Send Final   │
│    Response     │  JSON Order   │    Response     │
└─────────────────┘               └─────────────────┘

All spans exported to OTLP Backend (Port 4318)
```

### 3. Instrumentation
- **Automatic**: HTTP client/server via `otelhttp`
- **Manual**: Business logic spans with custom attributes
- **Export**: OTLP HTTP exporter sends traces to backend

## Extending the Demo

Try these modifications to learn more:

1. **Add database calls** with spans
2. **Implement error scenarios** and see error attributes
3. **Add more services** to create longer trace chains
4. **Configure different OTLP backends** (Zipkin, Grafana Tempo, etc.)
5. **Add metrics and logs** correlation with trace correlation IDs

## Troubleshooting

- **Port 8082 in use**: Change the port in both `main.go` and `client.go` (currently hardcoded to 8082)
- **No traces visible**: Ensure OTLP backend is running and accessible (default: http://localhost:4318)
- **Connection errors**: If no OTLP backend is configured, you'll see connection errors (this is expected)
- **Import errors**: Run `go mod tidy` to resolve dependencies

## Environment Variables

Configure the OTLP exporter using these environment variables:
- `OTEL_EXPORTER_OTLP_ENDPOINT`: OTLP endpoint URL (default: http://localhost:4318)
- `OTEL_EXPORTER_OTLP_HEADERS`: Additional headers for OTLP requests
- `OTEL_SERVICE_NAME`: Service name (overrides code configuration)