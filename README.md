# 🚀 Feature Flag System

A high-performance, production-ready Feature Flag system built with Go, PostgreSQL, and Redis. This system allows you to decouple code deployment from feature release, enabling safe rollouts, A/B testing, and instant kill switches.

## ✨ Key Features

- **Phase 1: Flag Management (CRUD)**: Manage flags via a REST API with API Key protection.
- **Phase 2: Targeted Evaluation**: Evaluates flags based on user attributes (e.g., email, role).
- **Phase 3: Percentage Rollout**: Smoothly roll out features to a fraction of your user base using consistent hashing.
- **Phase 4: High Performance**: Redis integration for sub-millisecond evaluation latency.
- **Phase 5: Simple SDK**: Easy-to-use Go client for integrating into your applications.
- **Phase 6: Production Ready**: Structured logging (zap), API Key authentication, and evaluation metrics.

## 🏗️ System Architecture

```mermaid
graph TD
    User([User App]) -->|IsEnabled| SDK[Go SDK]
    SDK -->|POST /evaluate| API[Feature Flag API]
    API -->|Cache Check| Redis[(Redis Cache)]
    API -->|DB Fallback| DB[(PostgreSQL)]
    Admin([Developer/Admin]) -->|CRUD| API
    API -->|Invalidate| Redis
```

## 🛠️ Technology Stack

- **Backend**: Go (Gin Gonic)
- **Database**: PostgreSQL (GORM)
- **Cache**: Redis
- **Logging**: Zap (Uber)
- **Containerization**: Docker Compose

## 🚀 Getting Started

### Prerequisites
- Go 1.21+
- Docker & Docker Compose

### 1. Setup Infrastructure
Start PostgreSQL and Redis:
```bash
docker compose up -d
```

### 2. Run the Server
```bash
go run main.go
```
The server will start on `http://localhost:8085`.

### 3. Basic CRUD (Example)
Create a new flag (requires `X-API-Key: secret-api-key`):
```bash
curl -X POST http://localhost:8085/flags \
-H "X-API-Key: secret-api-key" \
-H "Content-Type: application/json" \
-d '{"key": "new-ui", "name": "New Dashboard UI", "enabled": true}'
```

## 📦 SDK Usage

```go
import "github.com/alfarizi/feature-flag/sdk"

client := sdk.NewClient("http://localhost:8085")

if client.IsEnabled("new-ui", "user_123", nil) {
    // Show new UI
}
```

## 📊 Monitoring & Metrics

Evaluations are automatically tracked in Redis. You can view evaluation counts for a specific flag:
```bash
redis-cli get metrics:eval:new-ui
```

## 🧑‍💻 Development
Run the SDK demo to see the system in action:
```bash
go run examples/sdk_demo.go
```
