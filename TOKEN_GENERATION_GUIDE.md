# LiveKit Token Generation Setup Guide

This guide explains the token generation system implemented for your LiveKit meet application.

## Overview

The system consists of three main components:

1. **Backend Token Generation Endpoint** - Go service that generates JWT tokens
2. **Frontend Configuration Files** - Environment variables and configuration
3. **Frontend Token Service** - Flutter client that fetches tokens from the backend

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                     Flutter Frontend                             │
│  ┌─────────────────────────────────────────────────────────┐   │
│  │  ConnectPage (connect.dart)                             │   │
│  │  - Displays form for room, identity, server config      │   │
│  │  - Calls TokenService to request tokens                 │   │
│  └──────────────────────────┬────────────────────────────┬─┘   │
│                             │                            │       │
│  ┌────────────────────────────────────────────────┐     │       │
│  │  TokenService (token_service.dart)             │     │       │
│  │  - HTTP client that calls /api/token endpoint  │     │       │
│  └────────────────┬─────────────────────────────┘      │       │
│                   │                                      │       │
└───────────────────┼──────────────────────────────────────┼───────┘
                    │                                      │
         ┌──────────▼──────────────────────────┐          │
         │   HTTP POST /api/token              │          │
         │   {room, identity, metadata}        │          │
         └──────────┬───────────────────────────┘          │
                    │                                      │
┌───────────────────▼──────────────────────────────────────▼───────┐
│                    Go Backend Server                              │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  TokenService (pkg/service/tokenservice.go)              │   │
│  │  - Generates JWT tokens using auth.AccessToken           │   │
│  │  - HTTP handler for /api/token endpoint                  │   │
│  └──────────────────────────────────────────────────────────┘   │
│  ┌──────────────────────────────────────────────────────────┐   │
│  │  LiveKit Auth (github.com/livekit/protocol/auth)          │   │
│  │  - Manages cryptographic signing                         │   │
│  │  - Sets permissions and grants                           │   │
│  └──────────────────────────────────────────────────────────┘   │
└──────────────────────────────────────────────────────────────────┘
                           │
                           │ WebSocket
                           ▼
                  ┌─────────────────────┐
                  │  LiveKit Server     │
                  │  (livekit-server)   │
                  └─────────────────────┘
```

## Backend Implementation

### File: `backend/livekit/pkg/service/tokenservice.go`

This file implements the token generation service:

```go
// TokenService handles LiveKit token generation
type TokenService struct {
    apiKey    string
    apiSecret string
}

// GenerateToken generates a LiveKit access token
func (ts *TokenService) GenerateToken(room, identity string, metadata string) (string, error)

// HandleTokenRequest is the HTTP handler for token generation
func (ts *TokenService) HandleTokenRequest(w http.ResponseWriter, r *http.Request)
```

**Endpoint:**
- **URL:** `POST /api/token`
- **Request Body:**
  ```json
  {
    "room": "room-name",
    "identity": "participant-name",
    "metadata": "optional-metadata"
  }
  ```
- **Response:**
  ```json
  {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "url": ""
  }
  ```

**Features:**
- Validates room and identity are provided
- Creates JWT token with video permissions (can publish and subscribe)
- Token expires in 24 hours
- Includes participant metadata if provided

### Integration into Server

Modified `backend/livekit/pkg/service/server.go`:

1. Added `tokenService *TokenService` to `LivekitServer` struct
2. Initialize token service from config keys:
   ```go
   tokenService: newTokenServiceFromConfig(conf),
   ```
3. Register endpoint:
   ```go
   mux.HandleFunc("/api/token", s.tokenService.HandleTokenRequest)
   ```

## Frontend Configuration

### File: `frontend/client-sdk-flutter/example/.env`

Development configuration file:

```env
# Server Configuration
BACKEND_URL=http://127.0.0.1:7880
LIVEKIT_SERVER_URL=ws://127.0.0.1:7881

# Application Configuration
DEFAULT_ROOM=demo-room
DEFAULT_IDENTITY=participant-1
TOKEN_EXPIRY_HOURS=24
ENABLE_E2EE=false
```

### File: `frontend/client-sdk-flutter/example/.env.example`

Example configuration with all available options.

## Frontend Implementation

### File: `frontend/client-sdk-flutter/example/lib/services/token_service.dart`

This file provides the HTTP client for requesting tokens:

```dart
class TokenService {
  final String backendUrl;
  
  // Request a token from the backend
  Future<String> requestToken({
    required String room,
    required String identity,
    String? metadata,
  }) async
}
```

**Usage:**
```dart
final tokenService = TokenService(backendUrl: 'http://127.0.0.1:7880');
final token = await tokenService.requestToken(
  room: 'demo-room',
  identity: 'user-1',
  metadata: 'optional-data',
);
```

### File: `frontend/client-sdk-flutter/example/lib/pages/connect.dart`

Updated ConnectPage with:

1. **New UI Fields:**
   - Backend URL input
   - Room Name input
   - Identity (Participant Name) input
   - Auto-Generate Token toggle

2. **New Features:**
   - Automatic token generation from backend
   - Manual token input (still supported)
   - Configuration persistence with SharedPreferences

3. **Configuration Keys:**
   - `_storeKeyBackendUrl` - Backend server URL
   - `_storeKeyRoomName` - Room to join
   - `_storeKeyIdentity` - Participant identity
   - `_storeKeyAutoToken` - Enable auto token generation

## Usage

### Option 1: Automatic Token Generation (Recommended)

1. **On Frontend:**
   - Enter Backend URL: `http://127.0.0.1:7880`
   - Enter Room Name: `demo-room`
   - Enter Identity: `participant-1`
   - Toggle "Auto-Generate Token" ON
   - Click Connect

