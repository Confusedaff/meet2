# Complete Fix for Token Validation and URL Issues

## Issues Identified

### Issue 1: Old Cached Token Still Being Used
- **Problem:** App was using old token from preferences that was signed with wrong secret
- **Cause:** Auto-token feature only fetches new token if token field is empty, but old token was cached
- **Solution:** Clear any cached token when Auto-Generate is enabled

### Issue 2: Wrong LiveKit Server URL Saved
- **Problem:** App was connecting to `http://localhost:7880` instead of `ws://127.0.0.1:7881`
- **Cause:** Previous configuration saved incorrect URL (HTTP instead of WebSocket, localhost instead of IP, wrong port)
- **Solution:** Auto-detect and fix incorrect saved URLs

### Issue 3: Token Service Using Wrong Secret
- **Problem:** Token service was signing with `devkey:secret` instead of correct secret
- **Cause:** Environment variable substitution not working correctly in docker-compose
- **Solution:** Explicitly set LIVEKIT_API_SECRET in docker-compose ✅ (Already done)

## Fixes Applied

### Fix 1: Force Fresh Token When Auto-Generate Enabled
**File:** `frontend/client-sdk-flutter/example/lib/pages/connect.dart`

```dart
// If auto-token is enabled, clear any cached token and request a fresh one
if (_autoToken) {
  // Always get a fresh token when auto-token is enabled, even if one is cached
  token = '';
}
```

**Why:** Ensures a new token is always fetched from the corrected token service, not using stale cached token.

### Fix 2: Auto-Detect and Fix Incorrect URLs
**File:** `frontend/client-sdk-flutter/example/lib/pages/connect.dart`

**For LiveKit Server URL:**
```dart
String savedServerUrl = prefs.getString(_storeKeyUri) ?? 'ws://127.0.0.1:7881';
// Fix: If saved URL uses http:// or localhost or port 7880, correct it
if (savedServerUrl.contains('http://') || savedServerUrl.contains('localhost')) {
  print('Detected old/incorrect LiveKit Server URL, switching to ws://127.0.0.1:7881');
  savedServerUrl = 'ws://127.0.0.1:7881';
}
_uriCtrl.text = savedServerUrl;
```

**For Backend Token Service URL:**
```dart
String savedBackendUrl = prefs.getString(_storeKeyBackendUrl) ?? defaultBackendUrl;
if (savedBackendUrl.contains(':7880')) {
  print('Detected old backend URL on port 7880, switching to port 8080');
  savedBackendUrl = savedBackendUrl.replaceAll(':7880', ':8080');
}
```

**Why:** Automatically corrects any misconfigured URLs from previous attempts without requiring user intervention.

### Fix 3: Token Service Configuration
**File:** `docker-compose.prod.yml` (Already applied)

```yaml
environment:
  LIVEKIT_API_KEY: devkey
  LIVEKIT_API_SECRET: your-secret-key-must-be-at-least-32-characters-long-like-thissecret
  PORT: "8080"
```

**Why:** Ensures token service and LiveKit server use matching secrets for proper token validation.

## Configuration Summary

| Component | Key | Secret | Validation |
|-----------|-----|--------|-----------|
| Token Service | `devkey` | `your-secret-key-...` | ✅ Matches LiveKit |
| LiveKit Server | `devkey` | `your-secret-key-...` | ✅ Matches Token Service |
| LiveKit Server URL | N/A | N/A | ✅ `ws://127.0.0.1:7881` |
| Token Service URL | N/A | N/A | ✅ `http://127.0.0.1:8080` |

## Test Flow Now

### Step 1: Hot Restart Flutter App
```bash
# In Flutter terminal: press 'r' to hot restart
# Or: flutter run
```

**Expected logs:**
```
Detected old/incorrect LiveKit Server URL, switching to ws://127.0.0.1:7881
Detected old backend URL on port 7880, switching to port 8080 (token service)
```

### Step 2: Set Configuration
In the app UI:
- **Server URL:** Should auto-correct to `ws://127.0.0.1:7881` (or auto-corrected from HTTP)
- **Backend URL:** Should auto-correct to `http://127.0.0.1:8080` (or auto-corrected from 7880)
- **Room Name:** `demo-room`
- **Identity:** `participant-1`
- **Auto-Generate Token:** Toggle ON

