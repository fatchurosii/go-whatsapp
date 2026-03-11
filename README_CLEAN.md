# 📱 WhatsApp Gateway - Multi Device (Clean Architecture)

WhatsApp Gateway dengan dukungan **multiple devices** menggunakan **Clean Architecture** pattern. Dibangun dengan Go + WhatsMeow untuk WhatsApp Web protocol.

## ✨ Features

- ✅ **Clean Architecture** - Separation of concerns dengan layer-based structure
- ✅ **Multiple WhatsApp Devices** - Manage banyak device dengan deviceId unique
- ✅ **Dependency Injection** - Loose coupling antar components
- ✅ **Middleware Support** - Auth, logging, CORS, recovery
- ✅ **Type Safety** - Strongly typed models dan interfaces
- ✅ **Graceful Shutdown** - Proper cleanup saat server shutdown
- ✅ **Thread Safe** - Concurrent access dengan mutex protection
- ✅ **RESTful API** - Clean dan konsisten API design

---

## 🏗️ Project Structure

```
go-whatsapp-gateway/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
│
├── internal/
│   ├── config/
│   │   └── config.go              # Configuration management
│   │
│   ├── handler/
│   │   ├── router.go              # HTTP route setup
│   │   └── whatsapp_handler.go    # HTTP handlers
│   │
│   ├── middleware/
│   │   └── auth.go                # Auth, logging, CORS middleware
│   │
│   ├── models/
│   │   └── models.go              # Request/Response models
│   │
│   └── service/
│       └── whatsapp_service.go    # Business logic layer
│
├── pkg/
│   └── whatsapp/
│       └── client.go              # WhatsApp client wrapper
│
├── .env                           # Environment variables
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

### Architecture Layers

```
┌─────────────────────────────────────────┐
│           HTTP Request                  │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Middleware Layer                │
│  (Auth, Logging, CORS, Recovery)        │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Handler Layer                   │
│  (HTTP Request/Response handling)       │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│         Service Layer                   │
│  (Business Logic)                       │
└─────────────────┬───────────────────────┘
                  │
┌─────────────────▼───────────────────────┐
│      WhatsApp Manager (pkg)             │
│  (WhatsApp Client Management)           │
└─────────────────────────────────────────┘
```

---

## 📦 Installation

### Prerequisites

- **Go** >= 1.20
- **GCC** (for CGO)
- **SQLite**

### Quick Start

```bash
# Clone repository
git clone <your-repo>
cd go-whatsapp-gateway

# Install dependencies
go mod tidy

# Create .env file
cat > .env << EOF
PORT=3000
API_TOKEN=your-secret-token-here
EOF

# Build
CGO_ENABLED=1 go build -o wa-gateway cmd/server/main.go

# Run
./wa-gateway
```

**Output:**

```
[INFO] Starting WhatsApp Gateway - Multi Device
[INFO] Port: 3000
[SERVER] Running on port 3000
```

---

## 🔧 Configuration

Create a `.env` file in the root directory:

```env
PORT=3000
API_TOKEN=your-secret-token-here
```

| Variable    | Description                     | Default             |
| ----------- | ------------------------------- | ------------------- |
| `PORT`      | HTTP server port                | `3000`              |
| `API_TOKEN` | Bearer token for authentication | `your-secret-token` |

---

## 🚀 API Documentation

### Authentication

All protected endpoints require Bearer token:

```bash
Authorization: Bearer YOUR_API_TOKEN
```

Or via query parameter:

```bash
?token=YOUR_API_TOKEN
```

---

### Endpoints

#### 1. Health Check

```http
GET /
```

**Response:**

```json
{
  "status": "running",
  "device_count": 2
}
```

---

#### 2. List All Devices

```http
GET /devices
Authorization: Bearer YOUR_API_TOKEN
```

**Response:**

```json
{
  "success": true,
  "devices": [
    {
      "device_id": "device-1",
      "name": "Customer Service Team",
      "is_ready": true,
      "has_qr": false,
      "phone_number": "628123456789"
    }
  ]
}
```

---

#### 3. Create New Device (Auto-Generated ID)

```http
POST /device/create
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json

