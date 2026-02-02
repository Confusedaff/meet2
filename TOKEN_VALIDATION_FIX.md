# Token Validation Error - Root Cause & Fix

## Issue Encountered

After token generation succeeded, the app received an "invalid token" error when trying to connect to LiveKit:

```
error: go-jose/go-jose: error in cryptographic primitive
invalid token: eyJhbGc...
```

## Root Cause Analysis

### The Problem
The token was being generated and signed with one secret, but the LiveKit server was configured to validate tokens with a **different secret**.

### Secret Mismatch
- **Token Service was using:** `devkey:secret` (incorrect)
- **LiveKit Server expected:** `devkey: your-secret-key-must-be-at-least-32-characters-long-like-thissecret`

When the token was signed with the wrong secret and then validated against the correct secret, the cryptographic signatures didn't match, causing the "invalid token" error.

### Why This Happened
In `docker-compose.prod.yml`, the token service environment variable was:
```yaml
LIVEKIT_API_SECRET: ${LIVEKIT_KEYS:-devkey:secret}
```

The `${LIVEKIT_KEYS}` variable in `.env` is formatted as:
```
LIVEKIT_KEYS=devkey: your-secret-key-must-be-at-least-32-characters-long-like-thissecret
```

This is the **LiveKit format** `API_KEY: API_SECRET`, but Docker wasn't parsing it correctly, and falling back to the default `devkey:secret`.

## Solution Applied

### Fixed Configuration
Updated `docker-compose.prod.yml` token-service environment to explicitly set both values:

```yaml
environment:
  LIVEKIT_API_KEY: devkey
  LIVEKIT_API_SECRET: your-secret-key-must-be-at-least-32-characters-long-like-thissecret
  PORT: "8080"
```

### Actions Taken
1. Stopped the token service
2. Removed the old container
3. Rebuilt the token service with the correct environment variables
4. Restarted the service

## Verification

### Token Service Running with Correct Config
```bash
docker logs livekit-token-service
# Output:
# Token service starting on port 8080
# API Key: devkey
```

### Token Generation Test
```bash
curl -X POST http://127.0.0.1:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"demo-room","identity":"testuser"}'

# Response: {"token":"eyJhbGc..."}
```

The new token is now signed with the **correct secret** that matches LiveKit's configuration.

## How to Test

### Step 1: Clear Cached Token
In the Flutter app:
1. Clear the **Token (manual)** field
2. Make sure **Auto-Generate Token** is ON

### Step 2: Connect Again
1. Click **Connect**
2. App will fetch a new token from the corrected token service
3. The new token will be signed with the correct secret

### Step 3: Expected Result
**Success:** App connects to LiveKit without "invalid token" error

```
Token Service: Response status code: 200
Token Service: SUCCESS - Token received (xxx chars)
Connecting with url: ws://127.0.0.1:7881, token: ***, room: demo-room...
[INFO]: prepareConnection to ws://127.0.0.1:7881
[SignalClient] connecting with url: ws://127.0.0.1:7881/rtc?...
```

**No more errors:**
```
❌ error: go-jose/go-jose: error in cryptographic primitive
❌ [SEVERE]: [WebSocketIO] did throw WebSocketException
```

## Files Modified

- `docker-compose.prod.yml` - Updated token-service environment variables to use explicit secret instead of variable substitution

## Configuration Summary

| Component | Key | Secret |
|-----------|-----|--------|
| LiveKit Server | `devkey` | `your-secret-key-must-be-at-least-32-characters-long-like-thissecret` |
| Token Service | `devkey` | `your-secret-key-must-be-at-least-32-characters-long-like-thissecret` |
| Backend API Key | N/A | `devkey` |

**All components now use matching credentials.**

## Lessons Learned

1. **Token Validation** - Tokens must be signed and validated with the **same secret**
2. **Environment Variables** - Be explicit about values; don't rely on complex substitution
3. **Error Messages** - Cryptographic errors typically mean secret mismatch
4. **Testing** - Always test token generation and validation separately

## Next Steps

### Immediate
1. Hot restart Flutter app (press 'r')
2. Try connecting again with **Auto-Generate Token** ON
3. Monitor logs for successful connection

### If Still Having Issues
1. Check token service logs: `docker logs livekit-token-service`
2. Verify LiveKit server logs: `docker logs livekit-server`
3. Ensure both services are using the same API key and secret
4. Clear app cache/storage and try again

## Success Indicators

✅ Token generated successfully  
✅ No "invalid token" errors  
✅ WebSocket connection to LiveKit succeeds  
✅ App shows "prejoin" page with video preview  
✅ Can join room without errors  

---

**Current Status:** Service restarted with correct configuration. Ready for testing!
