# 📖 API Reference - gRPC Services

Dokumentasi lengkap semua RPC methods yang tersedia.

---

## 🔐 AuthService

Menangani authentication dan authorization.

### `Login`

Login dengan email dan password.

**Request:**
```protobuf
message LoginRequest {
  string email = 1;      // User email (required)
  string password = 2;   // User password (required)
}
```

**Response:**
```protobuf
message LoginResponse {
  int64 user_id = 1;
  string email = 2;
  string full_name = 3;
  string access_token = 4;    // JWT access token
  string refresh_token = 5;   // JWT refresh token
  int32 expires_in = 6;       // Token expiry in seconds
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/Login << EOF
{
  "email": "john@example.com",
  "password": "securepass123"
}
EOF
```

**Error Cases:**
- `InvalidArgument`: Email atau password kosong
- `InvalidArgument`: Format email tidak valid
- `Unauthenticated`: Email atau password salah

---

### `Register`

Registrasi user baru.

**Request:**
```protobuf
message RegisterRequest {
  string email = 1;               // User email (required, unique)
  string password = 2;            // Password min 8 chars (required)
  string confirm_password = 3;    // Must match password (required)
  string full_name = 4;           // User full name (required)
}
```

**Response:**
```protobuf
message RegisterResponse {
  int64 user_id = 1;
  string email = 2;
  string full_name = 3;
  string message = 4;
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/Register << EOF
{
  "email": "john@example.com",
  "password": "securepass123",
  "confirm_password": "securepass123",
  "full_name": "John Doe"
}
EOF
```

**Error Cases:**
- `InvalidArgument`: Email, password, atau full_name kosong
- `InvalidArgument`: Format email tidak valid
- `InvalidArgument`: Password < 8 characters
- `InvalidArgument`: Password dan confirm_password tidak match
- `AlreadyExists`: Email sudah terdaftar

---

### `ValidateToken`

Validate JWT token.

**Request:**
```protobuf
message ValidateTokenRequest {
  string token = 1;  // JWT token (required)
}
```

**Response:**
```protobuf
message ValidateTokenResponse {
  int64 user_id = 1;
  string email = 2;
  string full_name = 3;
  bool is_valid = 4;
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/ValidateToken << EOF
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
EOF
```

**Error Cases:**
- `InvalidArgument`: Token kosong
- `Unauthenticated`: Token invalid atau expired
- `NotFound`: User tidak ditemukan

---

### `RefreshToken`

Refresh JWT tokens.

**Request:**
```protobuf
message RefreshTokenRequest {
  string refresh_token = 1;  // Refresh token (required)
}
```

**Response:**
```protobuf
message RefreshTokenResponse {
  string access_token = 1;    // New access token
  string refresh_token = 2;   // New refresh token
  int32 expires_in = 3;       // Expiry in seconds
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/RefreshToken << EOF
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
EOF
```

**Error Cases:**
- `InvalidArgument`: Refresh token kosong
- `Unauthenticated`: Token invalid atau expired

---

### `ForgotPassword`

Request password reset link.

**Request:**
```protobuf
message ForgotPasswordRequest {
  string email = 1;  // User email (required)
}
```

**Response:**
```protobuf
message ForgotPasswordResponse {
  string message = 1;
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/ForgotPassword << EOF
{
  "email": "john@example.com"
}
EOF
```

**Note:** Response selalu success (untuk security, tidak reveal jika email ada atau tidak)

---

### `ResetPassword`

Reset password menggunakan reset token.

**Request:**
```protobuf
message ResetPasswordRequest {
  string token = 1;               // Reset token dari email (required)
  string password = 2;            // New password min 8 chars (required)
  string confirm_password = 3;    // Must match password (required)
}
```

**Response:**
```protobuf
message ResetPasswordResponse {
  string message = 1;
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 auth.AuthService/ResetPassword << EOF
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "password": "newpassword123",
  "confirm_password": "newpassword123"
}
EOF
```

**Error Cases:**
- `InvalidArgument`: Token, password, atau confirm_password kosong
- `InvalidArgument`: Password < 8 characters
- `InvalidArgument`: Password dan confirm_password tidak match
- `Unauthenticated`: Token invalid atau expired

---

## 👥 UserService

Menangani user management.

### `GetAll`

Dapatkan daftar users dengan pagination.

**Request:**
```protobuf
message GetAllRequest {
  int32 page = 1;    // Page number (default: 1)
  int32 limit = 2;   // Items per page, max 100 (default: 10)
}
```

**Response:**
```protobuf
message GetAllResponse {
  repeated User users = 1;
  int32 total = 2;
  int32 page = 3;
  int32 limit = 4;
}

message User {
  int64 id = 1;
  string email = 2;
  string full_name = 3;
  int64 created_at = 4;  // Unix timestamp
  int64 updated_at = 5;  // Unix timestamp
}
```