{
  "name": "Customer Service Team",
  "phone_number": "08123456789"
}
```

**Response:**

```json
{
  "success": true,
  "device_id": "customer-service-team-1734567890-a1b2c3d4",
  "name": "Customer Service Team",
  "message": "Device created successfully. Please scan QR code to activate."
}
```

**Note:** Device ID is automatically generated from the name with timestamp and random suffix.

---

#### 4. Connect New Device (Custom ID)

```http
POST /device/connect
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json

{
  "device_id": "customer-service-1"
}
```

**Response:**

```json
{
  "success": true,
  "device_id": "customer-service-1",
  "message": "Device connected. Please scan QR code if needed."
}
```

---

#### 5. Get QR Code

```http
GET /device/qr?device_id=customer-service-1
Authorization: Bearer YOUR_API_TOKEN
```

**Response:** HTML page with QR code image

---

#### 6. Get Device Status

```http
GET /device/status?device_id=customer-service-1
Authorization: Bearer YOUR_API_TOKEN
```

**Response:**

```json
{
  "success": true,
  "device_id": "customer-service-1",
  "name": "Customer Service Team",
  "is_ready": true,
  "has_qr": false,
  "phone_number": "628123456789"
}
```

---

#### 7. Send Message

```http
POST /device/send-message
Authorization: Bearer YOUR_API_TOKEN
Content-Type: application/json

{
  "device_id": "customer-service-1",
  "number": "08123456789",
  "message": "Hello from WhatsApp Gateway!"
}
```

**Response:**

```json
{
  "success": true,
  "device_id": "customer-service-1",
  "id": "3EB0XXXXXXXXXXXXX"
}
```

---

#### 8. Logout Device

```http
POST /device/logout?device_id=customer-service-1
Authorization: Bearer YOUR_API_TOKEN
```

**Response:**

```json
{
  "success": true,
  "device_id": "customer-service-1"
}
```

---

## 💻 Usage Example

### cURL

```bash
# Create device (auto-generated ID)
curl -X POST http://localhost:3000/device/create \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "My WhatsApp Bot",
    "phone_number": "08123456789"
  }'

# Connect device (custom ID)
curl -X POST http://localhost:3000/device/connect \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{"device_id":"my-device"}'

# Check status
curl http://localhost:3000/device/status?device_id=my-device \
  -H "Authorization: Bearer your-secret-token-here"

# Send message
curl -X POST http://localhost:3000/device/send-message \
  -H "Authorization: Bearer your-secret-token-here" \
  -H "Content-Type: application/json" \
  -d '{
    "device_id": "my-device",
    "number": "08123456789",
    "message": "Hello World!"
  }'
```

### Go Client Example

```go
package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "net/http"
)

const (
    apiBase = "http://localhost:3000"
    apiToken = "your-secret-token-here"
)

func main() {
    // Create device with auto-generated ID
    deviceID := createDevice("Sales Bot", "08123456789")

    // Or connect device with custom ID
    connectDevice("sales-bot")

    // Send message
    sendMessage(deviceID, "08123456789", "Hello from Go!")
}

func createDevice(name, phoneNumber string) string {
    payload := map[string]string{
        "name": name,
        "phone_number": phoneNumber,
    }
    body, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", apiBase+"/device/create", bytes.NewBuffer(body))
    req.Header.Set("Authorization", "Bearer "+apiToken)
    req.Header.Set("Content-Type", "application/json")

    client := &http.Client{}
    resp, _ := client.Do(req)
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    fmt.Printf("Create: %v\n", result)

    return result["device_id"].(string)
}

