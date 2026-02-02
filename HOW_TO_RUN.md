# How to Run Backend & Frontend

## Quick Start (30 Seconds)

### Option 1: Linux/Mac (Using Script)
```bash
cd /path/to/meet1
chmod +x start-services.sh
./start-services.sh
# Select option 6 for full setup
```

### Option 2: Windows (Using Script)
```cmd
cd C:\path\to\meet1
start-services.bat
# Select option 5 for full setup
```

### Option 3: Docker Compose (Any OS)
```bash
cd /path/to/meet1
export LIVEKIT_KEYS="devkey:secret"
export NODE_IP="127.0.0.1"
docker-compose -f docker-compose.prod.yml up -d
```

---

## What Gets Started

When you run the setup, these services start automatically:

| Service | Port | Purpose | URL |
|---------|------|---------|-----|
| **LiveKit Server** | 7880 | WebRTC signaling | http://localhost:7880 |
| **WebSocket** | 7881 | Real-time communication | ws://localhost:7881 |
| **TURN Server** | 7882 | NAT traversal | turn://localhost:7882 |
| **WebRTC Media** | 50000-50100 | Video/Audio streams | UDP |
| **Redis** | 6379 | Session storage | localhost:6379 |
| **Prometheus** | 9090 | Metrics | http://localhost:9090 |
| **Grafana** | 3000 | Dashboards | http://localhost:3000 |

---

## Step-by-Step Setup

### Step 1: Start Backend

Choose one method:

#### Method A: Docker Compose (Easiest)
```bash
cd /path/to/meet1

# Set environment variables
export LIVEKIT_KEYS="devkey:secret"
export NODE_IP="127.0.0.1"

# Start all services
docker-compose -f docker-compose.prod.yml up -d

# Verify
curl http://localhost:7880/health
# Should return: {"healthy": true}
```

#### Method B: Native (Requires Go)
```bash
cd backend/livekit

# Start Redis first
docker run -d -p 6379:6379 redis:7-alpine

# Create config
cat > config-dev.yaml << 'EOF'
port: 7880
bind_addresses:
  - 127.0.0.1
redis:
  address: localhost:6379
logging:
  level: debug
development: true
keys:
  devkey: secret
EOF

# Start server
go run ./cmd/server --config config-dev.yaml
```

**You should see output like:**
```
2025-01-31 22:00:00 [info] starting livekit server
2025-01-31 22:00:00 [info] listening on 0.0.0.0:7880
```

### Step 2: Setup & Run Frontend

```bash
# Navigate to frontend directory
cd frontend/client-sdk-flutter/example

# Get dependencies
flutter pub get

# List available devices
flutter devices

# Run on device/emulator
flutter run

# Or specify device
flutter run -d emulator-5554
```

**First time setup might take a few minutes.**

### Step 3: Verify Everything Works

```bash
# Test backend health
curl http://localhost:7880/health

# Create a test room
curl -X POST http://localhost:7880/livekit.RoomService/CreateRoom \
  -H "Content-Type: application/json" \
  -d '{"room": "test-room"}'

# Access Grafana
# Open: http://localhost:3000
# Login: admin/admin
```

---

## Testing the App

### In Flutter App

1. **Open the app** on your device/emulator
2. **Configure connection**:
   - Server URL: `http://localhost:7880` (or your IP)
   - Room: `test-room`
   - Name: `Your Name`
3. **Click Join**
4. You should see:
   - Local video feed
   - Audio/video indicators
   - Connection status

### Multi-User Testing

To test with multiple participants:

**Terminal 1**: Start backend
```bash
docker-compose -f docker-compose.prod.yml up -d
```

**Terminal 2 & 3**: Run Flutter app on two different devices/emulators
```bash
flutter run
```

Both should connect to the same room and see each other.

---

## Configuration

### Backend Configuration

Edit `backend/livekit/config-dev.yaml`:

```yaml
# Server settings
port: 7880
bind_addresses:
  - 127.0.0.1

# WebRTC settings
rtc:
  port_range_start: 50000
  port_range_end: 50100
  use_external_ip: false

# Database
redis:
  address: localhost:6379

# Logging
logging:
  level: debug      # or: info, warn, error
  sample: false     # set to true in production

# Development mode
development: true

# API Keys
keys:
  devkey: secret
  # Add more keys as needed
```

### Frontend Configuration

Edit `frontend/client-sdk-flutter/example/lib/main.dart`:

Find the configuration section (around line 50-100):

```dart
// Server settings
const String SERVER_URL = "http://127.0.0.1:7880";
const String API_KEY = "devkey";
const String API_SECRET = "secret";

// Room settings
String selectedRoom = "test-room";
String userName = "test-user";
```

---

## Accessing Dashboards

After services are running:

### Grafana (Monitoring)
- **URL**: http://localhost:3000
- **Username**: admin
- **Password**: admin
- **Features**: View metrics, set alerts, create dashboards

### Prometheus (Metrics)
- **URL**: http://localhost:9090
- **Features**: Query metrics, view targets

### LiveKit Admin (If Available)
- **URL**: http://localhost:8080/admin (if configured)

---

## Common Commands

### Check Services

