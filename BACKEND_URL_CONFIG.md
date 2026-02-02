# Backend URL Configuration Guide

## The Issue
When connecting from your Flutter app, you might get a 404 error trying to reach the token service. This is usually because the backend URL is configured incorrectly for your environment.

## Correct URLs by Platform

### **Windows Desktop**
```
Backend URL: http://127.0.0.1:8080
LiveKit URL: ws://127.0.0.1:7881
```

### **Android Emulator**
```
Backend URL: http://10.0.2.2:8080
LiveKit URL: ws://10.0.2.2:7881
```

Why `10.0.2.2`? Android emulators use special routing. From inside the emulator, `10.0.2.2` refers to your host machine's localhost.

### **iOS Simulator**
```
Backend URL: http://127.0.0.1:8080
LiveKit URL: ws://127.0.0.1:7881
```

### **Real Android Device on Same Network**
```
Backend URL: http://<YOUR_COMPUTER_IP>:8080
LiveKit URL: ws://<YOUR_COMPUTER_IP>:7881
```

Example (if your PC IP is 192.168.1.100):
```
Backend URL: http://192.168.1.100:8080
LiveKit URL: ws://192.168.1.100:7881
```

## How to Find Your Computer's IP

### Windows
```powershell
# In PowerShell
ipconfig

# Look for "IPv4 Address" under your network adapter
# Should be something like 192.168.x.x or 10.x.x.x
```

### Mac/Linux
```bash
ifconfig
# or
hostname -I
```

## Setup Steps

1. **Start all services:**
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   ```

2. **Open Flutter app**

3. **Enter correct URLs based on where you're running:**
   - Server URL: Appropriate WS URL from above
   - Backend URL: Appropriate HTTP URL from above
   - Room Name: `demo-room`
   - Identity: `participant-1`

4. **Toggle "Auto-Generate Token" ON**

5. **Click Connect**

## Testing the Connection

### Test from Command Line

```bash
# Windows Desktop
curl -X POST http://127.0.0.1:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"test","identity":"user1"}'

# Android Emulator (from emulator device via adb shell)
curl -X POST http://10.0.2.2:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"test","identity":"user1"}'

# Real Device (replace IP)
curl -X POST http://192.168.1.100:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"test","identity":"user1"}'
```

## Check Logs

### Token Service Logs
```bash
docker logs livekit-token-service -f
```

### Flutter Logs
When you toggle "Auto-Generate Token" and click Connect, check the Flutter debug console for detailed logs showing:
- Backend URL being used
- Request details
- Response status
- Token received (or error)

## Common Issues

### "404 page not found"
- Wrong backend URL for your environment
- Copy the URL from the correct section above
- Make sure port 8080 is accessible

### "Connection refused"
- Services not running: `docker-compose -f docker-compose.prod.yml ps`
- Firewall blocking port 8080
- Token service not healthy

### "Request timeout"
- Network connectivity issue
- Backend URL is unreachable
- Try from command line first with curl

### "Invalid token"
- Token is malformed
- Check token service logs for generation errors
- Verify API key and secret are set correctly

## Debugging

Check these endpoints to debug:

```bash
# Health check
curl http://127.0.0.1:8080/health

# Generate token manually
curl -X POST http://127.0.0.1:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"debug","identity":"debug-user"}'

# Check services status
docker-compose -f docker-compose.prod.yml ps

# View all logs
docker-compose -f docker-compose.prod.yml logs -f
```

## For Production

When deploying to production:

1. **Use HTTPS for backend:**
   ```
   Backend URL: https://your-domain.com:8080
   LiveKit URL: wss://your-domain.com:7881
   ```

2. **Update .env file:**
   ```env
   BACKEND_URL=https://your-domain.com:8080
   LIVEKIT_SERVER_URL=wss://your-domain.com:7881
   ```

3. **Configure SSL certificates**

4. **Update firewall rules** to allow ports 8080 and 7881

5. **Use strong API secrets** (30+ characters)
