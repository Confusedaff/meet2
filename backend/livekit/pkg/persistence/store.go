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

package persistence

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/livekit/protocol/logger"
)

// Store defines the interface for data persistence
type Store interface {
	// Room operations
	SaveRoom(ctx context.Context, room *RoomData) error
	GetRoom(ctx context.Context, roomID string) (*RoomData, error)
	DeleteRoom(ctx context.Context, roomID string) error
	ListRooms(ctx context.Context) ([]*RoomData, error)

	// Participant operations
	SaveParticipant(ctx context.Context, roomID string, participant *ParticipantData) error
	GetParticipant(ctx context.Context, roomID string, participantID string) (*ParticipantData, error)
	DeleteParticipant(ctx context.Context, roomID string, participantID string) error
	ListParticipants(ctx context.Context, roomID string) ([]*ParticipantData, error)

	// Session operations
	SaveSession(ctx context.Context, session *SessionData) error
	GetSession(ctx context.Context, sessionID string) (*SessionData, error)
	DeleteSession(ctx context.Context, sessionID string) error

	// Configuration operations
	SaveConfig(ctx context.Context, key string, value interface{}) error
	GetConfig(ctx context.Context, key string) (interface{}, error)
	DeleteConfig(ctx context.Context, key string) error

	// Health check
	HealthCheck(ctx context.Context) error
}

// RoomData represents persisted room information
type RoomData struct {
	RoomID          string                 `json:"room_id"`
	RoomName        string                 `json:"room_name"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	NumParticipants int                    `json:"num_participants"`
	MaxParticipants int                    `json:"max_participants"`
	Metadata        string                 `json:"metadata,omitempty"`
	EmptyTimeout    int                    `json:"empty_timeout,omitempty"`
	CustomData      map[string]interface{} `json:"custom_data,omitempty"`
}

// ParticipantData represents persisted participant information
type ParticipantData struct {
	ParticipantID string                 `json:"participant_id"`
	RoomID        string                 `json:"room_id"`
	Identity      string                 `json:"identity"`
	Metadata      string                 `json:"metadata,omitempty"`
	State         string                 `json:"state"`
	JoinedAt      time.Time              `json:"joined_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
	Tracks        map[string]interface{} `json:"tracks,omitempty"`
	Permissions   map[string]bool        `json:"permissions,omitempty"`
	CustomData    map[string]interface{} `json:"custom_data,omitempty"`
}