**Example:**
```bash
# Get page 1, 10 items per page
grpcurl -plaintext -d '{"page": 1, "limit": 10}' \
  localhost:50051 user.UserService/GetAll
```

**Error Cases:**
- `Internal`: Database query error

---

### `GetByID`

Dapatkan user berdasarkan ID.

**Request:**
```protobuf
message GetByIDRequest {
  int64 id = 1;  // User ID (required)
}
```

**Response:**
```protobuf
message GetByIDResponse {
  User user = 1;
}
```

**Example:**
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:50051 user.UserService/GetByID
```

**Error Cases:**
- `InvalidArgument`: User ID < 1
- `NotFound`: User tidak ditemukan

---

### `Update`

Update user information.

**Request:**
```protobuf
message UpdateRequest {
  int64 id = 1;           // User ID (required)
  string email = 2;       // New email (required)
  string full_name = 3;   // New full name (required)
}
```

**Response:**
```protobuf
message UpdateResponse {
  User user = 1;
  string message = 2;
}
```

**Example:**
```bash
grpcurl -plaintext -d @ localhost:50051 user.UserService/Update << EOF
{
  "id": 1,
  "email": "john.updated@example.com",
  "full_name": "John Updated"
}
EOF
```

**Error Cases:**
- `InvalidArgument`: ID < 1, email kosong, atau full_name kosong
- `InvalidArgument`: Format email tidak valid
- `NotFound`: User tidak ditemukan
- `Internal`: Database update error

---

### `Delete`

Delete user.

**Request:**
```protobuf
message DeleteRequest {
  int64 id = 1;  // User ID (required)
}
```

**Response:**
```protobuf
message DeleteResponse {
  string message = 1;
}
```

**Example:**
```bash
grpcurl -plaintext -d '{"id": 1}' localhost:50051 user.UserService/Delete
```

**Error Cases:**
- `InvalidArgument`: User ID < 1
- `NotFound`: User tidak ditemukan
- `Internal`: Database delete error

---

## 📊 gRPC Status Codes

Setiap error response menggunakan gRPC status codes:

| Code | Name | Arti |
|------|------|------|
| 0 | `OK` | Success |
| 3 | `InvalidArgument` | Input tidak valid |
| 5 | `NotFound` | Resource tidak ditemukan |
| 6 | `AlreadyExists` | Resource sudah ada |
| 7 | `PermissionDenied` | Tidak punya permission |
| 16 | `Unauthenticated` | Tidak authenticated |
| 13 | `Internal` | Internal server error |
| 14 | `Unavailable` | Service unavailable |

---

## 🔑 Authentication

### Token dalam Header

Untuk RPC methods yang memerlukan authentication, kirim token dalam metadata:

```bash
grpcurl -plaintext \
  -H "Authorization: Bearer <access_token>" \
  -d '{"id": 1}' \
  localhost:50051 user.UserService/GetByID
```

### Token Format

Token harus dalam format:
```
Bearer <JWT_ACCESS_TOKEN>
```

### Token Lifecycle

1. **Login/Register** → Dapatkan `access_token` (15 min) + `refresh_token` (7 days)
2. **API Calls** → Gunakan `access_token`
3. **Token Expired** → Gunakan `refresh_token` untuk mendapat token baru
4. **Refresh Token Expired** → User harus login ulang

---

## 💡 Best Practices

### 1. Error Handling

```go
resp, err := client.GetByID(ctx, &userpb.GetByIDRequest{Id: 1})
if err != nil {
    st := status.Convert(err)
    switch st.Code() {
    case codes.NotFound:
        log.Println("User not found")
    case codes.InvalidArgument:
        log.Println("Invalid input:", st.Message())
    default:
        log.Println("Error:", st.Message())
    }
}
```

### 2. Timeout

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

resp, err := client.GetByID(ctx, &userpb.GetByIDRequest{Id: 1})
```

### 3. Retry Logic

```go
import "google.golang.org/grpc/codes"

func retryWithBackoff(fn func() error, maxRetries int) error {
    for i := 0; i < maxRetries; i++ {
        err := fn()
        if err == nil {
            return nil
        }
        
        st := status.Convert(err)
        if st.Code() != codes.Unavailable && st.Code() != codes.DeadlineExceeded {
            return err
        }
        
        time.Sleep(time.Second * time.Duration(math.Pow(2, float64(i))))
    }
    return err
}
```

---

## 🧪 Testing Tips

### Unit Test Example

```go
func TestLogin_InvalidEmail(t *testing.T) {
    h := &AuthHandler{...}
    
    _, err := h.Login(context.Background(), &authpb.LoginRequest{
        Email:    "invalid",
        Password: "password123",
    })
    
    st := status.Convert(err)
    if st.Code() != codes.InvalidArgument {
        t.Errorf("Expected InvalidArgument, got %v", st.Code())
    }
}
```

---

**Last Updated: June 2026**
