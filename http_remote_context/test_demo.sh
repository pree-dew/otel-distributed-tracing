#!/bin/bash

echo "=== OpenTelemetry Distributed Tracing Demo ==="
echo

echo "Starting server in background..."
go run main.go &
SERVER_PID=$!

echo "Waiting for server to start..."
sleep 2

echo "Running client to demonstrate tracing..."
echo "========================================"
go run client.go

echo
echo "========================================"
echo "Killing server..."
kill $SERVER_PID

echo "Demo complete!"
echo
echo "Key things to observe in the trace output:"
echo "1. Same trace_id across all spans"
echo "2. Parent-child relationships via parent_span_id"
echo "3. HTTP context propagation"
echo "4. Custom attributes on spans"