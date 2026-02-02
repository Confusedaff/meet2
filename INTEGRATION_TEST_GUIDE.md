# Integration Test Guide - LiveKit Flutter App

## Overview
This guide provides step-by-step instructions to test the complete integration between the Flutter frontend, backend token service, and LiveKit server.

## Prerequisites
- Docker Desktop running
- All services healthy (`docker-compose -f docker-compose.prod.yml ps`)
- Flutter development environment set up
- Platform: Windows Desktop, Android Emulator, or Physical Device

## System Status Check

### 1. Verify All Services Running

```bash
docker-compose -f docker-compose.prod.yml ps
```

**Expected Output:**
- livekit-server: Up (healthy)
- livekit-redis: Up (healthy)
- livekit-prometheus: Up (healthy)
- livekit-grafana: Up (healthy)
- livekit-token-service: Up (healthy)

### 2. Test Token Service Health

```bash
curl http://127.0.0.1:8080/health
```

**Expected Response:** `OK`

### 3. Test Token Generation Endpoint

```bash
curl -X POST http://127.0.0.1:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"test-room","identity":"testuser"}'
```

**Expected Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3Njk5NTM2NjAsImlkZW50aXR5IjoidGVzdHVzZXIiLCJpc3MiOiJkZXZrZXkiLCJuYW1lIjoidGVzdHVzZXIiLCJuYmYiOjE3Njk5MzIwNjAsInN1YiI6InRlc3R1c2VyIiwidmlkZW8iOnsiY2FuUHVibGlzaCI6dHJ1ZSwiY2FuU3Vic2NyaWJlIjp0cnVlLCJyb29tIjoidGVzdC1yb29tIiwicm9vbUpvaW4iOnRydWV9fQ.Ex1kKUHQUlW74Tcts5Fg6SSRN-by_qpgw7l-ZP-wy4s"
}
```

## Flutter App Integration Test

### Step 1: Run Flutter App

Navigate to the Flutter example project:
```bash
cd frontend/client-sdk-flutter/example
flutter pub get
```

### Step 2: Configure for Your Platform

#### Option A: Windows Desktop
1. Start the app in Windows mode:
```bash
flutter run -d windows
```
2. In the app UI, use these values:
   - **Server URL:** `ws://127.0.0.1:7881`
   - **Backend URL:** `http://127.0.0.1:8080`
   - **Room Name:** `test-room`
   - **Identity:** `user1`
   - **Auto-Generate Token:** Toggle ON

#### Option B: Android Emulator
1. Start the app in Android mode:
```bash
flutter run
```
2. In the app UI, use these values:
   - **Server URL:** `ws://10.0.2.2:7881`
   - **Backend URL:** `http://10.0.2.2:8080`
   - **Room Name:** `test-room`
   - **Identity:** `user1`
   - **Auto-Generate Token:** Toggle ON

#### Option C: Physical Android Device
1. Find your computer's IP address:
   - Windows: `ipconfig` (look for IPv4 Address)
   - Example: `192.168.1.100`
2. Start the app:
```bash
flutter run
```
3. In the app UI, use these values:
   - **Server URL:** `ws://<YOUR_IP>:7881`
   - **Backend URL:** `http://<YOUR_IP>:8080`
   - **Room Name:** `test-room`
   - **Identity:** `user1`
   - **Auto-Generate Token:** Toggle ON

### Step 3: Test Token Generation

1. **Verify Token Service Logs:**
   ```bash
   docker logs livekit-token-service -f
   ```
   
   Should show when token is requested:
   ```
   Received token request for room: test-room, identity: user1
   Generated token successfully
   ```

2. **Check Flutter Debug Console:**
   Should show:
   ```
   Requesting token from backend for room: test-room, identity: user1...
   Token Service: Requesting token from http://127.0.0.1:8080/api/token
   Token Service: Response status code: 200
   Token Service: SUCCESS - Token received (xxx chars)
   ```

### Step 4: Test Connection Flow

1. **Click "Connect" button**
   
   Flutter should show:
   ```
   Connecting with url: ws://127.0.0.1:7881, 
   token: ***, 
   room: test-room...
   ```

2. **Check LiveKit Server Logs:**
   ```bash
   docker logs livekit-server -f | grep -i "join"
   ```
   
   Should show participant joined the room.

3. **Verify Prejoin Page:**
   - Video preview should be displayed
   - Camera/Microphone permissions working
   - "Join Room" button should be available

### Step 5: Test Room Participation

1. **Join Room:**
   - Click "Join Room" button from prejoin page
   
2. **Verify in Room:**
   - Video stream visible
   - Audio active (check indicator)
   - Can see room stats/info
   - Can toggle audio/video controls

3. **Check Grafana Metrics (optional):**
   - Open http://127.0.0.1:3000
   - Default credentials: admin/admin
   - Check LiveKit server metrics

## Multi-User Test

### Test Setup
To test multiple users, run the app on multiple platforms/devices simultaneously.

### Test Scenario 1: Two Desktop Clients
1. Run Flutter app on one terminal window (user1)
2. Run Flutter app on another terminal window (user2)
3. Both connect to same room: `multi-user-test`
4. Verify both can see each other's video/audio