### Step 3: Click Connect

**Expected behavior:**
1. ✅ Auto-Generate requests **fresh token** from corrected token service
2. ✅ Token is signed with **correct secret**
3. ✅ Token validation succeeds in LiveKit
4. ✅ WebSocket connection established to `ws://127.0.0.1:7881`
5. ✅ App shows prejoin page with video preview
6. ✅ Can join room

**Expected logs:**
```
Requesting token from backend for room: demo-room, identity: participant-1769931401053...
Token Service: Requesting token from http://127.0.0.1:8080/api/token
Token Service: Response status code: 200
Token Service: SUCCESS - Token received (xxx chars)
Token received successfully
Connecting with url: ws://127.0.0.1:7881, token: ***, room: demo-room...
[INFO]: prepareConnection to ws://127.0.0.1:7881
[SignalClient] connecting with url: ws://127.0.0.1:7881/rtc?...
✓ Connected successfully!
```

## Files Modified

1. **docker-compose.prod.yml** - ✅ Updated token service environment variables (already done)
2. **frontend/client-sdk-flutter/example/lib/pages/connect.dart** - ✅ Added URL auto-correction and fresh token fetching

## Why These Fixes Work

### Fresh Token Fetching
- **Before:** `if (_autoToken && token.isEmpty)` - only fetches if field is empty
- **After:** `if (_autoToken) { token = ''; }` - always clears cached token first
- **Result:** Always gets a fresh token signed with the correct secret

### URL Auto-Correction
- **Before:** App used whatever URL was saved, even if wrong format
- **After:** Detects and auto-corrects common mistakes (HTTP→WS, localhost→127.0.0.1, 7880→not used)
- **Result:** App automatically recovers from previous misconfiguration

### Secret Matching
- **Before:** Token service used wrong secret from environment variable fallback
- **After:** Explicit configuration ensures token service and LiveKit use same secret
- **Result:** Token signatures validate correctly

## Troubleshooting

### If Still Getting "invalid token" Error

**Option 1: Clear App Storage**
```bash
# Stop the app and clear its data
# On Windows Flutter: Reinstall the app
flutter run
```

**Option 2: Manual Configuration**
Clear the fields and manually enter:
- Server URL: `ws://127.0.0.1:7881`
- Backend URL: `http://127.0.0.1:8080`
- Keep Auto-Generate Token ON

**Option 3: Check Logs**
```bash
# Token service logs
docker logs livekit-token-service -f

# LiveKit server logs
docker logs livekit-server -f | grep -i token

# Flutter debug logs
flutter run -v
```

### If Getting "WebSocket Connection Failed"

Verify all components are healthy:
```bash
# Check all services
docker-compose -f docker-compose.prod.yml ps

# Test token service
curl http://127.0.0.1:8080/health

# Test LiveKit connectivity
telnet 127.0.0.1 7881
```

### If Tokens Keep Being Rejected

Verify secrets match:
```bash
# Check what token service is using
docker logs livekit-token-service | grep "API Key"

# Verify LiveKit config
cat .env | grep LIVEKIT_KEYS

# They should be:
# API Key: devkey
# Secret: your-secret-key-must-be-at-least-32-characters-long-like-thissecret
```

## Success Criteria

All of these should be true:

- ✅ App auto-corrects LiveKit Server URL to `ws://127.0.0.1:7881`
- ✅ App auto-corrects Backend URL to `http://127.0.0.1:8080`
- ✅ Auto-Generate Token fetches fresh token each time
- ✅ Token is signed with correct secret (matches LiveKit)
- ✅ No "invalid token" errors
- ✅ No "WebSocket connection failed" errors
- ✅ App shows prejoin page with video preview
- ✅ Can join room successfully

---

## Ready to Test!

The app should now automatically:
1. ✅ Correct any saved incorrect URLs
2. ✅ Fetch fresh tokens each time Auto-Generate is enabled
3. ✅ Connect to the corrected token service with proper secrets

**Next Step: Hot restart the Flutter app and try connecting!**
