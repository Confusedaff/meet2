@echo off
echo =========================================
echo LiveKit Integration Test Suite
echo =========================================
echo.

setlocal enabledelayedexpansion

set PASSED=0
set FAILED=0

echo Testing: Docker services are running
docker-compose -f docker-compose.prod.yml ps | find "livekit-token-service" >nul
if %errorlevel% equ 0 (
    echo ^✓ PASSED
    set /a PASSED+=1
) else (
    echo ^✗ FAILED: Token service not healthy
    set /a FAILED+=1
)
echo.

echo Testing: Token service health endpoint
curl -s http://127.0.0.1:8080/health | find "OK" >nul
if %errorlevel% equ 0 (
    echo ^✓ PASSED
    set /a PASSED+=1
) else (
    echo ^✗ FAILED: Health check failed
    set /a FAILED+=1
)
echo.

echo Testing: Token generation endpoint
curl -s -X POST http://127.0.0.1:8080/api/token -H "Content-Type: application/json" -d "{\"room\":\"test-room\",\"identity\":\"testuser\"}" | find "token" >nul
if %errorlevel% equ 0 (
    echo ^✓ PASSED
    set /a PASSED+=1
) else (
    echo ^✗ FAILED: Token generation failed
    set /a FAILED+=1
)
echo.

echo Testing: LiveKit server running
docker-compose -f docker-compose.prod.yml ps | find "livekit-server" >nul
if %errorlevel% equ 0 (
    echo ^✓ PASSED
    set /a PASSED+=1
) else (
    echo ^✗ FAILED: LiveKit server not healthy
    set /a FAILED+=1
)
echo.

echo Testing: Redis service running
docker-compose -f docker-compose.prod.yml ps | find "livekit-redis" >nul
if %errorlevel% equ 0 (
    echo ^✓ PASSED
    set /a PASSED+=1
) else (
    echo ^✗ FAILED: Redis not healthy
    set /a FAILED+=1
)
echo.

echo =========================================
echo Test Summary
echo =========================================
echo Passed: %PASSED%
echo Failed: %FAILED%
echo.

if %FAILED% equ 0 (
    echo All tests passed!
    echo.
    echo Next steps:
    echo 1. Read INTEGRATION_TEST_GUIDE.md for detailed testing instructions
    echo 2. Configure your platform-specific backend URL
    echo 3. Run the Flutter app with Auto-Generate Token enabled
    echo 4. Verify token generation and connection flow
) else (
    echo Some tests failed!
    echo.
    echo Troubleshooting:
    echo 1. Ensure Docker Compose is running: docker-compose -f docker-compose.prod.yml up -d
    echo 2. Check logs: docker-compose -f docker-compose.prod.yml logs
    echo 3. Verify firewall isn't blocking ports 8080 and 7881
)
