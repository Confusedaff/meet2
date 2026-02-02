# Complete Setup Guide - Backend & Frontend

## Overview

This project has two main components:

1. **Backend**: LiveKit WebRTC Server (Go)
2. **Frontend**: Flutter Mobile SDK & Examples

## Table of Contents
1. [Backend Setup](#backend-setup)
2. [Frontend Setup](#frontend-setup)
3. [Running Locally](#running-locally)
4. [Testing](#testing)
5. [Troubleshooting](#troubleshooting)

---

## Backend Setup

### Prerequisites

```bash
# Check Go version (1.24.0+ required)
go version

# Check Docker
docker --version
docker-compose --version
```

### Option 1: Quick Start with Docker Compose (Recommended)

This is the easiest way to run everything locally:

```bash
cd /path/to/meet1

# 1. Generate API keys
export LIVEKIT_KEYS="devkey:secret"
export NODE_IP="127.0.0.1"

# 2. Start all services (LiveKit, Redis, Prometheus, Grafana)
docker-compose -f docker-compose.prod.yml up -d

# 3. Verify services are running
docker-compose -f docker-compose.prod.yml ps

# 4. Check health
curl http://localhost:7880/health
```

**Access Points**:
- LiveKit API: `http://localhost:7880`
- Grafana: `http://localhost:3000` (admin/admin)
- Prometheus: `http://localhost:9090`
- Redis: `localhost:6379`

**To stop**:
```bash
docker-compose -f docker-compose.prod.yml down
```

### Option 2: Run Backend Locally (Development)

If you want to run the backend directly on your machine:

```bash
cd backend/livekit

# 1. Install dependencies
go mod download

# 2. Start Redis (Docker container)
docker run -d -p 6379:6379 redis:7-alpine

# 3. Create development config
cat > config-dev.yaml << 'EOF'
port: 7880
bind_addresses:
  - 127.0.0.1

rtc:
  port_range_start: 50000
  port_range_end: 50100
  use_external_ip: false

redis:
  address: localhost:6379

logging:
  level: debug
  sample: false

development: true

keys:
  devkey: secret
EOF

# 4. Run the server
go run ./cmd/server --config config-dev.yaml

# 5. You should see output like:
# 2025-01-31 22:00:00 [info] starting livekit server
# 2025-01-31 22:00:00 [info] using single-node routing
```

**To verify it's running**:
```bash
curl http://localhost:7880/health
# Should return: {"healthy": true}
```

### Option 3: Run Backend with Kubernetes

For production/advanced setup:

```bash
# 1. Apply Kubernetes deployment
kubectl apply -f livekit-k8s-deployment.yaml

# 2. Check status
kubectl get pods -n livekit

# 3. Port forward for local access
kubectl port-forward -n livekit svc/livekit-service 7880:7880

# 4. Test
curl http://localhost:7880/health
```

---

## Frontend Setup

### Flutter Mobile Client

The frontend is a Flutter mobile application that connects to the LiveKit backend.

#### Prerequisites

```bash
# 1. Install Flutter SDK
# Download from: https://flutter.dev/docs/get-started/install
flutter --version

# 2. Ensure you have a device/emulator
flutter devices

# 3. For iOS: Xcode command line tools
xcode-select --install

# 4. For Android: Android SDK
echo $ANDROID_HOME
```

#### Build & Run Flutter App

```bash
cd frontend/client-sdk-flutter/example

# 1. Get dependencies
flutter pub get

# 2. Run on device/emulator
flutter run

# 3. Or run specific platform
flutter run -d <device-id>  # See: flutter devices
```

#### Configure Connection to Backend

The Flutter app needs to connect to your LiveKit backend. Edit the configuration:

```bash
# Edit the app configuration
# File: frontend/client-sdk-flutter/example/lib/main.dart

# Look for connection settings (usually around line 50-100)
# Update to point to your backend:

# Development/Local
const String SERVER_URL = "http://127.0.0.1:7880";
const String API_KEY = "devkey";
const String API_SECRET = "secret";

# Or if using Docker
const String SERVER_URL = "http://<your-ip>:7880";
```

#### Generate Test Token

To test the Flutter app, you need a valid token:

```bash
# Using the LiveKit CLI
cd backend/livekit

# Generate a join token
go run ./cmd/server create-join-token \
  --room "test-room" \
  --identity "test-user"

# Or programmatically in Go:
# See: https://docs.livekit.io/reference/server-apis/access-tokens
```

---

## Running Locally (Full Stack)

### Setup 1: Backend + Frontend (Recommended for Development)

```bash
# Terminal 1: Start Backend (Docker)
cd /path/to/meet1
docker-compose -f docker-compose.prod.yml up -d

# Wait for services to be ready
sleep 5

# Verify
curl http://localhost:7880/health

# Terminal 2: Build and run Flutter app
cd frontend/client-sdk-flutter/example
flutter pub get
flutter run

# Select your device when prompted
```

### Setup 2: Backend + Frontend (All Native)

```bash
# Terminal 1: Start Redis
docker run -d -p 6379:6379 redis:7-alpine

# Terminal 2: Start LiveKit Server
cd backend/livekit
go run ./cmd/server --config config-dev.yaml

# Terminal 3: Run Flutter app
cd frontend/client-sdk-flutter/example
flutter pub get
flutter run
```

### Setup 3: Complete Docker Stack

```bash
# Everything in containers
docker-compose -f docker-compose.prod.yml up -d

# For testing via CLI (create a test client):
cd backend/livekit

# Create a room
curl -X POST http://localhost:7880/livekit.RoomService/CreateRoom \
  -H "Content-Type: application/json" \
  -d '{
    "room": "test-room",
    "max_participants": 10,
    "empty_timeout": 300
  }'

# List rooms
curl http://localhost:7880/livekit.RoomService/ListRooms
```

---

## Testing

### Backend Health Checks

```bash
# Health endpoint
curl http://localhost:7880/health

# Create room
curl -X POST http://localhost:7880/livekit.RoomService/CreateRoom \
  -H "Content-Type: application/json" \
  -d '{"room": "test"}'

# List rooms
curl http://localhost:7880/livekit.RoomService/ListRooms

# Get room info
curl http://localhost:7880/livekit.RoomService/ListRooms | grep -o '"name":"[^"]*"'
```

### Frontend Testing

1. **Build APK** (Android):
   ```bash
   cd frontend/client-sdk-flutter/example
   flutter build apk --release
   # Output: build/app/outputs/apk/release/app-release.apk
   ```

2. **Build IPA** (iOS):
   ```bash
   cd frontend/client-sdk-flutter/example
   flutter build ios --release
   ```

3. **Test Connection**:
   - Launch the app
   - Enter server URL: `http://<backend-ip>:7880`
   - Enter room name: `test-room`
   - Join the room
   - You should see video/audio streams

### Load Testing

```bash
# Test with multiple participants
cd backend/livekit

# Generate multiple tokens
for i in {1..5}; do
  TOKEN=$(go run ./cmd/server create-join-token \
    --room "test-room" \
    --identity "user-$i")
  echo "Token $i: $TOKEN"
done

# Use tokens to connect multiple Flutter instances
```

---

## Configuration Files

### Backend Configuration (config-dev.yaml)

```yaml
# Server
port: 7880
bind_addresses:
  - 127.0.0.1

# WebRTC
rtc:
  port_range_start: 50000
  port_range_end: 50100
  use_external_ip: false

# Database
redis:
  address: localhost:6379
  password: ""
  db: 0

# Logging
logging:
  level: debug      # debug, info, warn, error
  sample: false     # true in production

# Development mode (disables strict validation)
development: true

# API Keys
keys:
  devkey: secret
  another-key: another-secret
```

### Frontend Configuration (Flutter)

Edit `frontend/client-sdk-flutter/example/lib/main.dart`:

```dart
// Server configuration
const String SERVER_URL = "http://127.0.0.1:7880";
const String API_KEY = "devkey";
const String API_SECRET = "secret";

// Room and user info
String roomName = "test-room";
String userName = "test-user";

// For production, load from environment or config file
```

---

## Environment Variables

### Backend

```bash
# Server
export PORT=7880
export NODE_IP=127.0.0.1

# Redis
export REDIS_HOST=localhost:6379
export REDIS_PASSWORD=

# Logging
export LOG_LEVEL=debug

# API Keys
export LIVEKIT_KEYS="devkey:secret"

# Development
export DEVELOPMENT=true
```

### Frontend

```bash
# In your shell before running
export LIVEKIT_SERVER="http://127.0.0.1:7880"
export LIVEKIT_API_KEY="devkey"
export LIVEKIT_API_SECRET="secret"
```

---

## Troubleshooting

### Backend Won't Start

```bash
# Check if port is already in use
lsof -i :7880

# Kill existing process
kill -9 <PID>

# Or use different port
go run ./cmd/server --config config-dev.yaml --port 8880
```

### Redis Connection Error

```bash
# Check if Redis is running
redis-cli ping
# Should return: PONG

# Start Redis if not running
docker run -d -p 6379:6379 redis:7-alpine

# Check connection
redis-cli -h localhost -p 6379 ping
```

### Flutter App Can't Connect

```bash
# 1. Check backend is running
curl http://localhost:7880/health

# 2. Check firewall
# Allow port 7880, 7881, 7882
# Allow UDP ports 50000-50100

# 3. Check Flutter logs
flutter logs

# 4. Try with explicit IP
# Instead of localhost, use your machine's IP
export LIVEKIT_SERVER="http://192.168.1.100:7880"
```

### WebRTC Connection Issues

```bash
# Check if WebRTC ports are open
telnet localhost 50000  # Should fail (UDP port)
netstat -tuln | grep 500

# For development, disable external IP requirement
# In config-dev.yaml, set:
rtc:
  use_external_ip: false
```

### High CPU/Memory Usage

```bash
# Check resource usage
docker stats

# Reduce log level
# In config-dev.yaml, set:
logging:
  level: info    # Instead of debug
  sample: true   # Enable sampling
```

---

## Development Workflow

### Step 1: Start Services

```bash
# Option A: Docker (easiest)
docker-compose -f docker-compose.prod.yml up -d

# Option B: Local development
cd backend/livekit
go run ./cmd/server --config config-dev.yaml
```

### Step 2: Configure Frontend

```bash
cd frontend/client-sdk-flutter/example
# Edit lib/main.dart with your backend URL
```

### Step 3: Run App

```bash
flutter pub get
flutter run
```

### Step 4: Test

1. Open app on device
2. Enter room name
3. Click "Join"
4. You should see a test pattern or camera feed

### Step 5: Debug

```bash
# View logs
flutter logs

# Enable debug mode
flutter run -v

# Connect debugger
flutter attach
```

---

## Production Deployment

For production deployment, see:
- [PRODUCTION_DEPLOYMENT_GUIDE.md](../PRODUCTION_DEPLOYMENT_GUIDE.md)
- [OPERATIONS_RUNBOOK.md](../OPERATIONS_RUNBOOK.md)

Key points:
1. Use Docker Compose or Kubernetes for backend
2. Build release APK/IPA for frontend
3. Configure proper SSL/TLS certificates
4. Setup monitoring and logging
5. Configure API keys securely

---

## Common Commands

### Backend

```bash
# Build
cd backend/livekit
go build -o livekit-server ./cmd/server

# Run
./livekit-server --config config-dev.yaml

# Test
go test ./...

# Generate documentation
go doc ./pkg/...
```

### Frontend

```bash
# Get dependencies
flutter pub get

# Run
flutter run

# Build
flutter build apk --release    # Android
flutter build ios --release    # iOS
flutter build web --release    # Web (if supported)

# Test
flutter test

# Clean
flutter clean
```

### Docker

```bash
# Start
docker-compose -f docker-compose.prod.yml up -d

# Stop
docker-compose -f docker-compose.prod.yml down

# Logs
docker-compose -f docker-compose.prod.yml logs -f livekit

# Clean
docker-compose -f docker-compose.prod.yml down -v
```

---

## Next Steps

1. **Start with Docker Compose** - Easiest way to get running
2. **Test with Flutter app** - Verify connection works
3. **Read documentation** - QUICKSTART.md, PRODUCTION_DEPLOYMENT_GUIDE.md
4. **Configure production** - Update config files, add SSL, setup monitoring
5. **Deploy** - Use provided deployment scripts and guides

---

## Quick Reference

| Component | Port | URL |
|-----------|------|-----|
| LiveKit API | 7880 | http://localhost:7880 |
| WebSocket | 7881 | ws://localhost:7881 |
| TURN | 7882 | turn://localhost:7882 |
| WebRTC Media | 50000-50100 | UDP |
| Prometheus | 9090 | http://localhost:9090 |
| Grafana | 3000 | http://localhost:3000 |
| Redis | 6379 | localhost:6379 |

---

**Created**: January 31, 2025
**Last Updated**: January 31, 2025
**Status**: Ready for Use
