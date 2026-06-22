.PHONY: help install-tools proto run build test docker clean

# Default target
help:
	@echo "🔧 Go Starter Kit gRPC - Available commands:"
	@echo ""
	@echo "  make install-tools    Install protobuf compiler tools"
	@echo "  make proto            Generate Go code from .proto files"
	@echo "  make run              Run gRPC server on :50051"
	@echo "  make build            Build binary"
	@echo "  make test             Run all tests"
	@echo "  make docker           Build Docker image"
	@echo "  make clean            Clean generated files and artifacts"
	@echo ""

# Install protocol buffer tools
install-tools:
	@echo "📦 Installing protobuf compiler tools..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "✅ Tools installed"

# Generate Go code from proto files
proto:
	@echo "🔨 Generating protobuf Go code..."
	@mkdir -p gen/authpb gen/userpb
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/auth/auth.proto
	protoc --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/user/user.proto
	@echo "✅ Proto code generated in gen/authpb dan gen/userpb"

# Run gRPC server
run: proto
	@echo "🚀 Running gRPC server on :50051..."
	go run main.go

# Build binary
build: proto
	@echo "🔨 Building binary..."
	go build -o bin/grpc-server main.go
	@echo "✅ Binary built to bin/grpc-server"

# Run tests
test: proto
	@echo "🧪 Running tests..."
	go test -v ./...

# Build Docker image
docker: proto
	@echo "🐳 Building Docker image..."
	docker build -t go-starter-kit-w-grpc:latest .
	@echo "✅ Docker image built"

# Clean generated files
clean:
	@echo "🧹 Cleaning up..."
	rm -rf gen/
	rm -rf bin/
	go clean
	@echo "✅ Cleaned up"

# Development mode with hot reload (requires air or similar tool)
dev: proto
	@echo "🔥 Running in development mode with hot reload..."
	@command -v air >/dev/null 2>&1 || { echo "air not found. Install with: go install github.com/cosmtrek/air@latest"; exit 1; }
	air

# Format code
fmt:
	@echo "📝 Formatting code..."
	go fmt ./...
	@echo "✅ Code formatted"

# Lint code
lint:
	@echo "🔍 Linting code..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not found. Install from https://golangci-lint.run/usage/install/"; exit 1; }
	golangci-lint run
	@echo "✅ Linting complete"

# Get dependencies
deps:
	@echo "📚 Getting dependencies..."
	go mod download
	go mod tidy
	@echo "✅ Dependencies updated"

# View generated proto code
view-gen:
	@echo "📄 Generated proto code:"
	@echo ""
	@echo "=== gen/auth/auth.pb.go ==="
	@head -50 gen/auth/auth.pb.go
	@echo ""
	@echo "=== gen/user/user.pb.go ==="
	@head -50 gen/user/user.pb.go