### Test Scenario 2: Desktop + Android Emulator
1. Run Flutter app on Windows (user1)
2. Run Flutter app on Android emulator (user2)
3. Both connect to same room: `cross-platform-test`
4. Verify video/audio works across platforms

### Test Scenario 3: Multiple Devices + Desktop
1. Run Flutter app on physical Android device (user1)
2. Run Flutter app on another physical device (user2)
3. Run Flutter app on desktop (user3)
4. All connect to same room: `group-test`
5. Verify multi-user video conference works

## Performance Metrics

Monitor these metrics during testing:

### Token Service Metrics
- Response time: < 100ms
- Error rate: 0%
- Throughput: Can handle multiple simultaneous requests

### LiveKit Metrics (Grafana)
1. Navigate to http://127.0.0.1:3000/d/livekit/livekit
2. Monitor:
   - **Participants:** Should show connected users
   - **Bitrate:** Check incoming/outgoing streams
   - **Packet Loss:** Should be low (< 1%)
   - **Latency:** RTT < 50ms

## Troubleshooting

### Issue: 404 Error from Token Service

**Symptoms:**
```
Token Service: ERROR - Status 404
```

**Solutions:**
1. Verify backend URL is correct for your platform:
   - Windows: `http://127.0.0.1:8080`
   - Android Emulator: `http://10.0.2.2:8080`
   - Physical Device: `http://<YOUR_IP>:8080`

2. Test manually:
   ```bash
   curl http://127.0.0.1:8080/health
   ```

3. Check firewall isn't blocking port 8080

### Issue: WebSocket Connection Failed

**Symptoms:**
```
Failed to connect to LiveKit server
```

**Solutions:**
1. Verify LiveKit server is running:
   ```bash
   docker logs livekit-server
   ```

2. Verify server URL in app:
   - Windows: `ws://127.0.0.1:7881`
   - Android Emulator: `ws://10.0.2.2:7881`

3. Check port 7881 is open:
   ```bash
   netstat -an | grep 7881
   ```

### Issue: Token Generation Timeout

**Symptoms:**
```
Token Service: Request timed out after 10 seconds
```

**Solutions:**
1. Check backend URL is accessible:
   ```bash
   curl -v http://127.0.0.1:8080/health
   ```

2. Check network connectivity
3. Increase timeout in `token_service.dart` if needed

### Issue: Video/Audio Not Streaming

**Symptoms:**
- Connected to room but no video/audio
- Black video preview

**Solutions:**
1. Check camera/microphone permissions in app
2. Verify permissions on device (Android: Settings > Apps > LiveKit > Permissions)
3. Check LiveKit logs:
   ```bash
   docker logs livekit-server | grep -i "track"
   ```

## Logging and Debugging

### Enable Verbose Logging

1. **Flutter Debug Console:**
   ```bash
   flutter run -v
   ```

2. **Token Service Logs:**
   ```bash
   docker logs livekit-token-service -f
   ```

3. **LiveKit Server Logs:**
   ```bash
   docker logs livekit-server -f
   ```

4. **All Service Logs:**
   ```bash
   docker-compose -f docker-compose.prod.yml logs -f
   ```

### Debug Token Content

To decode a JWT token and verify its contents:

```bash
# Linux/Mac
TOKEN="eyJhbGci..."
echo $TOKEN | cut -d '.' -f 2 | base64 -d | jq .

# Windows PowerShell
$token = "eyJhbGci..."
$payload = $token.Split('.')[1]
[System.Text.Encoding]::UTF8.GetString([System.Convert]::FromBase64String($payload)) | ConvertFrom-Json
```

Expected claims:
- `iss`: devkey (API Key)
- `identity`: user identity
- `sub`: user identity
- `room`: room name
- `video.canPublish`: true
- `video.canSubscribe`: true
- `video.roomJoin`: true
- `exp`: expiration timestamp (24 hours from now)

## Success Criteria

- ✅ Token service returns valid JWT tokens
- ✅ Flutter app successfully fetches tokens from backend
- ✅ App connects to LiveKit server via WebSocket
- ✅ Prejoin page displays video preview
- ✅ Can join room with video/audio
- ✅ Multiple users can participate in same room
- ✅ Video/audio streams are functional
- ✅ Metrics show healthy connection in Grafana

## Next Steps

Once integration testing is complete:

1. **Performance Testing:**
   - Test with 5-10 concurrent users
   - Monitor CPU/Memory usage
   - Check network bandwidth

2. **Stress Testing:**
   - Extended duration tests (30+ minutes)
   - Rapid join/leave scenarios
   - Network interruption recovery

3. **Production Deployment:**
   - Switch to HTTPS/WSS
   - Configure proper authentication
   - Set up monitoring and alerting
   - Deploy to cloud infrastructure

## Additional Resources

- [LiveKit Documentation](https://docs.livekit.io)
- [LiveKit Flutter SDK](https://docs.livekit.io/client-sdk-flutter/modules.html)
- [Token Generation Documentation](./TOKEN_GENERATION_GUIDE.md)
- [Backend URL Configuration](./BACKEND_URL_CONFIG.md)
