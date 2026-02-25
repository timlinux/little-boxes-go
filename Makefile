.PHONY: all build run run-server run-client run-web test clean deps web-deps web-build web-start help

# Variables
BINARY_NAME=little-boxes
GO=go
PORT=8765

all: deps build

# Build the Go binary
build:
	$(GO) build -o $(BINARY_NAME) .

# Run in combined mode (server + TUI)
run: build
	./$(BINARY_NAME)

# Run in server-only mode
run-server: build
	./$(BINARY_NAME) -server -port $(PORT)

# Run in client-only mode
run-client: build
	./$(BINARY_NAME) -client -port $(PORT)

# Run in web server mode
run-web: build
	./$(BINARY_NAME) -web -port $(PORT)

# Run tests
test:
	$(GO) test -v ./...

# Clean build artifacts
clean:
	rm -f $(BINARY_NAME)
	rm -rf web/node_modules
	rm -rf web/build

# Install Go dependencies
deps:
	$(GO) mod download
	$(GO) mod tidy

# Install web dependencies
web-deps:
	cd web && npm install

# Build web frontend
web-build: web-deps
	cd web && npm run build

# Start web frontend development server
web-dev: web-deps
	cd web && npm start

# Start backend + web frontend for development
web-start: build
	@echo "Starting backend server..."
	./$(BINARY_NAME) -web -port $(PORT) &
	@echo "Starting web frontend..."
	cd web && npm start

# Format code
fmt:
	$(GO) fmt ./...

# Lint code
lint:
	golangci-lint run

# Show help
help:
	@echo "Little Boxes - Makefile targets"
	@echo ""
	@echo "  make build       - Build the Go binary"
	@echo "  make run         - Run in combined mode (server + TUI)"
	@echo "  make run-server  - Run in server-only mode"
	@echo "  make run-client  - Run in client-only mode"
	@echo "  make run-web     - Run in web server mode"
	@echo "  make test        - Run tests"
	@echo "  make clean       - Clean build artifacts"
	@echo "  make deps        - Install Go dependencies"
	@echo "  make web-deps    - Install web dependencies"
	@echo "  make web-build   - Build web frontend"
	@echo "  make web-dev     - Start web frontend dev server"
	@echo "  make web-start   - Start backend + web frontend"
	@echo "  make fmt         - Format Go code"
	@echo "  make lint        - Lint Go code"
	@echo "  make help        - Show this help"
