# LiveKit Operations Runbook

## Table of Contents
- [Common Operations](#common-operations)
- [Incident Response](#incident-response)
- [Maintenance Windows](#maintenance-windows)
- [Emergency Procedures](#emergency-procedures)
- [Performance Optimization](#performance-optimization)

## Common Operations

### Starting the Service
```bash
# Docker Compose
docker-compose -f docker-compose.prod.yml up -d

# Kubernetes
kubectl create namespace livekit
kubectl apply -f livekit-k8s-deployment.yaml
```

### Stopping the Service (Gracefully)
```bash
# Docker Compose
docker-compose -f docker-compose.prod.yml down

# Kubernetes
kubectl delete namespace livekit
# OR for graceful termination with timeout:
kubectl delete pods -n livekit --all --grace-period=60
```

### Viewing Logs
```bash
# Docker Compose
docker-compose -f docker-compose.prod.yml logs -f livekit --tail=100

# Kubernetes
kubectl logs -n livekit deployment/livekit -f --tail=100
kubectl logs -n livekit deployment/livekit --all-containers=true --timestamps=true

# Search for errors
kubectl logs -n livekit deployment/livekit | grep ERROR
```

### Checking Service Health
```bash
# HTTP health check
curl http://localhost:7880/health
# Expected: {"healthy": true}

# Redis health
curl http://localhost:9090/api/v1/query?query=redis_up
docker exec livekit-redis redis-cli ping

# Metrics
curl http://localhost:9090/api/v1/query?query=process_uptime_seconds
```

### Restarting a Service
```bash
# Restart LiveKit pod (Kubernetes)
kubectl rollout restart deployment/livekit -n livekit

# Restart specific pod
kubectl delete pod <pod-name> -n livekit

# Recreate all pods
kubectl scale deployment livekit -n livekit --replicas=0
kubectl scale deployment livekit -n livekit --replicas=3
```

### API Key Rotation
```bash
# Generate new keys
openssl rand -hex 16  # API Key
openssl rand -hex 32  # Secret

# Update environment
export LIVEKIT_KEYS="newkey:newsecret"

# Update secret in Kubernetes
kubectl create secret generic livekit-keys \
  --from-literal=keys="newkey:newsecret" \
  -n livekit --dry-run=client -o yaml | kubectl apply -f -

# Restart pods to pick up new keys
kubectl rollout restart deployment/livekit -n livekit
```

## Incident Response

### Issue: High Latency
**Severity**: Medium | **Response Time**: 15 minutes

**Symptoms**:
- Users report delayed audio/video
- Metrics show high p95/p99 latencies
- Network packet loss > 2%

**Investigation**:
```bash
# Check node load
kubectl top nodes
kubectl top pods -n livekit

# Check network metrics
kubectl get events -n livekit
curl http://localhost:9090/api/v1/query?query=network_latency_ms

# Check packet loss
curl http://localhost:9090/api/v1/query?query=packet_loss_percent
```

**Resolution**:
```bash
# Scale up if needed
kubectl scale deployment livekit -n livekit --replicas=5

# Check and clear Redis cache
docker exec livekit-redis redis-cli DBSIZE
docker exec livekit-redis redis-cli INFO memory

# Monitor improvement
watch -n 1 'kubectl top pods -n livekit'
```

### Issue: Out of Memory
**Severity**: Critical | **Response Time**: 5 minutes

**Symptoms**:
- Pod eviction due to memory pressure
- OOMKilled events
- Reduced performance

**Investigation**:
```bash
# Check memory usage
kubectl describe pod <pod-name> -n livekit
kubectl top pods -n livekit --containers

# Check limits
kubectl get deployment livekit -n livekit -o yaml | grep -A 5 resources

# Profile memory usage
kubectl exec -it <pod-name> -n livekit -- \
  go tool pprof http://localhost:6060/debug/pprof/heap
```

**Resolution**:
1. Increase memory limits in deployment
2. Reduce number of replicas if memory insufficient
3. Clear old sessions from Redis:
```bash
docker exec livekit-redis redis-cli FLUSHDB
```

### Issue: High CPU Usage
**Severity**: Medium | **Response Time**: 10 minutes

**Symptoms**:
- CPU utilization > 90%
- Slow response times
- Service degradation

**Investigation**:
```bash
# Check CPU metrics
kubectl top pods -n livekit

# CPU profiling
kubectl exec -it <pod-name> -n livekit -- \
  go tool pprof http://localhost:6060/debug/pprof/profile?seconds=30

# Check for hot spots
curl http://localhost:9090/api/v1/query?query=rate(process_cpu_seconds_total[5m])
```

**Resolution**:
```bash
# Identify resource-intensive operations
kubectl logs -n livekit deployment/livekit | grep -i "high\|slow\|expensive"

# Scale horizontally
kubectl scale deployment livekit -n livekit --replicas=5

# Optimize queries/operations based on logs
```

### Issue: Redis Connection Errors
**Severity**: Critical | **Response Time**: 2 minutes

**Symptoms**:
- Connection refused errors
- Session data unavailable
- User participantsmissing

**Investigation**:
```bash
# Check Redis status
kubectl get pods -n livekit -l app=redis
kubectl logs -n livekit deployment/redis

# Test connectivity
kubectl exec -it <livekit-pod> -n livekit -- \
  redis-cli -h redis-service ping

# Check Redis memory
docker exec livekit-redis redis-cli INFO memory
```

**Resolution**:
```bash
# Restart Redis
kubectl rollout restart deployment/redis -n livekit

# If data corruption suspected:
kubectl exec -it <redis-pod> -n livekit -- \
  redis-cli SHUTDOWN NOSAVE

# Restore from backup
kubectl cp backup/dump.rdb <redis-pod>:/data/
kubectl rollout restart deployment/redis -n livekit
```

### Issue: Connection Failures
**Severity**: Critical | **Response Time**: 2 minutes

**Symptoms**:
- Clients unable to connect
- WebSocket handshake fails
- TURN server unreachable

**Investigation**:
```bash
# Check service availability
kubectl get svc -n livekit
kubectl describe svc livekit-service -n livekit

# Check port bindings
kubectl exec -it <pod-name> -n livekit -- netstat -tuln | grep 788

# Test connection
kubectl exec -it <pod-name> -n livekit -- \
  curl -v http://localhost:7880/health
```

**Resolution**:
```bash
# Verify service configuration
kubectl get service livekit-service -n livekit -o yaml

# Check node networking
kubectl get nodes -o wide
kubectl describe node <node-name>

# Restart networking if needed
kubectl delete pod -l app=livekit -n livekit
```

## Maintenance Windows

### Scheduled Maintenance
**Duration**: 2-4 hours | **Frequency**: Monthly

**Before**:
```bash
# Notify users
# Announce 24-48 hours in advance
# Set maintenance mode if available

# Backup current state
./backup.sh
```

**During**:
```bash
# Enable maintenance mode
kubectl patch deployment livekit -n livekit -p \
  '{"spec":{"template":{"spec":{"activeDeadlineSeconds":120}}}}'

# Perform maintenance:
# 1. Update certificates if needed
# 2. Update dependencies
# 3. Run security patches
# 4. Update configuration

# Restart services
kubectl rollout restart deployment/livekit -n livekit

# Wait for readiness
kubectl rollout status deployment/livekit -n livekit
```

**After**:
```bash
# Verify all services
kubectl get pods -n livekit
curl http://localhost:7880/health

# Run smoke tests
./test/smoke-tests.sh

# Monitor metrics for 30 minutes
# Announce service restoration
```

## Emergency Procedures

### Emergency Shutdown
**Use when**: Service is causing harm or critical security issue

```bash
# Stop immediately
docker-compose -f docker-compose.prod.yml kill

# Or for Kubernetes:
kubectl delete namespace livekit
```

### Emergency Scale Down
**Use when**: Resource exhaustion or cascading failures

```bash
# Scale to minimal
kubectl scale deployment livekit -n livekit --replicas=1

# Monitor
watch -n 1 'kubectl top pods -n livekit'
```

### Emergency Data Wipe
**Use when**: Data corruption or security breach suspected

```bash
# Backup current data first
./backup.sh

# Wipe Redis
docker exec livekit-redis redis-cli FLUSHALL

# Restart services
docker-compose -f docker-compose.prod.yml restart
```

### Rollback to Previous Version
**Use when**: New deployment causes issues

```bash
# Check rollout history
kubectl rollout history deployment/livekit -n livekit

# Rollback to previous version
kubectl rollout undo deployment/livekit -n livekit

# Or to specific revision
kubectl rollout undo deployment/livekit -n livekit --to-revision=2

# Monitor
kubectl rollout status deployment/livekit -n livekit
```

## Performance Optimization

### Optimize Redis
```bash
# Check Redis key space
docker exec livekit-redis redis-cli INFO keyspace

# Optimize memory
docker exec livekit-redis redis-cli CONFIG SET maxmemory-policy allkeys-lru

# Monitor Redis commands
docker exec livekit-redis redis-cli MONITOR
```

### Connection Pooling
Check and optimize in config.yaml:
```yaml
redis:
  pool_size: 20
  max_retries: 3
  connection_timeout: 10s
```

### Database Indexing
For better query performance (when using SQL store):
```sql
CREATE INDEX idx_room_id ON participants(room_id);
CREATE INDEX idx_participant_id ON participants(participant_id);
CREATE INDEX idx_created_at ON rooms(created_at);
```

### Load Balancing
Configure in docker-compose or Kubernetes:
```yaml
# Kubernetes loadBalancer
spec:
  type: LoadBalancer
  sessionAffinity: ClientIP  # Sticky sessions for WebRTC
```

---

**Emergency Contacts**:
- On-call Engineer: (via PagerDuty)
- Platform Team: #platform-team (Slack)
- Last Updated: 2025-01-31
