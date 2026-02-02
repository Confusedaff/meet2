#!/bin/bash

# LiveKit Backend & Frontend Quick Start Script
# This script automates the setup and running of both backend and frontend

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend/livekit"
FRONTEND_DIR="$PROJECT_ROOT/frontend/client-sdk-flutter/example"

# Functions
print_header() {
    echo -e "${BLUE}═══════════════════════════════════════════════════${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}═══════════════════════════════════════════════════${NC}"
}

print_success() {
    echo -e "${GREEN}✓ $1${NC}"
}

print_error() {
    echo -e "${RED}✗ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠ $1${NC}"
}

print_info() {
    echo -e "${BLUE}ℹ $1${NC}"
}

check_prerequisites() {
    print_header "Checking Prerequisites"
    
    # Check Docker
    if ! command -v docker &> /dev/null; then
        print_error "Docker is not installed"
        echo "Install from: https://docs.docker.com/get-docker/"
        exit 1
    fi
    print_success "Docker is installed: $(docker --version)"
    
    # Check Docker Compose
    if ! command -v docker-compose &> /dev/null; then
        print_error "Docker Compose is not installed"
        echo "Install from: https://docs.docker.com/compose/install/"
        exit 1
    fi
    print_success "Docker Compose is installed: $(docker-compose --version)"
    
    # Check Go (for backend)
    if command -v go &> /dev/null; then
        print_success "Go is installed: $(go version)"
    else
        print_warning "Go is not installed (needed for native backend development)"
    fi
    
    # Check Flutter (for frontend)
    if command -v flutter &> /dev/null; then
        print_success "Flutter is installed: $(flutter --version | head -1)"
    else
        print_warning "Flutter is not installed (needed for frontend)"
        echo "Install from: https://flutter.dev/docs/get-started/install"
    fi
}

start_backend_docker() {
    print_header "Starting Backend with Docker Compose"
    
    cd "$PROJECT_ROOT"
    
    # Generate API keys
    export LIVEKIT_KEYS="devkey:secret"
    export NODE_IP="127.0.0.1"
    export GRAFANA_PASSWORD="admin"
    
    print_info "Starting services: LiveKit, Redis, Prometheus, Grafana..."
    docker-compose -f docker-compose.prod.yml up -d
    
    # Wait for services to be ready
    print_info "Waiting for services to be ready..."
    sleep 5
    
    # Check health
    for i in {1..10}; do
        if curl -s http://localhost:7880/health | grep -q "true"; then
            print_success "Backend is ready!"
            break
        fi
        if [ $i -eq 10 ]; then
            print_warning "Backend might still be starting up..."
        fi
        sleep 2
    done
    
    print_success "Services started successfully"
    echo ""
    echo "Access points:"
    echo "  LiveKit API:    http://localhost:7880"
    echo "  Grafana:        http://localhost:3000 (admin/admin)"
    echo "  Prometheus:     http://localhost:9090"
    echo "  Redis:          localhost:6379"
}

start_backend_native() {
    print_header "Starting Backend Natively"
    
    cd "$BACKEND_DIR"
    
    # Create config
    print_info "Creating development config..."
    cat > config-dev.yaml << 'EOF'
port: 7880
bind_addresses:
  - 127.0.0.1

rtc:
  port_range_start: 50000
  port_range_end: 50100
  use_external_ip: false

redis:
  address: localhost:6379

logging:
  level: debug
  sample: false

development: true

keys:
  devkey: secret
EOF
    
    print_success "Config created: config-dev.yaml"
    
    # Start Redis
    print_info "Starting Redis..."
    docker run -d --name livekit-redis-dev -p 6379:6379 redis:7-alpine
    sleep 2
    
    print_info "Starting LiveKit server..."
    go run ./cmd/server --config config-dev.yaml
}

setup_frontend() {
    print_header "Setting Up Frontend"
    
    if [ ! -d "$FRONTEND_DIR" ]; then
        print_error "Frontend directory not found: $FRONTEND_DIR"
        return 1
    fi
    
    cd "$FRONTEND_DIR"
    
    print_info "Getting Flutter dependencies..."
    flutter pub get
    
    print_success "Frontend setup complete"
    echo ""
    echo "To run the Flutter app:"
    echo "  cd $FRONTEND_DIR"
    echo "  flutter devices  # List available devices"
    echo "  flutter run      # Run the app"
}

show_status() {
    print_header "Service Status"
    
    echo ""
    echo "Checking services..."
    echo ""
    
    # Backend
    if curl -s http://localhost:7880/health | grep -q "true"; then
        print_success "Backend is running"
    else
        print_error "Backend is not responding"
    fi
    
    # Redis
    if docker exec livekit-redis redis-cli ping &> /dev/null 2>&1; then
        print_success "Redis is running"
    elif redis-cli ping &> /dev/null 2>&1; then
        print_success "Redis is running (local)"
    else
        print_warning "Redis status unknown"
    fi
    
    # Docker Compose services
    if docker-compose -f "$PROJECT_ROOT/docker-compose.prod.yml" ps 2> /dev/null | grep -q "Up"; then
        print_success "Docker services are running"
    fi
    
    # Flutter
    if command -v flutter &> /dev/null; then
        if flutter devices 2> /dev/null | grep -q "device"; then
            print_success "Flutter devices available"
        else
            print_warning "No Flutter devices found"
        fi
    fi
    
    echo ""
}

stop_services() {
    print_header "Stopping Services"
    
    # Stop Docker Compose services
    if [ -f "$PROJECT_ROOT/docker-compose.prod.yml" ]; then
        print_info "Stopping Docker Compose services..."
        docker-compose -f "$PROJECT_ROOT/docker-compose.prod.yml" down
    fi
    
    # Stop native Redis if running
    if docker ps | grep -q "livekit-redis-dev"; then
        print_info "Stopping Redis container..."
        docker stop livekit-redis-dev
        docker rm livekit-redis-dev
    fi
    
    print_success "Services stopped"
}

show_menu() {
    echo ""
    print_header "LiveKit Backend & Frontend Setup"
    echo ""
    echo "1. Start Backend (Docker - Recommended)"
    echo "2. Start Backend (Native - Requires Go & Redis)"
    echo "3. Setup Frontend (Flutter)"
    echo "4. Show Service Status"
    echo "5. Stop All Services"
    echo "6. Full Setup (Backend Docker + Frontend Setup)"
    echo "7. Exit"
    echo ""
    read -p "Select option (1-7): " choice
}

# Main script
main() {
    clear
    print_header "LiveKit Complete Setup Script"
    
    # Check prerequisites
    check_prerequisites
    
    while true; do
        show_menu
        
        case $choice in
            1)
                start_backend_docker
                ;;
            2)
                start_backend_native
                ;;
            3)
                setup_frontend
                ;;
            4)
                show_status
                ;;
            5)
                stop_services
                ;;
            6)
                print_header "Full Setup (Docker Backend + Flutter Frontend)"
                start_backend_docker
                echo ""
                read -p "Press Enter to continue with frontend setup..."
                setup_frontend
                echo ""
                print_success "Full setup complete!"
                show_status
                ;;
            7)
                print_info "Goodbye!"
                exit 0
                ;;
            *)
                print_error "Invalid option. Please try again."
                ;;
        esac
        
        echo ""
        read -p "Press Enter to continue..."
    done
}

# Run main if script is executed directly
if [ "${BASH_SOURCE[0]}" == "${0}" ]; then
    main
fi
