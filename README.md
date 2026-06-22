# Go Starter Kit with gRPC 🚀

Starter kit untuk membangun backend dengan **Golang** menggunakan **gRPC** sebagai protocol transport.

Ini adalah versi gRPC dari `go-starter-kit` yang menggunakan Echo. Hanya **layer transport** yang berbeda — semua `config/`, `utils/`, dan `repository/` tetap **identik**.

---

## 📋 Daftar Isi

- [Fitur](#fitur)
- [Struktur Folder](#struktur-folder)
- [Perubahan dari REST ke gRPC](#perubahan-dari-rest-ke-grpc)
- [Instalasi & Setup](#instalasi--setup)
- [Menjalankan Server](#menjalankan-server)
- [Testing gRPC](#testing-grpc)
- [Docker](#docker)
- [Open Questions](#open-questions)

---

## ✨ Fitur

- ✅ **gRPC Framework** dengan Google Protocol Buffers
- ✅ **PostgreSQL** sebagai database
- ✅ **JWT Authentication** (access token + refresh token)
- ✅ **Repository Pattern** untuk data access
- ✅ **gRPC Interceptors** untuk logging, recovery, dan error handling
- ✅ **Graceful Shutdown**
- ✅ **Docker Support** dengan multi-stage build
- ✅ **Proto Code Generation** via Makefile

---

## 📁 Struktur Folder

```
go-starter-kit-w-grpc/
│
├── main.go                          # Entry point
├── go.mod                           # Dependencies
├── .env.example                     # Environment template
├── .gitignore
├── Makefile                         # Build commands
├── Dockerfile                       # Docker build
│
├── config/                          # Configuration
│   ├── type.go
│   └── config.go
│
├── utils/                           # Utilities
│   ├── password.go
│   ├── token.go
│   ├── regex.go
│   └── grpc_error.go                # NEW: gRPC status error helpers
│
├── proto/                           # Protocol Buffer definitions
│   ├── auth/
│   │   └── auth.proto               # AuthService
│   └── user/
│       └── user.proto               # UserService
│
├── gen/                             # AUTO-GENERATED Go code
│   ├── auth/
│   │   ├── auth.pb.go
│   │   └── auth_grpc.pb.go
│   └── user/
│       ├── user.pb.go
│       └── user_grpc.pb.go
│
├── app/
│   ├── server.go                    # NEW: gRPC server setup + interceptors
│   │
│   ├── auth/
│   │   ├── handler.go               # Implements AuthServiceServer
│   │   └── repository/              # ✅ Identical to REST version
│   │
│   └── user/
│       ├── handler.go               # Implements UserServiceServer
│       └── repository/              # ✅ Identical to REST version
│
└── database/
    └── tables/
        └── users.sql
```

---

## ↔️ Perubahan dari REST ke gRPC

| Komponen | REST | gRPC |
|----------|------|------|
| HTTP Framework | Echo v4 | gRPC |
| Route Definition | router.go (Echo) | proto/*.proto |
| Request Handler | usecase.go | handler.go (proto interface) |
| Validation | validator.go | inline dalam handler |
| Error Response | response.go (JSON) | grpc/status error |
| Config/Utils/Repo | ✅ Same | ✅ Same |

### Dari REST:
```go
// OLD: Echo router
func (h *AuthHandler) Login(c echo.Context) error {
    var req LoginRequest
    if err := c.Bind(&req); err != nil {
        return c.JSON(400, ErrorResponse{...})
    }
    return c.JSON(200, LoginResponse{...})
}
```

### Ke gRPC:
```go
// NEW: gRPC handler
func (h *AuthHandler) Login(ctx context.Context, req *auth.LoginRequest) (*auth.LoginResponse, error) {
    if err := h.validateLoginRequest(req); err != nil {
        return nil, err  // Returns gRPC status error
    }
    return &auth.LoginResponse{...}, nil
}
```

---

## 🚀 Instalasi & Setup

### Prerequisites
- Go 1.21+
- PostgreSQL
- protoc (Protocol Buffer compiler)

### Step 1: Clone & Install Tools

```bash
# Navigate to project
cd go-starter-kit-w-grpc

# Install protobuf tools
make install-tools
```

### Step 2: Generate gRPC Code

```bash
# Generate Go code from .proto files
make proto
```

Ini akan membuat:
- `gen/auth/auth.pb.go` + `auth_grpc.pb.go`
- `gen/user/user.pb.go` + `user_grpc.pb.go`

### Step 3: Setup Database

```bash
# Create .env file
cp .env.example .env

# Edit .env dengan konfigurasi database Anda
nano .env

# Run database migrations
psql -U postgres -d go_starter_kit -f database/tables/users.sql
```

### Step 4: Download Dependencies

```bash
make deps
```

---

## 🎯 Menjalankan Server

### Development Mode

```bash
# Simple run
make run

# Output:
# 🚀 gRPC server listening on :50051
```

Server akan listen di port `:50051` (default dari GRPC_PORT di .env)

### Testing dengan grpcurl

```bash
# Install grpcurl
brew install grpcurl
# atau
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List available services
grpcurl -plaintext localhost:50051 list

# Test Login (ini akan error karena no auth, tapi bisa lihat contract)
grpcurl -plaintext -d '{"email":"test@example.com","password":"password123"}' \
  localhost:50051 auth.AuthService/Login

# Test Register
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/Register << EOF
{
  "email": "newuser@example.com",
  "password": "securepass123",
  "confirm_password": "securepass123",
  "full_name": "John Doe"
}
EOF
```

---

## 🧪 Testing gRPC

### Unit Tests

```bash
make test
```

### Integration Tests dengan gRPC Client

Gunakan `grpcurl` atau buat client Go:

```go
// Example: Go gRPC client
import (
    "google.golang.org/grpc"
    "go-starter-kit-w-grpc/gen/auth"
)

conn, _ := grpc.Dial(":50051", grpc.WithInsecure())
client := auth.NewAuthServiceClient(conn)

resp, err := client.Login(context.Background(), &auth.LoginRequest{
    Email:    "test@example.com",
    Password: "password123",
})
```

---

## 🐳 Docker

### Build Image

```bash
make docker

# Output: go-starter-kit-w-grpc:latest
```

### Run Container

```bash
docker run -p 50051:50051 --env-file .env go-starter-kit-w-grpc:latest
```

### Docker Compose (Optional)

```yaml
# docker-compose.yml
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

## 📦 Makefile Commands

| Command | Deskripsi |
|---------|-----------|
| `make help` | Tampilkan daftar perintah |
| `make install-tools` | Install `protoc-gen-go` dan `protoc-gen-go-grpc` |
| `make proto` | Generate Go code dari .proto |
| `make run` | Jalankan server |
| `make build` | Build binary ke `bin/grpc-server` |
| `make test` | Run tests |
| `make docker` | Build Docker image |
| `make clean` | Hapus file generated |
| `make dev` | Run dengan hot reload (requires air) |
| `make fmt` | Format code |
| `make lint` | Run linter |
| `make deps` | Update dependencies |

---

## 🔒 Available Services

### AuthService

```protobuf
service AuthService {
  rpc Login(LoginRequest) returns (LoginResponse);
  rpc Register(RegisterRequest) returns (RegisterResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
  rpc ForgotPassword(ForgotPasswordRequest) returns (ForgotPasswordResponse);
  rpc ResetPassword(ResetPasswordRequest) returns (ResetPasswordResponse);
}
```

### UserService

```protobuf
service UserService {
  rpc GetAll(GetAllRequest) returns (GetAllResponse);
  rpc GetByID(GetByIDRequest) returns (GetByIDResponse);
  rpc Update(UpdateRequest) returns (UpdateResponse);
  rpc Delete(DeleteRequest) returns (DeleteResponse);
}
```

---

## 🎯 Error Handling

gRPC menggunakan `google.golang.org/grpc/status` untuk error handling:

```go
import "google.golang.org/grpc/codes"
import "google.golang.org/grpc/status"

// Return error seperti ini:
return nil, status.Error(codes.InvalidArgument, "email is required")

// Atau gunakan helper dari utils/grpc_error.go:
return nil, utils.ErrInvalidArgument("email is required")
```

**gRPC Status Codes:**
- `codes.OK` - Success
- `codes.InvalidArgument` - Invalid input
- `codes.Unauthenticated` - Missing/invalid auth
- `codes.PermissionDenied` - Not authorized
- `codes.NotFound` - Resource not found
- `codes.AlreadyExists` - Duplicate resource
- `codes.Internal` - Server error
- `codes.Unavailable` - Service unavailable

---

## ❓ Open Questions

> **Apakah perlu gRPC-Gateway?**
> 
> gRPC-Gateway memungkinkan server melayani **HTTP/JSON** dan **gRPC** secara bersamaan:
> - **Opsi A**: Pure gRPC only (port :50051) ← **Saat ini**
> - **Opsi B**: gRPC + HTTP gateway (port :50051 gRPC, :8080 HTTP/JSON)
>
> Hubungi untuk diskusi lebih lanjut jika diperlukan HTTP/JSON!

---

## 📚 Resources

- [Protocol Buffers Documentation](https://developers.google.com/protocol-buffers)
- [gRPC Go Documentation](https://grpc.io/docs/languages/go/)
- [grpcurl - gRPC Command-line Tool](https://github.com/fullstorydev/grpcurl)
- [Awesome gRPC](https://github.com/grpc-ecosystem/awesome-grpc)

---

## 📝 License

MIT

---

**Built with ❤️ using Go, gRPC, and PostgreSQL**
