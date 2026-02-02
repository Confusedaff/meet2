# Quick Start Guide - Production LiveKit

## 30-Second Quick Start

```bash
# Clone and setup
cd backend/livekit
export NODE_IP=<your-server-ip>
export LIVEKIT_KEYS="devkey:secret"

# Start with Docker Compose
docker-compose -f ../../docker-compose.prod.yml up -d

# Verify health
curl http://localhost:7880/health
```

## 5-Minute Setup

### Step 1: Generate API Keys
```bash
# API Key (16 bytes hex)
API_KEY=$(openssl rand -hex 16)
echo "API Key: $API_KEY"

# API Secret (32 bytes hex)  
API_SECRET=$(openssl rand -hex 32)
echo "API Secret: $API_SECRET"
```

### Step 2: Create .env File
```bash
cat > .env << EOF
NODE_IP=<your-public-ip>
LIVEKIT_KEYS="${API_KEY}:${API_SECRET}"
GRAFANA_PASSWORD=$(openssl rand -base64 12)
EOF
```

### Step 3: Start Services
```bash
docker-compose -f docker-compose.prod.yml up -d
```

### Step 4: Verify
```bash
# Check all services
docker-compose -f docker-compose.prod.yml ps

# Test LiveKit
curl http://localhost:7880/health

# Access dashboards
# - Grafana: http://localhost:3000
# - Prometheus: http://localhost:9090
```

## For Kubernetes

```bash
# Apply deployment
kubectl apply -f livekit-k8s-deployment.yaml

# Check status
kubectl get pods -n livekit

# Port forward for testing
kubectl port-forward -n livekit svc/livekit-service 7880:7880

# Test health
curl http://localhost:7880/health
```

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│                    Load Balancer                         │
└─────────────────┬───────────────────────────────────────┘
                  │
        ┌─────────┼─────────┐
        ▼         ▼         ▼
    ┌────────┐ ┌────────┐ ┌────────┐
    │ LiveKit│ │ LiveKit│ │ LiveKit│  (3+ replicas)
    │  Pod 1 │ │  Pod 2 │ │  Pod 3 │
    └────┬───┘ └───┬────┘ └────┬───┘
         │         │           │
         └─────────┼───────────┘
                   ▼
            ┌─────────────┐
            │   Redis     │  (Session state)
            └─────────────┘
                   │
        ┌──────────┼──────────┐
        ▼          ▼          ▼
    ┌────────┐ ┌────────┐ ┌────────┐
    │Prometheus│ │Grafana │ │ Logs  │
    └────────┘ └────────┘ └────────┘
```

## Key Features Enabled

✅ **Security**
- Rate limiting (50 RPS per participant)
- Input validation
- Audit logging
- TLS/SSL ready

✅ **Reliability**
- Circuit breakers
- Health checks
- Persistent storage
- Error handling

✅ **Scalability**
- Docker containerization
- Kubernetes ready
- Horizontal scaling
- Load balancing

✅ **Observability**
- Prometheus metrics
- Grafana dashboards
- Structured logging
- Health endpoints

## Common Commands

### Health & Status
```bash
# Health check
curl http://localhost:7880/health

# Metrics
curl http://localhost:9090/api/v1/query?query=up

# Logs
docker-compose logs -f livekit
```

### Operations
```bash
# Restart service
docker-compose restart livekit

# Scale up (Kubernetes)
kubectl scale deployment livekit -n livekit --replicas=5

# View logs
docker-compose logs livekit --tail=100

# API key rotation
export LIVEKIT_KEYS="newkey:newsecret"
docker-compose up -d
```

### Testing
```bash
# Create room (requires auth)
curl -X POST http://localhost:7880/livekit.RoomService/CreateRoom \
  -H "Authorization: Bearer <token>" \
  -d '{"room":"test"}'

# List rooms
curl -X GET http://localhost:7880/livekit.RoomService/ListRooms \
  -H "Authorization: Bearer <token>"
```

## Monitoring

- **Grafana**: http://localhost:3000
  - Default: admin / (password from GRAFANA_PASSWORD)
  - Pre-configured dashboards
  
- **Prometheus**: http://localhost:9090
  - Query metrics
  - Set up alerts
  - 30-day retention

## Documentation

- **Production Guide**: PRODUCTION_DEPLOYMENT_GUIDE.md
- **Operations Runbook**: OPERATIONS_RUNBOOK.md
- **Summary**: PRODUCTION_SUMMARY.md

## Troubleshooting

### Services Not Starting
```bash
# Check Docker daemon
docker ps

# Check logs
docker-compose logs

# Verify ports are free
netstat -tuln | grep 788
```

### High Memory Usage
```bash
# Check memory
docker stats

# Restart service
docker-compose restart livekit

# Check for connection leaks
docker-compose logs livekit | grep "connection"
```

### Redis Connection Failed
```bash
# Check Redis
docker-compose logs redis

# Test connection
docker exec livekit-redis redis-cli ping

# Restart Redis
docker-compose restart redis
```

## Next Steps

1. **Configure Security**
   - Set strong API keys
   - Enable TLS certificates
   - Configure firewall rules

2. **Setup Monitoring**
   - Access Grafana dashboards
   - Configure Prometheus alerts
   - Set up log aggregation

3. **Production Deployment**
   - Follow PRODUCTION_DEPLOYMENT_GUIDE.md
   - Configure SSL/TLS
   - Set up backups
   - Run load tests

4. **Integration**
   - Implement Room management
   - Add user authentication
   - Connect to your backend
   - Setup webhooks

## Performance Tips

- **Scale Horizontally**: Add more pods/instances for more participants
- **Optimize Redis**: Adjust maxmemory policy
- **Monitor Metrics**: Watch CPU and memory usage
- **Load Test**: Test with 100-1000 participants before production
- **Tune OS**: Increase file descriptors and buffer sizes

## Support

- **GitHub**: https://github.com/livekit/livekit-server
- **Docs**: https://docs.livekit.io
- **Community**: https://livekit.io/join-slack

---

**Ready for Production**: ✅ Yes
**Last Updated**: 2025-01-31