2. **What Happens:**
   - Frontend calls `POST /api/token` with room and identity
   - Backend generates JWT token
   - Frontend receives token and connects to LiveKit

### Option 2: Manual Token Generation

1. **Generate Token Manually:**
   ```bash
   curl -X POST http://127.0.0.1:7880/api/token \
     -H "Content-Type: application/json" \
     -d '{
       "room": "demo-room",
       "identity": "participant-1"
     }'
   ```

2. **On Frontend:**
   - Enter Server URL: `ws://127.0.0.1:7881`
   - Paste token from response
   - Toggle "Auto-Generate Token" OFF
   - Click Connect

## Configuration Values

| Component | Key | Example Value |
|-----------|-----|---------------|
| Backend | `LIVEKIT_KEYS` | `devkey: secret-32-chars-min` |
| Backend | API Key (from LIVEKIT_KEYS) | `devkey` |
| Backend | Secret Key (from LIVEKIT_KEYS) | `your-secret-key-...` |
| Frontend | Server URL | `ws://127.0.0.1:7881` |
| Frontend | Backend URL | `http://127.0.0.1:7880` |
| Frontend | E2EE Shared Key | `rJZbfe3MqgR3q218nef233mcmXC8mGGEzZ1dMmc9AUtC` |

## Security Notes

⚠️ **Important Security Considerations:**

1. **Backend Secret Should NEVER be in Frontend Code**
   - Only the API Key should be visible to frontend
   - Backend generates tokens using the secret
   - Frontend only requests tokens via HTTP

2. **HTTPS in Production**
   - Use `https://` for backend URL in production
   - Use `wss://` for LiveKit WebSocket in production

3. **CORS**
   - Backend allows CORS for token endpoint
   - In production, restrict origins to your domain

4. **Token Expiry**
   - Tokens expire in 24 hours
   - Frontend should handle token refresh before expiry

5. **API Rate Limiting**
   - Consider implementing rate limiting on `/api/token` endpoint
   - Prevent token request abuse

## Environment Variables

To override defaults at runtime:

```bash
# Backend
export LIVEKIT_KEYS="devkey: secret-key-at-least-32-chars"

# Frontend (if using environment variables)
export URL="ws://custom-server:7881"
export TOKEN="jwt-token-here"
export BACKEND_URL="http://custom-backend:7880"
export ROOM="custom-room"
export IDENTITY="custom-identity"
export E2EEKEY="e2ee-shared-key"
```

## Troubleshooting

### Backend Token Endpoint Not Found

**Error:** `404 page not found` when calling `/api/token`

**Solution:**
- Ensure backend is running: `docker-compose -f docker-compose.prod.yml ps`
- Check if livekit-server is healthy
- Try: `curl http://localhost:7880/api/token`

### Token Generation Failed

**Error:** `failed to get token from backend`

**Solution:**
- Check backend logs: `docker-compose -f docker-compose.prod.yml logs livekit-server`
- Verify backend URL is correct in frontend
- Ensure room name and identity are provided
- Check if backend has valid LIVEKIT_KEYS

### Connection Failed with Token

**Error:** `invalid token` or `authentication failed`

**Solution:**
- Token may have expired (> 24 hours)
- Request new token from backend
- Verify token is valid JWT (decode at jwt.io)
- Check server URL matches token's server

## Testing

### Test Token Endpoint

```bash
# Request a token
curl -X POST http://127.0.0.1:7880/api/token \
  -H "Content-Type: application/json" \
  -d '{
    "room": "test-room",
    "identity": "test-participant",
    "metadata": "test-metadata"
  }'

# Response
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "url": ""
}
```

### Decode Token

```bash
# Decode and verify token (requires jwt-cli)
jwt decode "your-token-here"
```

## Next Steps

1. **Test in Development**
   - Start all services: `docker-compose -f docker-compose.prod.yml up -d`
   - Run Flutter app
   - Test token generation flow

2. **Production Deployment**
   - Set strong `LIVEKIT_KEYS` value
   - Use HTTPS/WSS
   - Configure proper CORS origins
   - Add rate limiting
   - Set up monitoring and logging

3. **Enhancement Ideas**
   - Add user authentication to token endpoint
   - Implement token refresh mechanism
   - Add token revocation
   - Implement permission levels (publish only, subscribe only, etc.)
   - Add audit logging for token generation

## References

- [LiveKit Auth Documentation](https://docs.livekit.io/guides/access-tokens)
- [LiveKit Server Configuration](https://docs.livekit.io/deploy/deployment#configuration)
- [Flutter HTTP Client](https://pub.dev/packages/http)
- [Go Echo Framework](https://echo.labstack.com/)
