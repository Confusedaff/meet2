# LiveKit Meeting App - Quick Reference Card

## 🚀 Getting Started (30 seconds)

### 1. Start Services
```bash
docker-compose -f docker-compose.prod.yml up -d
```

### 2. Verify Status
```bash
docker-compose -f docker-compose.prod.yml ps
```

### 3. Test Token Service
```bash
curl http://127.0.0.1:8080/health
```

### 4. Run Flutter App
```bash
cd frontend/client-sdk-flutter/example
flutter run
```

---

## ⚙️ Configuration by Platform

### Windows Desktop
```
Backend URL:   http://127.0.0.1:8080
LiveKit URL:   ws://127.0.0.1:7881
```

### Android Emulator
```
Backend URL:   http://10.0.2.2:8080
LiveKit URL:   ws://10.0.2.2:7881
```

### Physical Device (Replace with your PC's IP)
```
Backend URL:   http://<YOUR_IP>:8080
LiveKit URL:   ws://<YOUR_IP>:7881

Find IP:
  Windows:   ipconfig
  Mac/Linux: ifconfig
```

---

## 📋 Service Ports

| Service | Port | Purpose |
|---------|------|---------|
| Token Service | 8080 | Generate JWT tokens |
| LiveKit HTTP | 7880 | REST API |
| LiveKit WebSocket | 7881 | Real-time signaling |
| LiveKit RTP | 7882 | Media streams |
| Redis | 6379 | Session storage |
| Prometheus | 9090 | Metrics collection |
| Grafana | 3000 | Dashboards |

---

## 🧪 Test Checklist

- [ ] All Docker services healthy: `docker-compose ps`
- [ ] Token service health: `curl http://127.0.0.1:8080/health`
- [ ] Generate test token: `curl -X POST http://127.0.0.1:8080/api/token -H "Content-Type: application/json" -d '{"room":"test","identity":"user"}'`
- [ ] LiveKit server accessible: Check port 7881 is open
- [ ] Flutter app runs: `flutter run`
- [ ] Backend URL correct for your platform
- [ ] Auto-Generate Token toggle works
- [ ] Can join room and see video preview
- [ ] Multiple users can join same room
- [ ] Video/audio streams working

---

## 📊 View Logs

```bash
# All services
docker-compose -f docker-compose.prod.yml logs -f

# Token service only
docker logs livekit-token-service -f

# LiveKit server only
docker logs livekit-server -f

# Flutter debug
flutter run -v
```

---

## 🔧 Common Commands

### Restart Services
```bash
docker-compose -f docker-compose.prod.yml restart
```

### Stop All Services
```bash
docker-compose -f docker-compose.prod.yml down
```

### Rebuild Token Service
```bash
docker-compose -f docker-compose.prod.yml up -d --build token-service
```

### Clean Everything
```bash
docker-compose -f docker-compose.prod.yml down -v
```

---

## 🚨 Troubleshooting

### "Connection refused" (Backend)
```bash
# Check if token service is running
docker logs livekit-token-service

# Make sure URL is correct for your platform
# Windows:  127.0.0.1:8080
# Android:  10.0.2.2:8080
```

### "WebSocket connection failed" (LiveKit)
```bash
# Check if LiveKit is running
docker logs livekit-server

# Verify port 7881 is open
netstat -an | grep 7881
```

### "No video preview"
```bash
# Check camera permissions
# Android: Settings > Apps > LiveKit > Permissions

# Or grant in Flutter
flutter run
# When prompted, grant camera/microphone access
```

### "Token request timeout"
```bash
# Ensure backend is reachable
curl -v http://127.0.0.1:8080/health

# Check network connectivity
ping 127.0.0.1
```

---

## 📚 Documentation Files

| File | Purpose |
|------|---------|
| `INTEGRATION_TEST_GUIDE.md` | Detailed testing procedures |
| `TOKEN_GENERATION_GUIDE.md` | Backend token service setup |
| `BACKEND_URL_CONFIG.md` | Platform-specific URLs |
| `QUICK_START.md` | Quick reference |
| `IMPLEMENTATION_STATUS_REPORT.md` | Complete status & specs |
| `TOKEN_GENERATION_GUIDE.md` | API documentation |
| `OPERATIONS_RUNBOOK.md` | Operational procedures |

---

## 🎯 Quick Test Flow

1. **Terminal 1: Start Services**
   ```bash
   docker-compose -f docker-compose.prod.yml up -d
   docker-compose -f docker-compose.prod.yml logs -f
   ```

2. **Terminal 2: Generate Token**
   ```bash
   curl -X POST http://127.0.0.1:8080/api/token \
     -H "Content-Type: application/json" \
     -d '{"room":"demo","identity":"user1"}'
   ```

3. **Terminal 3: Run App**
   ```bash
   cd frontend/client-sdk-flutter/example
   flutter run
   ```

4. **In App:**
   - Backend URL: `http://127.0.0.1:8080`
   - LiveKit URL: `ws://127.0.0.1:7881`
   - Room: `demo`
   - Identity: `user1`
   - Toggle: Auto-Generate Token ON
   - Click: Connect

5. **Expected Result:**
   - Token generated automatically
   - Prejoin page shows video preview
   - Can join room
   - Video/audio working

---

## 🌐 Access Dashboards

- **Grafana Metrics:** http://127.0.0.1:3000
  - Username: `admin`
  - Password: `admin`
  - Look for "LiveKit" dashboard

- **Prometheus Queries:** http://127.0.0.1:9090
  - Check available metrics
  - Query specific metrics

---

## 💡 Tips & Tricks

1. **Save Configuration** - App remembers your settings
2. **Check Logs** - Always check logs first for errors
3. **Verify Network** - Make sure PC/phone on same network
4. **Platform Matters** - Use correct URL for your platform
5. **Firewall** - Check if firewall blocks ports 8080, 7881
6. **Mobile Device** - Find PC IP with `ipconfig` on Windows
7. **Permissions** - Grant camera/mic permissions when prompted
8. **Docker** - Make sure Docker Desktop is running

---

## 📞 Support

- **Documentation:** See list above
- **Logs:** Use commands in "View Logs" section
- **LiveKit Docs:** https://docs.livekit.io
- **OpenCode Issues:** https://github.com/anomalyco/opencode

---

## ✨ What's Working

✅ Token generation (24h expiry)  
✅ Multi-user video conferencing  
✅ Audio streaming  
✅ Platform-aware configuration  
✅ Auto-token generation  
✅ Room management  
✅ Participant tracking  
✅ Metrics & monitoring  

---

**Status: FULLY OPERATIONAL ✓**

Generated: 2026-02-01 | Updated: 2026-02-01 | Version: 1.0
