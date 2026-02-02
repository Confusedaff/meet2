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

package circuitbreaker

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/livekit/protocol/logger"
)

// State represents the circuit breaker state
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

// Breaker implements the circuit breaker pattern
type Breaker struct {
	name                string
	maxFailures         int64
	resetTimeout        time.Duration
	state               State
	failures            int64
	successes           int64
	lastFailTime        time.Time
	mu                  sync.RWMutex
	stateChangeCallback func(State, State)
}

// Config holds circuit breaker configuration
type Config struct {
	Name         string
	MaxFailures  int64
	ResetTimeout time.Duration
}

// NewBreaker creates a new circuit breaker
func NewBreaker(cfg Config) *Breaker {
	return &Breaker{
		name:         cfg.Name,
		maxFailures:  cfg.MaxFailures,
		resetTimeout: cfg.ResetTimeout,
		state:        StateClosed,
	}
}

// Call executes a function with circuit breaker protection
func (b *Breaker) Call(fn func() error) error {
	b.mu.Lock()
	state := b.state
	b.mu.Unlock()

	if state == StateOpen {
		if time.Since(b.lastFailTime) > b.resetTimeout {
			b.setState(StateHalfOpen)
		} else {
			return fmt.Errorf("circuit breaker open for %s", b.name)
		}
	}

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()

	if err != nil {
		b.recordFailure()
		return err
	}

	b.recordSuccess()
	return nil
}

// recordFailure records a failure and may open the circuit
func (b *Breaker) recordFailure() {
	failures := atomic.AddInt64(&b.failures, 1)
	b.lastFailTime = time.Now()

	if b.state == StateClosed && failures >= b.maxFailures {
		logger.Infow("circuit breaker opened", "name", b.name)
		b.setState(StateOpen)
	} else if b.state == StateHalfOpen {
		logger.Infow("circuit breaker returning to open", "name", b.name)
		b.setState(StateOpen)
	}
}

// recordSuccess records a success and may reset the circuit
func (b *Breaker) recordSuccess() {
	if b.state == StateHalfOpen {
		atomic.StoreInt64(&b.failures, 0)
		atomic.StoreInt64(&b.successes, 0)
		logger.Infow("circuit breaker closed",
			"name", b.name,
		)
		b.setState(StateClosed)
	} else if b.state == StateClosed {
		atomic.StoreInt64(&b.successes, atomic.LoadInt64(&b.successes)+1)
	}
}

// setState changes the circuit breaker state
func (b *Breaker) setState(newState State) {
	oldState := b.state
	b.state = newState

	if b.stateChangeCallback != nil {
		b.stateChangeCallback(oldState, newState)
	}

	logger.Infow("circuit breaker state changed",
		"name", b.name,
		"old_state", stateToString(oldState),
		"new_state", stateToString(newState),
	)
}

// State returns the current state
func (b *Breaker) GetState() State {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.state
}

// IsOpen returns true if the circuit is open
func (b *Breaker) IsOpen() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.state == StateOpen
}

// Reset manually resets the circuit breaker
func (b *Breaker) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()
	atomic.StoreInt64(&b.failures, 0)
	atomic.StoreInt64(&b.successes, 0)
	b.setState(StateClosed)
}

// OnStateChange sets a callback for state changes
func (b *Breaker) OnStateChange(callback func(State, State)) {
	b.stateChangeCallback = callback
}

// stateToString converts state to string
func stateToString(state State) string {
	switch state {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF_OPEN"
	default:
		return "UNKNOWN"
	}
}

// Manager manages multiple circuit breakers
type Manager struct {
	breakers map[string]*Breaker
	mu       sync.RWMutex
}

// NewManager creates a new circuit breaker manager
func NewManager() *Manager {
	return &Manager{
		breakers: make(map[string]*Breaker),
	}
}

// CreateBreaker creates a new breaker
func (m *Manager) CreateBreaker(cfg Config) *Breaker {
	m.mu.Lock()
	defer m.mu.Unlock()

	breaker := NewBreaker(cfg)
	m.breakers[cfg.Name] = breaker
	return breaker
}

// GetBreaker retrieves an existing breaker
func (m *Manager) GetBreaker(name string) *Breaker {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.breakers[name]
}

// ResetAll resets all breakers
func (m *Manager) ResetAll() {
	m.mu.RLock()
	breakers := make([]*Breaker, 0, len(m.breakers))
	for _, b := range m.breakers {
		breakers = append(breakers, b)
	}
	m.mu.RUnlock()

	for _, b := range breakers {
		b.Reset()
	}
}