func connectDevice(deviceID string) {
    payload := map[string]string{"device_id": deviceID}
    body, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", apiBase+"/device/connect", bytes.NewBuffer(body))
    req.Header.Set("Authorization", "Bearer "+apiToken)
    req.Header.Set("Content-Type", "application/json")

    client := &http.Client{}
    resp, _ := client.Do(req)
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    fmt.Printf("Connect: %v\n", result)
}

func sendMessage(deviceID, number, message string) {
    payload := map[string]string{
        "device_id": deviceID,
        "number": number,
        "message": message,
    }
    body, _ := json.Marshal(payload)

    req, _ := http.NewRequest("POST", apiBase+"/device/send-message", bytes.NewBuffer(body))
    req.Header.Set("Authorization", "Bearer "+apiToken)
    req.Header.Set("Content-Type", "application/json")

    client := &http.Client{}
    resp, _ := client.Do(req)
    defer resp.Body.Close()

    var result map[string]interface{}
    json.NewDecoder(resp.Body).Decode(&result)
    fmt.Printf("Send: %v\n", result)
}
```

---

## 🏗️ Architecture Details

### 1. **cmd/server/main.go**

Entry point aplikasi. Bertanggung jawab untuk:

- Load configuration
- Initialize dependencies
- Setup HTTP server
- Handle graceful shutdown

### 2. **internal/config**

Configuration management dengan environment variables.

### 3. **internal/models**

Data structures untuk request/response. Provides type safety.

### 4. **internal/middleware**

HTTP middleware untuk cross-cutting concerns:

- `AuthMiddleware` - Bearer token validation
- `LoggingMiddleware` - Request/response logging
- `CORSMiddleware` - CORS headers
- `RecoveryMiddleware` - Panic recovery

### 5. **internal/handler**

HTTP request handlers:

- Parse HTTP requests
- Validate input
- Call service layer
- Format HTTP responses

### 6. **internal/service**

Business logic layer:

- Input validation
- Business rules
- Orchestrate pkg layer calls
- Error handling

### 7. **pkg/whatsapp**

WhatsApp client management:

- Device lifecycle management
- WhatsApp connection handling
- Thread-safe operations
- Message sending

---

## 🎯 Design Patterns Used

### 1. **Dependency Injection**

```go
// Dependencies injected via constructor
waManager := whatsapp.NewManager()
waService := service.NewWhatsAppService(waManager)
waHandler := handler.NewWhatsAppHandler(waService)
```

### 2. **Repository Pattern (Manager)**

```go
// Manager acts as repository for devices
type Manager struct {
    devices map[string]*DeviceClient
    mu      sync.RWMutex
}
```

### 3. **Middleware Pattern**

```go
// Composable middleware chain
handler = middleware.RecoveryMiddleware(handler)
handler = middleware.LoggingMiddleware(handler)
handler = middleware.CORSMiddleware(handler)
```

### 4. **Factory Pattern**

```go
// Factory methods for creating instances
func NewManager() *Manager
func NewWhatsAppService(manager *Manager) *WhatsAppService
func NewWhatsAppHandler(service *Service) *WhatsAppHandler
```

---

## 🔒 Thread Safety

Semua operations thread-safe menggunakan:

```go
// Read lock for read operations
m.mu.RLock()
defer m.mu.RUnlock()

// Write lock for write operations
m.mu.Lock()
defer m.mu.Unlock()
```

---

## 🧪 Testing

### Unit Test Example

```go
package service_test

import (
    "testing"
    "wa-gateway/internal/service"
    "wa-gateway/pkg/whatsapp"
)