```bash
# Docker Compose status
docker-compose -f docker-compose.prod.yml ps

# Docker logs
docker-compose -f docker-compose.prod.yml logs -f livekit

# Backend health
curl http://localhost:7880/health

# Redis connection
redis-cli ping  # Should return: PONG

# View metrics
curl http://localhost:9090/api/v1/query?query=up
```

### Manage Services

```bash
# Stop services
docker-compose -f docker-compose.prod.yml down

# Restart services
docker-compose -f docker-compose.prod.yml restart

# View all services
docker ps

# Clean up (remove containers, volumes)
docker-compose -f docker-compose.prod.yml down -v
```

### Flutter Commands

```bash
# Clean build
flutter clean

# Get dependencies
flutter pub get

# Run tests
flutter test

# Build APK (Android)
flutter build apk --release

# Build IPA (iOS)
flutter build ios --release

# View device logs
flutter logs

# Run with verbose logging
flutter run -v
```

---

## Troubleshooting

### Backend Won't Start

**Problem**: "Port 7880 already in use"
```bash
# Find and kill process
lsof -i :7880
kill -9 <PID>

# Or use different port
go run ./cmd/server --config config-dev.yaml --port 8880
```

**Problem**: "Cannot connect to Docker daemon"
```bash
# Make sure Docker Desktop is running
# Or restart Docker service
sudo systemctl restart docker
```

### Frontend Won't Connect

**Problem**: "Cannot reach backend"
```bash
# 1. Verify backend is running
curl http://localhost:7880/health

# 2. Check firewall
# Allow port 7880, 7881, 7882

# 3. Use correct IP
# If on different machine, use machine IP instead of localhost
export LIVEKIT_SERVER="http://192.168.1.100:7880"
```

**Problem**: "No devices found"
```bash
# List available devices
flutter devices

# Start emulator
flutter emulators --launch emulator_name

# Or check USB debugging for physical device
adb devices
```

### High CPU/Memory Usage

```bash
# Check resource usage
docker stats

# View logs for errors
docker-compose logs livekit | grep -i error

# Reduce verbosity
# In config.yaml, change:
logging:
  level: info    # Instead of debug
  sample: true   # Enable sampling
```

### WebRTC Connection Issues

```bash
# Check if ports are open
telnet localhost 50000  # Should timeout (UDP port)

# View WebRTC logs
flutter logs | grep -i webrtc

# Disable external IP requirement (for development)
# In config-dev.yaml:
rtc:
  use_external_ip: false
```

---

## Environment Variables

### Set Globally (Linux/Mac)

```bash
# Add to ~/.bashrc or ~/.zshrc
export LIVEKIT_KEYS="devkey:secret"
export NODE_IP="127.0.0.1"
export LOG_LEVEL="debug"

# Reload
source ~/.bashrc
```

### Set Globally (Windows)

**Using PowerShell**:
```powershell
$env:LIVEKIT_KEYS = "devkey:secret"
$env:NODE_IP = "127.0.0.1"
```

**Using Command Prompt**:
```cmd
set LIVEKIT_KEYS=devkey:secret
set NODE_IP=127.0.0.1
```

**Using System Properties**:
1. Search "Environment Variables"
2. Click "Edit the system environment variables"
3. Click "Environment Variables..."
4. Add new user/system variables

---

## Production Deployment

For production, see:
- [PRODUCTION_DEPLOYMENT_GUIDE.md](PRODUCTION_DEPLOYMENT_GUIDE.md)
- [OPERATIONS_RUNBOOK.md](OPERATIONS_RUNBOOK.md)

Key changes for production:
1. **Use proper SSL/TLS certificates**
2. **Change default API keys**
3. **Enable authentication**
4. **Setup monitoring and logging**
5. **Configure backups**
6. **Use managed Redis (Redis Cloud, AWS ElastiCache, etc.)**
7. **Deploy on Kubernetes or managed container service**

---

## Next Steps

1. ✅ Start the backend (Docker Compose easiest)
2. ✅ Setup and run the Flutter frontend
3. ✅ Test connection with multiple devices
4. ✅ Review logs and metrics in Grafana
5. ✅ Read PRODUCTION_DEPLOYMENT_GUIDE.md for production setup

---

## Quick Reference

### URLs & Ports
```
Backend API:      http://localhost:7880
WebSocket:        ws://localhost:7881
TURN:             turn://localhost:7882
Prometheus:       http://localhost:9090
Grafana:          http://localhost:3000
Redis:            localhost:6379
```

### Key Commands
```bash
# Start backend (Docker)
docker-compose -f docker-compose.prod.yml up -d

# Stop backend
docker-compose -f docker-compose.prod.yml down

# Start frontend
cd frontend/client-sdk-flutter/example && flutter run

# Check health
curl http://localhost:7880/health

# View logs
docker-compose logs -f livekit
```

### Default Credentials
```
API Key:          devkey
API Secret:       secret
Grafana User:     admin
Grafana Password: admin
```

---

## Support

- **Issues**: Check OPERATIONS_RUNBOOK.md Troubleshooting section
- **Documentation**: See PRODUCTION_DEPLOYMENT_GUIDE.md
- **GitHub**: https://github.com/livekit/livekit-server
- **Community**: https://livekit.io/join-slack

---

**Created**: January 31, 2025
**Last Updated**: January 31, 2025
**Status**: Ready to Use
