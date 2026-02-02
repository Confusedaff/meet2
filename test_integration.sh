#!/bin/bash

# LiveKit Integration Test Script
# This script verifies all components are working correctly

set -e

echo "========================================="
echo "LiveKit Integration Test Suite"
echo "========================================="
echo ""

# Colors for output
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Test counter
PASSED=0
FAILED=0

# Helper function
test_case() {
    echo -e "${YELLOW}Testing: $1${NC}"
}

pass() {
    echo -e "${GREEN}✓ PASSED${NC}\n"
    ((PASSED++))
}

fail() {
    echo -e "${RED}✗ FAILED: $1${NC}\n"
    ((FAILED++))
}

# Test 1: Docker Services Running
test_case "Docker services are running"
if docker-compose -f docker-compose.prod.yml ps | grep -q "livekit-token-service.*healthy"; then
    pass
else
    fail "Token service not healthy"
fi

# Test 2: Token Service Health
test_case "Token service health endpoint"
HEALTH_RESPONSE=$(curl -s http://127.0.0.1:8080/health 2>/dev/null || echo "FAILED")
if [ "$HEALTH_RESPONSE" = "OK" ]; then
    pass
else
    fail "Health check failed: $HEALTH_RESPONSE"
fi

# Test 3: Token Generation
test_case "Token generation endpoint"
TOKEN_RESPONSE=$(curl -s -X POST http://127.0.0.1:8080/api/token \
    -H "Content-Type: application/json" \
    -d '{"room":"test-room","identity":"testuser"}' 2>/dev/null || echo "FAILED")

if echo "$TOKEN_RESPONSE" | grep -q "token"; then
    TOKEN=$(echo "$TOKEN_RESPONSE" | grep -o '"token":"[^"]*' | cut -d'"' -f4)
    echo "Generated token: ${TOKEN:0:20}..."
    pass
else
    fail "Token generation failed: $TOKEN_RESPONSE"
fi

# Test 4: LiveKit Server Running
test_case "LiveKit server running"
if docker-compose -f docker-compose.prod.yml ps | grep -q "livekit-server.*healthy"; then
    pass
else
    fail "LiveKit server not healthy"
fi

# Test 5: Redis Running
test_case "Redis service running"
if docker-compose -f docker-compose.prod.yml ps | grep -q "livekit-redis.*healthy"; then
    pass
else
    fail "Redis not healthy"
fi

# Test 6: Check .env file
test_case "Environment configuration exists"
if [ -f "frontend/client-sdk-flutter/example/.env" ]; then
    pass
else
    fail ".env file not found"
fi

# Test 7: Check token generation guide
test_case "Documentation files exist"
if [ -f "TOKEN_GENERATION_GUIDE.md" ] && [ -f "INTEGRATION_TEST_GUIDE.md" ]; then
    pass
else
    fail "Documentation files missing"
fi

# Summary
echo "========================================="
echo "Test Summary"
echo "========================================="
echo -e "Passed: ${GREEN}$PASSED${NC}"
echo -e "Failed: ${RED}$FAILED${NC}"
echo ""

if [ $FAILED -eq 0 ]; then
    echo -e "${GREEN}All tests passed! ✓${NC}"
    echo ""
    echo "Next steps:"
    echo "1. Read INTEGRATION_TEST_GUIDE.md for detailed testing instructions"
    echo "2. Configure your platform-specific backend URL"
    echo "3. Run the Flutter app with Auto-Generate Token enabled"
    echo "4. Verify token generation and connection flow"
    exit 0
else
    echo -e "${RED}Some tests failed! ✗${NC}"
    echo ""
    echo "Troubleshooting:"
    echo "1. Ensure Docker Compose is running: docker-compose -f docker-compose.prod.yml up -d"
    echo "2. Check logs: docker-compose -f docker-compose.prod.yml logs"
    echo "3. Verify firewall isn't blocking ports 8080 and 7881"
    exit 1
fi
