# LiveKit Production Deployment Guide

## Table of Contents
1. [Architecture Overview](#architecture-overview)
2. [Pre-Deployment Checklist](#pre-deployment-checklist)
3. [Installation](#installation)
4. [Configuration](#configuration)
5. [Security Hardening](#security-hardening)
6. [Monitoring & Logging](#monitoring--logging)
7. [Backup & Recovery](#backup--recovery)
8. [Troubleshooting](#troubleshooting)
9. [Performance Tuning](#performance-tuning)
10. [Disaster Recovery](#disaster-recovery)

## Architecture Overview

### Components
- **LiveKit Server**: Main WebRTC server (Go, port 7880-7882)
- **Redis**: Distributed session/state management (port 6379)
- **Prometheus**: Metrics collection (port 9090)
- **Grafana**: Monitoring dashboards (port 3000)

### Production Requirements
- **CPU**: Minimum 4 cores, recommended 8+ for high-load
- **Memory**: Minimum 4GB, recommended 16GB+ for high-load
- **Storage**: 100GB minimum for logs and data
- **Network**: Dedicated gigabit connection, low latency
- **OS**: Linux (Ubuntu 20.04 LTS or later, CentOS 8+)
- **Container Runtime**: Docker Engine 20.10+ or Podman

## Pre-Deployment Checklist

### Infrastructure
- [ ] Provision dedicated servers/VMs
- [ ] Configure firewall rules
- [ ] Set up load balancer
- [ ] Configure DNS records
- [ ] Arrange SSL/TLS certificates
- [ ] Set up backup systems
- [ ] Configure monitoring infrastructure

### Security
- [ ] Generate strong API keys
- [ ] Configure authentication
- [ ] Set up VPN/private network
- [ ] Enable SELinux/AppArmor
- [ ] Configure file permissions
- [ ] Set up audit logging
- [ ] Review security policies

### Documentation
- [ ] Document architecture
- [ ] Create runbooks
- [ ] Document emergency procedures
- [ ] Create user documentation
- [ ] Document configuration
- [ ] Create incident response plan

## Installation

### 1. Clone Repository
```bash
git clone https://github.com/livekit/livekit-server.git
cd livekit-server
```

### 2. Build Production Image
```bash
docker build -f Dockerfile.prod -t livekit-server:latest .
docker tag livekit-server:latest livekit-server:$(git describe --tags)
```

### 3. Deploy with Docker Compose
```bash
cd backend/livekit
export NODE_IP=<your-server-ip>
export LIVEKIT_KEYS="<api-key>:<api-secret>"
export GRAFANA_PASSWORD=<secure-password>

docker-compose -f docker-compose.prod.yml up -d
```

### 4. Verify Installation
```bash
# Check services are running
docker-compose -f docker-compose.prod.yml ps

# Check LiveKit health
curl http://localhost:7880/health

# Check metrics
curl http://localhost:9090/api/v1/query?query=up
```

## Configuration

### 1. Generate API Keys
```bash
# Generate random API key and secret
openssl rand -hex 16  # For API key
openssl rand -hex 32  # For API secret

# Store securely in .env file
```

### 2. Update Configuration
Edit `config.yaml`:

```yaml
# Server settings
port: 7880
bind_addresses:
  - 0.0.0.0

# RTC settings
rtc:
  port_range_start: 50000
  port_range_end: 50100
  use_external_ip: true
  external_ip: "<your-public-ip>"

# Redis configuration
redis:
  address: "redis:6379"
  password: "<redis-password>"
  db: 0

# Logging
logging:
  level: info
  sample: true

# Keys - Use environment variables
keys: ${LIVEKIT_KEYS}

# Development
development: false
```

### 3. SSL/TLS Setup
```bash
# Copy certificates to certs directory
mkdir -p ./certs
cp /path/to/cert.pem ./certs/tls.crt
cp /path/to/key.pem ./certs/tls.key
chmod 600 ./certs/tls.key
```

## Security Hardening

### 1. Firewall Configuration
```bash
# UFW (Ubuntu)
sudo ufw default deny incoming
sudo ufw default allow outgoing
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 7880/tcp  # HTTP API
sudo ufw allow 7881/tcp  # WebSocket
sudo ufw allow 7882/tcp  # TURN
sudo ufw allow 50000:50100/udp  # WebRTC media
sudo ufw enable
```

### 2. API Key Management
```bash
# Rotate keys regularly
docker exec livekit-server livekit-server generate-keys

# Store keys in environment variables
export LIVEKIT_KEYS="key1:secret1
key2:secret2"
```

### 3. Enable Audit Logging
Configure in code to use the audit package:

```go
import "github.com/livekit/livekit-server/pkg/audit"

auditLogger := audit.NewLogger(audit.NewSimpleMemoryBackend())
auditLogger.LogAuthSuccess(ctx, apiKey, ipAddress)
```

### 4. Rate Limiting
```go
import "github.com/livekit/livekit-server/pkg/ratelimit"

limiter := ratelimit.NewLimiter(ratelimit.Config{
    GlobalRPS: 10000,
    ParticipantRPS: 50,
    RoomRPS: 1000,
    IPRPS: 100,
})

if !limiter.AllowParticipant(participantID) {
    // Reject request
}
```

### 5. Input Validation
```go
import "github.com/livekit/livekit-server/pkg/validation"

validator := validation.NewValidator()
if err := validator.ValidateRoomName(roomName); err != nil {
    // Handle validation error
}
```

## Monitoring & Logging

### 1. Prometheus Metrics
Access at: `http://<server>:9090`

Key metrics to monitor:
- `livekit_rooms_active` - Active rooms count
- `livekit_participants_active` - Active participants
- `livekit_cpu_usage` - CPU usage percentage
- `livekit_memory_usage` - Memory usage bytes
- `process_resident_memory_bytes` - Process memory

### 2. Grafana Dashboards
Access at: `http://<server>:3000`

Create dashboards for:
- System health (CPU, memory, disk)
- WebRTC metrics (bitrate, latency, packet loss)
- Room activity
- Connection statistics
- Error rates

### 3. Logging
```bash
# View logs
docker-compose -f docker-compose.prod.yml logs -f livekit

# Set log level via environment
LOG_LEVEL=debug docker-compose -f docker-compose.prod.yml up
```

### 4. Alerting Rules
Create Prometheus alert rules:

```yaml
groups:
  - name: livekit.rules
    interval: 30s
    rules:
      - alert: HighCPUUsage
        expr: process_cpu_seconds_total > 0.8
        for: 5m
        
      - alert: HighMemoryUsage
        expr: process_resident_memory_bytes > 3000000000
        for: 5m
        
      - alert: ServiceDown
        expr: up{job="livekit"} == 0
        for: 1m
```

## Backup & Recovery

### 1. Redis Backup
```bash
# Create backup
docker exec livekit-redis redis-cli BGSAVE

# Copy backup
docker cp livekit-redis:/data/dump.rdb ./backups/

# Restore backup
docker cp ./backups/dump.rdb livekit-redis:/data/
docker exec livekit-redis redis-cli SHUTDOWN NOSAVE
```

### 2. Configuration Backup
```bash
# Backup configurations
tar czf backups/config-$(date +%Y%m%d_%H%M%S).tar.gz \
    ./config.yaml \
    ./certs/ \
    ./monitoring/
```

### 3. Automated Backups
```bash
#!/bin/bash
# backup.sh - Daily backup script

BACKUP_DIR="/backups/livekit"
DATE=$(date +%Y%m%d_%H%M%S)

mkdir -p $BACKUP_DIR

# Redis backup
docker exec livekit-redis redis-cli BGSAVE
docker cp livekit-redis:/data/dump.rdb $BACKUP_DIR/dump-$DATE.rdb

# Config backup
tar czf $BACKUP_DIR/config-$DATE.tar.gz \
    -C /app config.yaml certs/

# Cleanup old backups (keep 30 days)
find $BACKUP_DIR -mtime +30 -delete

echo "Backup completed: $BACKUP_DIR"
```

## Troubleshooting

### Issue: High Memory Usage
```bash
# Check process memory
docker stats livekit-server

# Adjust memory limits in docker-compose.prod.yml
# or set GOMEMLIMIT environment variable
```

### Issue: Connection Refused
```bash
# Check if services are running
docker-compose -f docker-compose.prod.yml ps

# Check port bindings
netstat -tuln | grep 788
```

### Issue: Redis Connection Error
```bash
# Test Redis connection
docker exec livekit-redis redis-cli ping

# Check Redis logs
docker-compose -f docker-compose.prod.yml logs redis
```

### Issue: High CPU Usage
```bash
# Profile CPU usage
docker exec livekit-server go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Check logs for errors
docker-compose -f docker-compose.prod.yml logs livekit --tail=100
```

## Performance Tuning

### 1. System Tuning
```bash
# Increase file descriptors
ulimit -n 65536

# TCP tuning
sysctl -w net.core.rmem_max=134217728
sysctl -w net.core.wmem_max=134217728
sysctl -w net.core.netdev_max_backlog=5000
```

### 2. LiveKit Tuning
```yaml
# In config.yaml
rtc:
  port_range_start: 50000
  port_range_end: 50100
  max_sessions: 10000
  
redis:
  pool_size: 20
```

### 3. Docker Resource Limits
Adjust in `docker-compose.prod.yml`:
```yaml
deploy:
  resources:
    limits:
      cpus: '8'
      memory: 16G
    reservations:
      cpus: '4'
      memory: 8G
```

## Disaster Recovery

### 1. RTO/RPO Goals
- **RTO (Recovery Time Objective)**: 15 minutes
- **RPO (Recovery Point Objective)**: 5 minutes

### 2. Failover Plan
```bash
# Setup secondary server with same configuration
# DNS failover: Update DNS to point to secondary
# Manual step: Promote secondary to primary
```

### 3. Data Recovery
```bash
# Restore from backup
docker stop livekit-redis
docker rm livekit-redis
docker cp backups/dump.rdb /var/lib/docker/volumes/redis-data/_data/
docker-compose -f docker-compose.prod.yml up -d redis
```

### 4. Health Verification
```bash
# Verify all services
docker-compose -f docker-compose.prod.yml ps

# Test functionality
curl -X POST http://localhost:7880/livekit.RoomService/CreateRoom \
  -H "Authorization: Bearer <token>" \
  -d '{"room":"test-room"}'
```

## Best Practices

1. **Always use HTTPS** in production
2. **Rotate API keys** regularly (monthly)
3. **Monitor metrics** continuously
4. **Backup daily** with off-site replication
5. **Test failover** quarterly
6. **Keep logs** for 90 days minimum
7. **Update dependencies** monthly
8. **Document changes** in runbook
9. **Test disaster recovery** regularly
10. **Review security** quarterly

## Support & Resources

- GitHub: https://github.com/livekit/livekit-server
- Documentation: https://docs.livekit.io
- Issues: https://github.com/livekit/livekit-server/issues
- Slack Community: https://livekit.io/join-slack

---

**Last Updated**: 2025-01-31
**Version**: 1.0
**Maintained By**: LiveKit Team
