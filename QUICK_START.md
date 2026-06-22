# 🚀 Quick Start Guide - go-starter-kit-w-grpc

Panduan cepat untuk memulai dengan Go gRPC starter kit.

---

## 📥 Setup Awal (5 menit)

### 1. Extract & Navigate

```bash
unzip go-starter-kit-w-grpc.zip
cd go-starter-kit-w-grpc
```

### 2. Install Tools

```bash
# Install protobuf compiler (pastikan protoc sudah installed)
# macOS: brew install protobuf
# Linux: apt-get install protobuf-compiler
# Windows: choco install protoc

# Install Go protobuf tools
make install-tools
```

### 3. Setup Database

```bash
# Copy env file
cp .env.example .env

# Edit .env dengan database credentials Anda
# nano .env

# Create database (pastikan PostgreSQL sudah running)
createdb go_starter_kit

# Run migrations
psql -U postgres -d go_starter_kit -f database/tables/users.sql
```

### 4. Generate Proto Code

```bash
make proto
```

Output:
- `gen/authpb/auth.pb.go` + `auth_grpc.pb.go`
- `gen/userpb/user.pb.go` + `user_grpc.pb.go`

---

## 🎯 Run Server

```bash
make run

# Output:
# 🚀 gRPC server listening on :50051
```

Server siap menerima gRPC connections di `:50051`

---

## 🧪 Test Server

### Option 1: Gunakan grpcurl (Recommended)

```bash
# Install grpcurl
brew install grpcurl
# atau: go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List services
grpcurl -plaintext localhost:50051 list
# Output:
# auth.AuthService
# user.UserService

# Test Register
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/Register << EOF
{
  "email": "john@example.com",
  "password": "securepass123",
  "confirm_password": "securepass123",
  "full_name": "John Doe"
}
EOF

# Test Login
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/Login << EOF
{
  "email": "john@example.com",
  "password": "securepass123"
}
EOF

# Test GetByID
grpcurl -plaintext -d '{"id":1}' localhost:50051 user.UserService/GetByID
```

### Option 2: Gunakan Go Client

```go
package main

import (
    "context"
    "fmt"
    "log"

    "google.golang.org/grpc"
    "go-starter-kit-w-grpc/gen/authpb"
)

func main() {
    conn, err := grpc.Dial(":50051", grpc.WithInsecure())
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()

    client := authpb.NewAuthServiceClient(conn)
    
    resp, err := client.Register(context.Background(), &authpb.RegisterRequest{
        Email:           "john@example.com",
        Password:        "securepass123",
        ConfirmPassword: "securepass123",
        FullName:        "John Doe",
    })
    
    if err != nil {
        log.Fatal(err)
    }
    
    fmt.Printf("User registered: %d\n", resp.UserId)
}
```

---

## 📁 Project Structure

```
go-starter-kit-w-grpc/
├── main.go                  # Entry point
├── Makefile                 # Build commands
├── Dockerfile               # Docker build
│
├── proto/                   # Proto definitions (source of truth)
│   ├── auth/auth.proto
│   └── user/user.proto
│
├── gen/                     # Auto-generated Go code
│   ├── authpb/
│   └── userpb/
│
├── app/
│   ├── server.go            # gRPC server setup
│   ├── auth/
│   │   ├── handler.go       # Auth RPC handlers
│   │   └── repository/      # Database access layer
│   └── user/
│       ├── handler.go       # User RPC handlers
│       └── repository/      # Database access layer
│
├── config/                  # Configuration
├── utils/                   # Utilities
│   ├── grpc_error.go        # gRPC error helpers
│   ├── password.go
│   ├── token.go
│   └── regex.go
│
└── database/
    └── tables/
        └── users.sql        # Database schema
```

---

## 🛠️ Available Commands

```bash
make help           # Show all commands
make proto          # Generate Go code from .proto
make run            # Run server
make build          # Build binary
make test           # Run tests
make docker         # Build Docker image
make clean          # Clean generated files
make fmt            # Format code
make lint           # Run linter
make deps           # Update dependencies
make dev            # Run with hot reload (requires air)
```

---

## 🔧 Menambah RPC Method Baru

### 1. Edit Proto File

Contoh: Tambah `GetProfile` method ke `AuthService`

```proto
// proto/auth/auth.proto
service AuthService {
  // ... existing methods
  rpc GetProfile(GetProfileRequest) returns (GetProfileResponse);
}

message GetProfileRequest {
  int64 user_id = 1;
}

message GetProfileResponse {
  int64 user_id = 1;
  string email = 2;
  string full_name = 3;
}
```

### 2. Generate Proto Code

```bash
make proto
```

### 3. Implement Handler

```go
// app/auth/handler.go
func (h *AuthHandler) GetProfile(ctx context.Context, 
    req *authpb.GetProfileRequest) (*authpb.GetProfileResponse, error) {
    
    if req.UserId < 1 {
        return nil, utils.ErrInvalidArgument("user_id is required")
    }
    
    user, err := h.repo.GetByID(ctx, req.UserId)
    if err != nil {
        return nil, utils.ErrNotFound("user not found")
    }
    
    return &authpb.GetProfileResponse{
        UserId:   user.ID,
        Email:    user.Email,
        FullName: user.FullName,
    }, nil
}
```

### 4. Test

```bash
grpcurl -plaintext -d '{"user_id":1}' localhost:50051 auth.AuthService/GetProfile
```

---

## 🚢 Deploy dengan Docker

### Build Image

```bash
make docker
```

### Run Container

```bash
docker run -p 50051:50051 --env-file .env go-starter-kit-w-grpc:latest
```

### Docker Compose

```yaml
version: '3.8'

services:
  postgres:
    image: postgres:15
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
      POSTGRES_DB: go_starter_kit
    ports:
      - "5432:5432"

  grpc-server:
    build: .
    ports:
      - "50051:50051"
    depends_on:
      - postgres
    env_file: .env
```

```bash
docker-compose up
```

---

## 📚 Useful Links

- [gRPC Documentation](https://grpc.io/docs/languages/go/)
- [Protocol Buffers Guide](https://developers.google.com/protocol-buffers)
- [grpcurl Tool](https://github.com/fullstorydev/grpcurl)
- [gRPC Status Codes](https://grpc.io/docs/guides/status-codes/)

---

## ❓ Troubleshooting

### Error: "protoc not found"
```bash
# Install protoc
# macOS: brew install protobuf
# Linux: apt-get install protobuf-compiler
# Windows: choco install protoc
```

### Error: "proto: package not found"
```bash
# Ensure you run make proto first
make proto
```

### Database connection error
```bash
# Check .env file configuration
# Ensure PostgreSQL is running and database exists
psql -U postgres -d go_starter_kit -c "SELECT 1"
```

### Port already in use
```bash
# Change GRPC_PORT in .env
# Or kill process using port 50051
lsof -i :50051
kill -9 <PID>
```

---

**Happy Coding! 🎉**
