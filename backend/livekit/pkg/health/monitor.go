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

package health

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"sync"
	"time"
)

// Status represents the health status
type Status string

const (
	StatusHealthy   Status = "healthy"
	StatusDegraded  Status = "degraded"
	StatusUnhealthy Status = "unhealthy"
)

// Check represents a single health check
type Check struct {
	Name      string                 `json:"name"`
	Status    Status                 `json:"status"`
	Message   string                 `json:"message,omitempty"`
	Timestamp time.Time              `json:"timestamp"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

// HealthReport contains overall health information
type HealthReport struct {
	Status      Status        `json:"status"`
	Timestamp   time.Time     `json:"timestamp"`
	Uptime      time.Duration `json:"uptime_seconds"`
	Checks      []Check       `json:"checks"`
	SystemStats SystemStats   `json:"system_stats"`
}

// SystemStats contains system resource information
type SystemStats struct {
	Goroutines    int     `json:"goroutines"`
	MemoryAllocMB float64 `json:"memory_alloc_mb"`
	MemoryTotalMB float64 `json:"memory_total_mb"`
	MemorySysMB   float64 `json:"memory_sys_mb"`
	HeapAllocMB   float64 `json:"heap_alloc_mb"`
	HeapObjectsK  int     `json:"heap_objects_k"`
	GCRuns        uint32  `json:"gc_runs"`
}

// CheckFunc is a function that performs a health check
type CheckFunc func(ctx context.Context) *Check

// Monitor performs health checks
type Monitor struct {
	checks     map[string]CheckFunc
	startTime  time.Time
	mu         sync.RWMutex
	lastReport *HealthReport
	timeout    time.Duration
}

// NewMonitor creates a new health monitor
func NewMonitor(timeout time.Duration) *Monitor {
	return &Monitor{
		checks:    make(map[string]CheckFunc),
		startTime: time.Now(),
		timeout:   timeout,
	}
}

// RegisterCheck registers a new health check
func (m *Monitor) RegisterCheck(name string, fn CheckFunc) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.checks[name] = fn
}

// GetHealth performs all registered checks and returns the health report
func (m *Monitor) GetHealth(ctx context.Context) *HealthReport {
	m.mu.RLock()
	checks := make(map[string]CheckFunc)
	for k, v := range m.checks {
		checks[k] = v
	}
	m.mu.RUnlock()

	report := &HealthReport{
		Status:      StatusHealthy,
		Timestamp:   time.Now(),
		Uptime:      time.Since(m.startTime),
		Checks:      make([]Check, 0),
		SystemStats: m.getSystemStats(),
	}

	for name, fn := range checks {
		ctx, cancel := context.WithTimeout(ctx, m.timeout)
		check := fn(ctx)
		cancel()

		if check == nil {
			check = &Check{
				Name:      name,
				Status:    StatusHealthy,
				Timestamp: time.Now(),
			}
		}

		report.Checks = append(report.Checks, *check)

		if check.Status == StatusUnhealthy {
			report.Status = StatusUnhealthy
		} else if check.Status == StatusDegraded && report.Status != StatusUnhealthy {
			report.Status = StatusDegraded
		}
	}

	m.mu.Lock()
	m.lastReport = report
	m.mu.Unlock()

	return report
}

// GetLastReport returns the most recent health report
func (m *Monitor) GetLastReport() *HealthReport {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastReport
}

// getSystemStats collects system statistics
func (m *Monitor) getSystemStats() SystemStats {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)

	return SystemStats{
		Goroutines:    runtime.NumGoroutine(),
		MemoryAllocMB: bytesToMB(ms.Alloc),
		MemoryTotalMB: bytesToMB(ms.TotalAlloc),
		MemorySysMB:   bytesToMB(ms.Sys),
		HeapAllocMB:   bytesToMB(ms.HeapAlloc),
		HeapObjectsK:  int(ms.HeapObjects) / 1000,
		GCRuns:        ms.NumGC,
	}
}

// bytesToMB converts bytes to megabytes
func bytesToMB(bytes uint64) float64 {
	return float64(bytes) / (1024 * 1024)
}

// HealthCheckResult is used for simple health checks
type HealthCheckResult struct {
	Healthy bool
	Message string
}

// SimpleCheck returns a basic health check
func SimpleCheck(name string, healthy bool, message string) *Check {
	status := StatusHealthy
	if !healthy {
		status = StatusUnhealthy
	}

	return &Check{
		Name:      name,
		Status:    status,
		Message:   message,
		Timestamp: time.Now(),
	}
}

// DegradedCheck returns a degraded health check
func DegradedCheck(name string, message string) *Check {
	return &Check{
		Name:      name,
		Status:    StatusDegraded,
		Message:   message,
		Timestamp: time.Now(),
	}
}

// HealthJSON returns the health report as JSON
func (hr *HealthReport) HealthJSON() string {
	data, err := json.MarshalIndent(hr, "", "  ")
	if err != nil {
		return fmt.Sprintf(`{"status":"unhealthy","error":"%s"}`, err.Error())
	}
	return string(data)
}
