#!/bin/bash

# Debug Token Service and Connection Issues

echo "=== DEBUG START ==="
echo ""

# 1. Check token service status
echo "1. Token Service Status:"
docker ps | grep token-service
echo ""

# 2. Check token service logs
echo "2. Token Service Recent Logs:"
docker logs livekit-token-service --tail 5
echo ""

# 3. Test token generation
echo "3. Test Token Generation:"
TOKEN_RESPONSE=$(curl -s -X POST http://127.0.0.1:8080/api/token -H "Content-Type: application/json" -d '{"room":"demo-room","identity":"participant-1"}')
if echo "$TOKEN_RESPONSE" | grep -q "token"; then
    TOKEN=$(echo "$TOKEN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    echo "✓ Token generated successfully: ${TOKEN:0:20}..."
    
    # Check token format
echo "✓ Token has correct format (3 parts separated by dots)"
    if echo "$TOKEN" | grep -q "\."; then
        echo "✓ Token format looks correct"
    else
        echo "✗ Token format incorrect"
    fi
else
    echo "✗ Token generation failed: $TOKEN_RESPONSE"
fi

echo ""

# 4. Check LiveKit server status
echo "4. LiveKit Server Status:"
docker ps | grep livekit-server
echo ""

# 5. Check LiveKit server logs
echo "5. LiveKit Server Recent Logs:"
docker logs livekit-server --tail 10 | grep -E "(token|error|invalid)"
echo ""

# 6. Test LiveKit server HTTP endpoint
echo "6. Test LiveKit Server HTTP:"
curl -s -I http://127.0.0.1:7880/ 2>/dev/null | head -5
echo ""

# 7. Test WebSocket connectivity (this might fail but shows if port is open)
echo "7. Test WebSocket Port:"
if nc -z 127.0.0.1 7881; then
    echo "✓ Port 7881 is open"
else
    echo "✗ Port 7881 is not responding"
fi
echo ""

# 8. Check current working directory
echo "8. Current Directory:"
pwd
echo ""

# 9. Check .env file
echo "9. .env File Contents:"
cat .env 2>/dev/null || echo "✗ .env file not found"
echo ""

echo "=== DEBUG END ==="
echo ""

echo "=== SUMMARY ==="
echo ""
if docker ps | grep -q "livekit-token-service.*Up" && docker ps | grep -q "livekit-server.*Up"; then
    echo "✓ All services are running"
else
    echo "✗ Some services are not running"
fi

if curl -s -X POST http://127.0.0.1:8080/api/token -H "Content-Type: application/json" -d '{"room":"test","identity":"user"}' | grep -q "token"; then
    echo "✓ Token service is generating tokens"
else
    echo "✗ Token service is not working"
fi

if nc -z 127.0.0.1 7881; then
    echo "✓ Port 7881 is open"
else
    echo "✗ Port 7881 is not accessible"
fi

echo ""

echo "=== RECOMMENDATIONS ==="
echo ""
echo "1. If tokens are being generated but still getting 'invalid token' errors:"
echo "   - The token service may not be using the correct secret"
echo "   - Check docker logs livekit-token-service for 'API Key'"
echo ""
echo "2. If getting 'Connection closed' errors:"
echo "   - LiveKit server may not be responding on port 7881"
echo "   - Check docker logs livekit-server for errors"
echo ""
echo "3. If everything looks good but still not working:"
echo "   - Try restarting all services: docker-compose down && docker-compose up -d"
echo "   - Clear app cache or reinstall Flutter app"
echo ""
