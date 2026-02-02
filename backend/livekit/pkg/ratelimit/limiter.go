// Copyright 2025 LiveKit, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package ratelimit

import (
	"context"
	"sync"
	"time"

	"github.com/livekit/protocol/logger"
	"golang.org/x/time/rate"
)

// Limiter provides rate limiting functionality
type Limiter struct {
	limiters map[string]*rate.Limiter
	mutex    sync.RWMutex
	maxRate  rate.Limit
	maxBurst int
}

// Config holds rate limiting configuration
type Config struct {
	// Global rate limit (requests per second)
	GlobalRPS int
	// Per-participant rate limit
	ParticipantRPS int
	// Per-room rate limit
	RoomRPS int
	// IP-based rate limit for API calls
	IPRPS int
}

// NewLimiter creates a new rate limiter
func NewLimiter(cfg Config) *Limiter {
	return &Limiter{
		limiters: make(map[string]*rate.Limiter),
		maxRate:  rate.Limit(cfg.GlobalRPS),
		maxBurst: cfg.GlobalRPS,
	}
}

// AllowParticipant checks if a participant action is allowed
func (l *Limiter) AllowParticipant(participantID string) bool {
	return l.allowAction("participant:"+participantID, rate.Limit(50), 50) // 50 RPS per participant
}

// AllowRoom checks if a room action is allowed
func (l *Limiter) AllowRoom(roomName string) bool {
	return l.allowAction("room:"+roomName, rate.Limit(1000), 1000) // 1000 RPS per room
}

// AllowIPAddress checks if an IP address is rate limited
func (l *Limiter) AllowIPAddress(ipAddress string) bool {
	return l.allowAction("ip:"+ipAddress, rate.Limit(100), 100) // 100 RPS per IP
}

// AllowAPI checks if API call is allowed
func (l *Limiter) AllowAPI(key string) bool {
	return l.allowAction("api:"+key, rate.Limit(500), 500) // 500 RPS per API key
}

// allowAction performs the actual rate limit check
func (l *Limiter) allowAction(key string, limit rate.Limit, burst int) bool {
	l.mutex.RLock()
	limiter, exists := l.limiters[key]
	l.mutex.RUnlock()

	if !exists {
		l.mutex.Lock()
		limiter = rate.NewLimiter(limit, burst)
		l.limiters[key] = limiter
		l.mutex.Unlock()
	}

	allowed := limiter.Allow()
	if !allowed {
		logger.Infow("rate limit exceeded", "key", key)
	}
	return allowed
}

// AllowN checks if n events are allowed (with context for cancellation)
func (l *Limiter) AllowN(ctx context.Context, key string, n int) bool {
	l.mutex.RLock()
	limiter, exists := l.limiters[key]
	l.mutex.RUnlock()

	if !exists {
		l.mutex.Lock()
		limiter = rate.NewLimiter(rate.Limit(100), 100)
		l.limiters[key] = limiter
		l.mutex.Unlock()
	}

	return limiter.AllowN(time.Now(), n)
}

// CleanupExpired removes old limiters to prevent memory leaks
func (l *Limiter) CleanupExpired() {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	// In a real implementation, track last access time and remove old entries
	if len(l.limiters) > 10000 {
		// Reset if too many entries
		logger.Infow("rate limiter cache exceeding limits, resetting", "count", len(l.limiters))
		l.limiters = make(map[string]*rate.Limiter)
	}
}
