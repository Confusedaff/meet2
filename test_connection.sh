#!/bin/bash

# Test Token Service and LiveKit Connection

echo "=== TOKEN SERVICE TEST ==="
echo "Testing token service at http://127.0.0.1:8080/api/token"
echo ""

# Test token generation
TOKEN_RESPONSE=$(curl -s -X POST http://127.0.0.1:8080/api/token \
  -H "Content-Type: application/json" \
  -d '{"room":"test","identity":"user"}')

if echo "$TOKEN_RESPONSE" | grep -q "token"; then
    TOKEN=$(echo "$TOKEN_RESPONSE" | grep -o '"token":"[^"]*"' | cut -d'"' -f4)
    echo "✓ Token generated successfully"
    echo "Token: ${TOKEN:0:20}..."
    
    # Check if token has correct format
    if echo "$TOKEN" | grep -q "\."; then
        echo "✓ Token format looks correct"
    else
        echo "✗ Token format incorrect"
    fi
else
    echo "✗ Token generation failed: $TOKEN_RESPONSE"
    exit 1
fi

echo ""

# Test LiveKit server HTTP API
echo "=== LIVEKIT SERVER TEST ==="
echo "Testing LiveKit server at http://127.0.0.1:7880"
HTTP_RESPONSE=$(curl -s -I http://127.0.0.1:7880/)
if echo "$HTTP_RESPONSE" | grep -q "200 OK"; then
    echo "✓ LiveKit server HTTP API responding"
else
    echo "✗ LiveKit server HTTP API not responding"
fi

echo ""

# Test WebSocket port
echo "=== PORT TEST ==="
if nc -z 127.0.0.1 7881; then
    echo "✓ Port 7881 is open"
else
    echo "✗ Port 7881 is not accessible"
fi

echo ""

# Test token validation with LiveKit server
echo "=== TOKEN VALIDATION TEST ==="
echo "This will test if the token can be validated by LiveKit"
echo "Note: This requires the LiveKit server to be running"
echo ""

# Try to connect to LiveKit with the token
LIVEKIT_RESPONSE=$(curl -s -X POST http://127.0.0.1:7880/rtc/validate \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"room":"test","identity":"user"}' 2>/dev/null || echo "Connection failed")

if echo "$LIVEKIT_RESPONSE" | grep -q "200"; then
    echo "✓ Token validated successfully by LiveKit"
elif echo "$LIVEKIT_RESPONSE" | grep -q "401"; then
    echo "✗ Token validation failed (401 Unauthorized)"
else
    echo "✗ Token validation failed: $LIVEKIT_RESPONSE"
fi

echo ""

echo "=== SYSTEM STATUS ==="
echo ""
docker-compose -f docker-compose.prod.yml ps
echo ""

echo "=== RECOMMENDATIONS ==="
echo ""
echo "1. If token validation fails:"
echo "   - Check that token service and LiveKit server use the same secret"
echo "   - Restart both services: docker-compose down && docker-compose up -d"
echo ""
echo "2. If WebSocket connection fails:"
echo "   - Check firewall settings for port 7881"
echo "   - Verify LiveKit server is running correctly"
echo ""
echo "3. If app still uses old token:"
echo "   - Clear Flutter app cache or reinstall"
echo "   - Manually clear token field in app"
echo ""
