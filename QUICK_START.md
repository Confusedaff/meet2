# Quick Start Guide - Token Generation

## Prerequisites

Your services should be running:
```bash
docker-compose -f docker-compose.prod.yml ps
```

All containers should show "healthy" status.

## Backend Configuration

Your backend is already configured with:
- **API Key:** `devkey`
- **Secret:** `your-secret-key-must-be-at-least-32-characters-long-like-thissecret` (set in `.env`)
- **Token Endpoint:** `POST http://127.0.0.1:7880/api/token`

## Test Token Generation (Quick Test)

### Using curl:
```bash
curl -X POST http://127.0.0.1:7880/api/token \
  -H "Content-Type: application/json" \
  -d '{
    "room": "demo-room",
    "identity": "test-user",
    "metadata": "test"
  }'
```

### Expected Response:
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "url": ""
}
```

## Frontend Configuration

Your frontend is pre-configured with:
- **Backend URL:** `http://127.0.0.1:7880`
- **LiveKit Server:** `ws://127.0.0.1:7881`
- **Default Room:** `demo-room`

## Running the Frontend

### Option 1: Automatic Token Generation (Easiest)

1. Open the Flutter app
2. On the Connect page, you'll see:
   - Server URL: `ws://127.0.0.1:7881`
   - Backend URL: `http://127.0.0.1:7880`
   - Room Name: `demo-room`
   - Identity: `participant-1`
   - Toggle: "Auto-Generate Token" → **ON**
3. Click **Connect**
4. The app will:
   - Send request to backend with room + identity
   - Receive JWT token
   - Connect to LiveKit with that token

### Option 2: Manual Token (If You Need Custom Tokens)

1. Generate token using curl (see Test section above)
2. Copy the token from response
3. On the Connect page:
   - Toggle: "Auto-Generate Token" → **OFF**
   - Paste token into "Token" field
4. Click **Connect**

## Verify It's Working

### Check Backend Logs:
```bash
docker-compose -f docker-compose.prod.yml logs livekit-server -f
```

You should see logs like:
```
generated token, room=demo-room, identity=participant-1
```

### Check Connection:
- App should show "Connecting..."
- Then transition to video preview
- Room participants should appear

## Troubleshooting

### "Failed to get token from backend"
- Check backend is running: `docker-compose -f docker-compose.prod.yml ps`
- Verify backend URL is correct in app
- Check backend logs: `docker-compose -f docker-compose.prod.yml logs livekit-server`

### "404 page not found" from /api/token
- Rebuild/restart backend: `docker-compose -f docker-compose.prod.yml up -d --force-recreate livekit-server`
- Check logs to see if service started

### "Connection failed" after getting token
- Token may be invalid - generate new one
- Check LiveKit server is running and healthy
- Verify WebSocket URL is correct

## Configuration Files

- **Backend config:** `C:\Me\Opencode\meet1\.env` (contains LIVEKIT_KEYS)
- **Frontend config:** `C:\Me\Opencode\meet1\frontend\client-sdk-flutter\example\.env`

## Next Steps

1. **Test with multiple users:**
   - Open app on multiple devices
   - Each gets unique identity
   - All join same room
   - Should see each other's video

2. **Customize:**
   - Change room names
   - Set custom metadata
   - Configure different identities

3. **Production:**
   - Switch to HTTPS/WSS URLs
   - Update backend and frontend URLs
   - Use strong secret key
   - Implement user authentication on token endpoint

## References

- Full Guide: `TOKEN_GENERATION_GUIDE.md`
- Backend Code: `backend/livekit/pkg/service/tokenservice.go`
- Frontend Code: `frontend/client-sdk-flutter/example/lib/services/token_service.dart`
- Connection UI: `frontend/client-sdk-flutter/example/lib/pages/connect.dart`
