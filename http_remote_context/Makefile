.PHONY: deps server client demo clean

deps:
	go mod tidy
	go mod download

server:
	go run main.go

client:
	go run client.go

demo: deps
	@echo "Starting distributed tracing demo..."
	@echo "1. Start the server in one terminal: make server"
	@echo "2. Run the client in another terminal: make client"
	@echo ""
	@echo "Or run them sequentially:"
	@echo "1. Start server: go run main.go"
	@echo "2. In another terminal: go run client.go"

clean:
	go clean
	rm -f go.sum

build:
	go build -o server main.go
	go build -o client client.go

test:
	go test ./...