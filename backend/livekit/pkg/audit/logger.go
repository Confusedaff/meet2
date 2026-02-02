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

package audit

import (
	"context"
	"fmt"
	"time"

	"github.com/livekit/protocol/logger"
)

// EventType represents the type of audit event
type EventType string

const (
	// Authentication events
	EventAuthSuccess  EventType = "auth.success"
	EventAuthFailure  EventType = "auth.failure"
	EventTokenCreated EventType = "token.created"
	EventTokenRevoked EventType = "token.revoked"

	// Room events
	EventRoomCreated  EventType = "room.created"
	EventRoomDeleted  EventType = "room.deleted"
	EventRoomLocked   EventType = "room.locked"
	EventRoomUnlocked EventType = "room.unlocked"

	// Participant events
	EventParticipantJoined     EventType = "participant.joined"
	EventParticipantLeft       EventType = "participant.left"
	EventParticipantKicked     EventType = "participant.kicked"
	EventParticipantRestricted EventType = "participant.restricted"

	// Permission events
	EventPermissionGranted EventType = "permission.granted"
	EventPermissionRevoked EventType = "permission.revoked"

	// Configuration changes
	EventConfigChanged EventType = "config.changed"
	EventKeyRotated    EventType = "key.rotated"

	// Security events
	EventSecurityViolation EventType = "security.violation"
	EventAnomalyDetected   EventType = "anomaly.detected"
)

// AuditLog represents a single audit log entry
type AuditLog struct {
	Timestamp   time.Time
	EventType   EventType
	ActorID     string // API key, admin, system
	TargetID    string // room, participant, etc.
	Action      string
	Description string
	Result      string // success, failure
	Metadata    map[string]interface{}
	IPAddress   string
	UserAgent   string
}

// Logger handles audit logging
type Logger struct {
	backend AuditBackend
}

// AuditBackend is the interface for storing audit logs
type AuditBackend interface {
	Write(ctx context.Context, log *AuditLog) error
	Query(ctx context.Context, filters map[string]interface{}) ([]*AuditLog, error)
}

// NewLogger creates a new audit logger
func NewLogger(backend AuditBackend) *Logger {
	return &Logger{
		backend: backend,
	}
}

// LogAuthSuccess logs successful authentication
func (l *Logger) LogAuthSuccess(ctx context.Context, apiKey, ipAddress string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventAuthSuccess,
		ActorID:     apiKey,
		Action:      "authenticate",
		Result:      "success",
		IPAddress:   ipAddress,
		Description: "API authentication successful",
	})
}

// LogAuthFailure logs authentication failure
func (l *Logger) LogAuthFailure(ctx context.Context, apiKey, reason, ipAddress string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventAuthFailure,
		ActorID:     apiKey,
		Action:      "authenticate",
		Result:      "failure",
		IPAddress:   ipAddress,
		Description: fmt.Sprintf("API authentication failed: %s", reason),
	})
}

// LogRoomCreated logs room creation
func (l *Logger) LogRoomCreated(ctx context.Context, roomName, createdBy string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventRoomCreated,
		ActorID:     createdBy,
		TargetID:    roomName,
		Action:      "create_room",
		Result:      "success",
		Description: fmt.Sprintf("Room '%s' created", roomName),
	})
}

// LogRoomDeleted logs room deletion
func (l *Logger) LogRoomDeleted(ctx context.Context, roomName, deletedBy string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventRoomDeleted,
		ActorID:     deletedBy,
		TargetID:    roomName,
		Action:      "delete_room",
		Result:      "success",
		Description: fmt.Sprintf("Room '%s' deleted", roomName),
	})
}

// LogParticipantJoined logs participant joining
func (l *Logger) LogParticipantJoined(ctx context.Context, roomName, participantID, identity string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventParticipantJoined,
		TargetID:    participantID,
		Action:      "join_room",
		Result:      "success",
		Description: fmt.Sprintf("Participant '%s' (%s) joined room '%s'", identity, participantID, roomName),
		Metadata: map[string]interface{}{
			"room":     roomName,
			"identity": identity,
		},
	})
}

// LogParticipantLeft logs participant leaving
func (l *Logger) LogParticipantLeft(ctx context.Context, roomName, participantID, identity string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventParticipantLeft,
		TargetID:    participantID,
		Action:      "leave_room",
		Result:      "success",
		Description: fmt.Sprintf("Participant '%s' (%s) left room '%s'", identity, participantID, roomName),
		Metadata: map[string]interface{}{
			"room":     roomName,
			"identity": identity,
		},
	})
}

// LogSecurityViolation logs security violations
func (l *Logger) LogSecurityViolation(ctx context.Context, violationType, description, ipAddress string) error {
	return l.logEvent(ctx, &AuditLog{
		Timestamp:   time.Now(),
		EventType:   EventSecurityViolation,
		Action:      violationType,
		Result:      "violation",
		IPAddress:   ipAddress,
		Description: description,
	})
}

// logEvent writes an audit log entry
func (l *Logger) logEvent(ctx context.Context, log *AuditLog) error {
	if log.Timestamp.IsZero() {
		log.Timestamp = time.Now()
	}

	if err := l.backend.Write(ctx, log); err != nil {
		logger.Errorw("failed to write audit log", err)
		return err
	}

	logger.Debugw("audit event logged",
		"eventType", log.EventType,
		"actorID", log.ActorID,
		"targetID", log.TargetID,
	)

	return nil
}

// SimpleMemoryBackend stores audit logs in memory (for demo/testing)
type SimpleMemoryBackend struct {
	logs []*AuditLog
}

// NewSimpleMemoryBackend creates an in-memory audit backend
func NewSimpleMemoryBackend() *SimpleMemoryBackend {
	return &SimpleMemoryBackend{
		logs: make([]*AuditLog, 0),
	}
}

// Write stores a log entry
func (b *SimpleMemoryBackend) Write(ctx context.Context, log *AuditLog) error {
	b.logs = append(b.logs, log)
	return nil
}

// Query retrieves log entries based on filters
func (b *SimpleMemoryBackend) Query(ctx context.Context, filters map[string]interface{}) ([]*AuditLog, error) {
	// Simple implementation - return all logs
	result := make([]*AuditLog, len(b.logs))
	copy(result, b.logs)
	return result, nil
}

// GetAllLogs returns all audit logs
func (b *SimpleMemoryBackend) GetAllLogs() []*AuditLog {
	result := make([]*AuditLog, len(b.logs))
	copy(result, b.logs)
	return result
}