func TestConnectDevice(t *testing.T) {
    manager := whatsapp.NewManager()
    service := service.NewWhatsAppService(manager)

    err := service.ConnectDevice("test-device")
    if err != nil {
        t.Errorf("Expected no error, got %v", err)
    }
}
```

Run tests:

```bash
go test ./...
```

---

## 📊 Best Practices

### 1. Error Handling

```go
// Always wrap errors with context
if err != nil {
    return fmt.Errorf("failed to connect device: %w", err)
}
```

### 2. Logging

```go
// Use structured logging
log.Printf("[INFO] Device %s connected\n", deviceID)
log.Printf("[ERROR] Failed to send message: %v\n", err)
```

### 3. Resource Cleanup

```go
// Always cleanup resources
defer deviceClient.Client.Disconnect()
defer resp.Body.Close()
```

### 4. Graceful Shutdown

```go
// Implement graceful shutdown
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
server.Shutdown(ctx)
```

---

## 🚀 Production Deployment

### Using systemd

Create `/etc/systemd/system/wa-gateway.service`:

```ini
[Unit]
Description=WhatsApp Gateway Multi Device
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/wa-gateway
ExecStart=/opt/wa-gateway/wa-gateway
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

Enable and start:

```bash
sudo systemctl enable wa-gateway
sudo systemctl start wa-gateway
sudo systemctl status wa-gateway
```

### Using Docker

```dockerfile
FROM golang:1.24-alpine AS builder

RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app
COPY . .
RUN CGO_ENABLED=1 go build -o wa-gateway cmd/server/main.go

FROM alpine:latest
RUN apk add --no-cache ca-certificates sqlite-libs

WORKDIR /app
COPY --from=builder /app/wa-gateway .

EXPOSE 3000
CMD ["./wa-gateway"]
```

Build and run:

```bash
docker build -t wa-gateway .
docker run -d -p 3000:3000 --name wa-gateway wa-gateway
```

---

## 📝 Code Style Guide

### Naming Conventions

- **Packages**: lowercase, single word (`handler`, `service`, `config`)
- **Files**: lowercase with underscores (`whatsapp_handler.go`)
- **Types**: PascalCase (`WhatsAppHandler`, `DeviceClient`)
- **Functions**: PascalCase for exported, camelCase for private
- **Variables**: camelCase (`deviceID`, `apiToken`)
- **Constants**: PascalCase or UPPER_SNAKE_CASE

### Comments

```go
// Package handler provides HTTP request handlers for WhatsApp operations.
package handler

// WhatsAppHandler handles WhatsApp-related HTTP requests.
type WhatsAppHandler struct {
    service *service.WhatsAppService
}

// NewWhatsAppHandler creates a new WhatsApp handler.
func NewWhatsAppHandler(service *service.WhatsAppService) *WhatsAppHandler {
    return &WhatsAppHandler{service: service}
}
```

---

## 🐛 Troubleshooting

### Build Errors

**Error:** `gcc not found`

```bash
# Install GCC
# Ubuntu/Debian
sudo apt install gcc

# macOS
xcode-select --install

# Windows (MSYS2)
pacman -S mingw-w64-x86_64-gcc
```

**Error:** `sqlite3.h not found`

```bash
# Ubuntu/Debian
sudo apt install libsqlite3-dev

# macOS
brew install sqlite3
```

### Runtime Errors

**Device not connecting?**

1. Check logs for error messages
2. Verify SQLite database permissions
3. Ensure internet connection is stable
4. Check if device already connected elsewhere

**QR not showing?**

1. Device might already be logged in
2. Wait a few seconds for QR generation
3. Check device status via API

---

## 📚 Additional Resources

- [Go Documentation](https://golang.org/doc/)
- [WhatsMeow Documentation](https://github.com/tulir/whatsmeow)
- [Clean Architecture](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html)

---

## 📄 License

MIT License

---

## 🤝 Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Submit a pull request

---

## ⚠️ Disclaimer

Project ini **tidak berafiliasi dengan WhatsApp / Meta**. Gunakan untuk internal tools, testing, dan automation terbatas. Penggunaan berlebihan dapat menyebabkan banned dari WhatsApp.

---

## 📧 Support

Jika ada pertanyaan atau issue, silakan buka GitHub Issue.

---

**Happy Coding! 🚀**
