@echo off
REM LiveKit Backend & Frontend Quick Start Script for Windows
REM This script automates the setup and running of both backend and frontend

setlocal enabledelayedexpansion

REM Colors (using basic Windows colors)
set "BLUE=[0;34m"
set "GREEN=[0;32m"
set "YELLOW=[1;33m"
set "RED=[0;31m"
set "NC=[0m"

REM Configuration
set "PROJECT_ROOT=%cd%"
set "BACKEND_DIR=%PROJECT_ROOT%\backend\livekit"
set "FRONTEND_DIR=%PROJECT_ROOT%\frontend\client-sdk-flutter\example"

REM Functions
:print_header
    cls
    echo.
    echo =====================================================
    echo %~1
    echo =====================================================
    echo.
    exit /b

:print_success
    echo [OK] %~1
    exit /b

:print_error
    echo [ERROR] %~1
    exit /b

:print_warning
    echo [WARNING] %~1
    exit /b

:check_prerequisites
    echo.
    echo Checking Prerequisites...
    echo.
    
    REM Check Docker
    docker --version >nul 2>&1
    if errorlevel 1 (
        echo [ERROR] Docker is not installed
        echo Install from: https://docs.docker.com/desktop/install/windows-install/
        pause
        exit /b 1
    )
    echo [OK] Docker is installed
    
    REM Check Docker Compose
    docker-compose --version >nul 2>&1
    if errorlevel 1 (
        echo [WARNING] Docker Compose might not be installed
    ) else (
        echo [OK] Docker Compose is installed
    )
    
    REM Check Go
    go version >nul 2>&1
    if errorlevel 1 (
        echo [WARNING] Go is not installed (needed for native backend development)
    ) else (
        echo [OK] Go is installed
    )
    
    REM Check Flutter
    flutter --version >nul 2>&1
    if errorlevel 1 (
        echo [WARNING] Flutter is not installed
        echo Install from: https://flutter.dev/docs/get-started/install
    ) else (
        echo [OK] Flutter is installed
    )
    
    echo.
    exit /b

:start_backend_docker
    echo.
    echo Starting Backend with Docker Compose...
    echo.
    
    cd /d %PROJECT_ROOT%
    
    REM Set environment variables
    set "LIVEKIT_KEYS=devkey:secret"
    set "NODE_IP=127.0.0.1"
    set "GRAFANA_PASSWORD=admin"
    
    echo Starting services: LiveKit, Redis, Prometheus, Grafana...
    docker-compose -f docker-compose.prod.yml up -d
    
    echo Waiting for services to be ready...
    timeout /t 5 /nobreak
    
    REM Check health
    echo Checking backend health...
    for /L %%i in (1,1,10) do (
        curl -s http://localhost:7880/health | findstr "true" >nul 2>&1
        if not errorlevel 1 (
            echo [OK] Backend is ready!
            goto :backend_ready
        )
        timeout /t 2 /nobreak
    )
    echo [WARNING] Backend might still be starting up...
    
    :backend_ready
    echo [OK] Services started successfully
    echo.
    echo Access points:
    echo   LiveKit API:    http://localhost:7880
    echo   Grafana:        http://localhost:3000 (admin/admin)
    echo   Prometheus:     http://localhost:9090
    echo   Redis:          localhost:6379
    echo.
    exit /b

:setup_frontend
    echo.
    echo Setting Up Frontend...
    echo.
    
    if not exist "%FRONTEND_DIR%" (
        echo [ERROR] Frontend directory not found: %FRONTEND_DIR%
        exit /b 1
    )
    
    cd /d "%FRONTEND_DIR%"
    
    echo Getting Flutter dependencies...
    call flutter pub get
    
    echo [OK] Frontend setup complete
    echo.
    echo To run the Flutter app:
    echo   cd %FRONTEND_DIR%
    echo   flutter devices
    echo   flutter run
    echo.
    exit /b

:show_status
    echo.
    echo Service Status
    echo.
    
    REM Backend
    curl -s http://localhost:7880/health | findstr "true" >nul 2>&1
    if not errorlevel 1 (
        echo [OK] Backend is running
    ) else (
        echo [ERROR] Backend is not responding
    )
    
    REM Docker services
    docker-compose -f %PROJECT_ROOT%\docker-compose.prod.yml ps 2>nul | findstr "Up" >nul 2>&1
    if not errorlevel 1 (
        echo [OK] Docker services are running
    )
    
    REM Flutter
    flutter devices 2>nul | findstr "device" >nul 2>&1
    if not errorlevel 1 (
        echo [OK] Flutter devices available
    ) else (
        echo [WARNING] No Flutter devices found
    )
    
    echo.
    exit /b

:stop_services
    echo.
    echo Stopping Services...
    echo.
    
    cd /d %PROJECT_ROOT%
    
    if exist "docker-compose.prod.yml" (
        echo Stopping Docker Compose services...
        docker-compose -f docker-compose.prod.yml down
    )
    
    echo [OK] Services stopped
    echo.
    exit /b

:show_menu
    cls
    echo.
    echo =====================================================
    echo LiveKit Backend and Frontend Setup
    echo =====================================================
    echo.
    echo 1. Start Backend (Docker - Recommended)
    echo 2. Setup Frontend (Flutter)
    echo 3. Show Service Status
    echo 4. Stop All Services
    echo 5. Full Setup (Backend Docker + Frontend)
    echo 6. Open Backend Health Check
    echo 7. Open Grafana Dashboard
    echo 8. Exit
    echo.
    set /p choice="Select option (1-8): "
    exit /b

REM Main script
:main
    cls
    echo.
    echo =====================================================
    echo LiveKit Complete Setup Script for Windows
    echo =====================================================
    echo.
    
    call :check_prerequisites
    
    :menu_loop
    call :show_menu
    
    if "%choice%"=="1" (
        call :start_backend_docker
    ) else if "%choice%"=="2" (
        call :setup_frontend
    ) else if "%choice%"=="3" (
        call :show_status
    ) else if "%choice%"=="4" (
        call :stop_services
    ) else if "%choice%"=="5" (
        call :start_backend_docker
        echo.
        pause
        call :setup_frontend
        echo.
        echo Full setup complete!
        call :show_status
    ) else if "%choice%"=="6" (
        start http://localhost:7880/health
    ) else if "%choice%"=="7" (
        start http://localhost:3000
    ) else if "%choice%"=="8" (
        echo Goodbye!
        exit /b 0
    ) else (
        echo Invalid option. Please try again.
    )
    
    echo.
    pause
    goto :menu_loop

REM Run main
call :main