// SessionData represents a user session
type SessionData struct {
	SessionID     string                 `json:"session_id"`
	APIKey        string                 `json:"api_key"`
	ParticipantID string                 `json:"participant_id,omitempty"`
	RoomID        string                 `json:"room_id,omitempty"`
	CreatedAt     time.Time              `json:"created_at"`
	ExpiresAt     time.Time              `json:"expires_at"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// MemoryStore provides in-memory persistence (suitable for single node deployments)
type MemoryStore struct {
	rooms        map[string]*RoomData
	participants map[string]map[string]*ParticipantData
	sessions     map[string]*SessionData
	config       map[string]interface{}
	mu           sync.RWMutex
}

// NewMemoryStore creates a new memory-based store
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		rooms:        make(map[string]*RoomData),
		participants: make(map[string]map[string]*ParticipantData),
		sessions:     make(map[string]*SessionData),
		config:       make(map[string]interface{}),
	}
}

// SaveRoom saves room data
func (ms *MemoryStore) SaveRoom(ctx context.Context, room *RoomData) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	room.UpdatedAt = time.Now()
	ms.rooms[room.RoomID] = room
	logger.Debugw("room saved", "roomID", room.RoomID)
	return nil
}

// GetRoom retrieves room data
func (ms *MemoryStore) GetRoom(ctx context.Context, roomID string) (*RoomData, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	room, exists := ms.rooms[roomID]
	if !exists {
		return nil, fmt.Errorf("room not found: %s", roomID)
	}
	return room, nil
}

// DeleteRoom deletes room data
func (ms *MemoryStore) DeleteRoom(ctx context.Context, roomID string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	delete(ms.rooms, roomID)
	delete(ms.participants, roomID)
	logger.Debugw("room deleted", "roomID", roomID)
	return nil
}

// ListRooms lists all rooms
func (ms *MemoryStore) ListRooms(ctx context.Context) ([]*RoomData, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	rooms := make([]*RoomData, 0, len(ms.rooms))
	for _, room := range ms.rooms {
		rooms = append(rooms, room)
	}
	return rooms, nil
}

// SaveParticipant saves participant data
func (ms *MemoryStore) SaveParticipant(ctx context.Context, roomID string, participant *ParticipantData) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if ms.participants[roomID] == nil {
		ms.participants[roomID] = make(map[string]*ParticipantData)
	}

	participant.UpdatedAt = time.Now()
	ms.participants[roomID][participant.ParticipantID] = participant
	logger.Debugw("participant saved", "roomID", roomID, "participantID", participant.ParticipantID)
	return nil
}

// GetParticipant retrieves participant data
func (ms *MemoryStore) GetParticipant(ctx context.Context, roomID string, participantID string) (*ParticipantData, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	if ms.participants[roomID] == nil {
		return nil, fmt.Errorf("room not found: %s", roomID)
	}

	participant, exists := ms.participants[roomID][participantID]
	if !exists {
		return nil, fmt.Errorf("participant not found: %s", participantID)
	}
	return participant, nil
}

// DeleteParticipant deletes participant data
func (ms *MemoryStore) DeleteParticipant(ctx context.Context, roomID string, participantID string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	if ms.participants[roomID] != nil {
		delete(ms.participants[roomID], participantID)
	}
	logger.Debugw("participant deleted", "roomID", roomID, "participantID", participantID)
	return nil
}

// ListParticipants lists participants in a room
func (ms *MemoryStore) ListParticipants(ctx context.Context, roomID string) ([]*ParticipantData, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	participants, exists := ms.participants[roomID]
	if !exists {
		return make([]*ParticipantData, 0), nil
	}

	result := make([]*ParticipantData, 0, len(participants))
	for _, p := range participants {
		result = append(result, p)
	}
	return result, nil
}

// SaveSession saves session data
func (ms *MemoryStore) SaveSession(ctx context.Context, session *SessionData) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.sessions[session.SessionID] = session
	logger.Debugw("session saved", "sessionID", session.SessionID)
	return nil
}

// GetSession retrieves session data
func (ms *MemoryStore) GetSession(ctx context.Context, sessionID string) (*SessionData, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	session, exists := ms.sessions[sessionID]
	if !exists {
		return nil, fmt.Errorf("session not found: %s", sessionID)
	}
	return session, nil
}

// DeleteSession deletes session data
func (ms *MemoryStore) DeleteSession(ctx context.Context, sessionID string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	delete(ms.sessions, sessionID)
	logger.Debugw("session deleted", "sessionID", sessionID)
	return nil
}

// SaveConfig saves configuration
func (ms *MemoryStore) SaveConfig(ctx context.Context, key string, value interface{}) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	ms.config[key] = value
	logger.Debugw("config saved", "key", key)
	return nil
}

// GetConfig retrieves configuration
func (ms *MemoryStore) GetConfig(ctx context.Context, key string) (interface{}, error) {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	value, exists := ms.config[key]
	if !exists {
		return nil, fmt.Errorf("config not found: %s", key)
	}
	return value, nil
}

// DeleteConfig deletes configuration
func (ms *MemoryStore) DeleteConfig(ctx context.Context, key string) error {
	ms.mu.Lock()
	defer ms.mu.Unlock()

	delete(ms.config, key)
	return nil
}

// HealthCheck performs a health check
func (ms *MemoryStore) HealthCheck(ctx context.Context) error {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	// Simple check: can we access data structures
	_ = len(ms.rooms)
	return nil
}

// StoreSnapshot represents a point-in-time snapshot of store state
type StoreSnapshot struct {
	Timestamp        time.Time              `json:"timestamp"`
	RoomCount        int                    `json:"room_count"`
	ParticipantCount int                    `json:"participant_count"`
	SessionCount     int                    `json:"session_count"`
	Data             map[string]interface{} `json:"data"`
}

// Snapshot creates a snapshot of the current store state
func (ms *MemoryStore) Snapshot(ctx context.Context) *StoreSnapshot {
	ms.mu.RLock()
	defer ms.mu.RUnlock()

	roomData := make(map[string]interface{})
	for id, room := range ms.rooms {
		data, _ := json.Marshal(room)
		roomData[id] = string(data)
	}

	participantCount := 0
	for _, pmap := range ms.participants {
		participantCount += len(pmap)
	}

	return &StoreSnapshot{
		Timestamp:        time.Now(),
		RoomCount:        len(ms.rooms),
		ParticipantCount: participantCount,
		SessionCount:     len(ms.sessions),
		Data:             roomData,
	}
}
