# Token Service Port Fix - Explanation & Solution

## Problem Identified

The Flutter app was trying to fetch tokens from `http://127.0.0.1:7880/api/token` instead of the correct port `http://127.0.0.1:8080/api/token`.

### Root Cause

**Port 7880** is the **LiveKit HTTP API** port (not the token service)  
**Port 8080** is the **Token Service** port (what we need)

The app had previously saved the incorrect port (7880) to its local preferences (SharedPreferences), and this incorrect value was being reused when the app restarted.

## Solution Applied

### Code Fix in `connect.dart`

Added automatic port correction in the `_readPrefs()` method that:

1. Detects if the saved backend URL uses the old incorrect port 7880
2. Automatically corrects it to port 8080
3. Logs the correction for debugging

**Before:**
```dart
_backendUrlCtrl.text = ... 
    : prefs.getString(_storeKeyBackendUrl) ?? defaultBackendUrl;
```

**After:**
```dart
String savedBackendUrl = prefs.getString(_storeKeyBackendUrl) ?? defaultBackendUrl;
if (savedBackendUrl.contains(':7880')) {
  print('Detected old backend URL on port 7880, switching to port 8080 (token service)');
  savedBackendUrl = savedBackendUrl.replaceAll(':7880', ':8080');
}
_backendUrlCtrl.text = ... : savedBackendUrl;
```

## How to Test

### Step 1: Hot Restart the Flutter App

```bash
# In the Flutter app terminal, press 'r' for hot restart
# Or run:
flutter run
```

### Step 2: Verify the Port is Corrected

In the Flutter debug console, you should see:
```
Detected old backend URL on port 7880, switching to port 8080 (token service)
```

### Step 3: Check Backend URL Field

In the app UI, the **Backend URL** field should now show:
```
http://127.0.0.1:8080
```
(NOT 7880)

### Step 4: Test Token Generation

1. Enter room name: `demo-room`
2. Enter identity: `participant-1`
3. Toggle **Auto-Generate Token** ON
4. Click **Connect**

**Expected Result:**
```
Requesting token from backend for room: demo-room, identity: participant-1...
Token Service: Requesting token from http://127.0.0.1:8080/api/token
Token Service: Response status code: 200
Token Service: SUCCESS - Token received (xxx chars)
```

## Port Reference

| Port | Service | Purpose | Status |
|------|---------|---------|--------|
| 7880 | LiveKit HTTP API | REST endpoints (not for tokens) | ✓ Running |
| 7881 | LiveKit WebSocket | Real-time signaling | ✓ Running |
| 7882 | LiveKit RTP | Media streams | ✓ Running |
| **8080** | **Token Service** | **JWT token generation** | ✓ Running |
| 6379 | Redis | Session storage | ✓ Running |
| 9090 | Prometheus | Metrics | ✓ Running |
| 3000 | Grafana | Dashboards | ✓ Running |

## Verification

### Check Token Service is Running on Correct Port

```bash
docker-compose -f docker-compose.prod.yml ps | grep token-service
```

Expected output:
```
livekit-token-service   meet1-token-service   "./token_server"   token-service   Up   0.0.0.0:8080->8080/tcp
```

### Test Token Service Directly

```bash
# Health check
curl http://127.0.0.1:8080/health
# Response: OK

# Generate token
curl -X POST http://127.0.0.1:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"demo-room","identity":"user1"}'
# Response: {"token":"eyJ..."}
```

## File Changed

- `frontend/client-sdk-flutter/example/lib/pages/connect.dart` - Added port correction logic

## Next Steps

1. ✅ Hot restart Flutter app
2. ✅ Verify port is corrected to 8080
3. ✅ Enable "Auto-Generate Token"
4. ✅ Click Connect
5. ✅ See token generated successfully
6. ✅ Join room and verify video/audio working

## Common Issues After Fix

### Still showing 404 error?

1. Make sure you **hot restarted** the app (not just hot reload)
2. Check the Backend URL field shows `http://127.0.0.1:8080`
3. Verify token service is running: `docker logs livekit-token-service`

### Backend URL field won't update?

1. Manually clear it and re-enter: `http://127.0.0.1:8080`
2. Or uninstall the app and reinstall it fresh

### Still connecting to port 7880?

This means the preferences weren't cleared. Options:
1. **Manual Fix:** Edit the Backend URL field to `http://127.0.0.1:8080`
2. **Clear App Data:** Reinstall the Flutter app
3. **Reset Preferences:** Use the app's settings if available

## Summary

The issue has been **fixed** with automatic port correction in the code. The fix will:

- ✅ Detect old incorrect port 7880
- ✅ Automatically correct to port 8080
- ✅ Work on first hot restart
- ✅ Prevent the issue from happening again

**No manual port changes needed - just hot restart the app!**
