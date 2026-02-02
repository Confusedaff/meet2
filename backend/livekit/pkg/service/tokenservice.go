// Copyright 2023 LiveKit, Inc.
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

package service

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/livekit/protocol/auth"
	"github.com/livekit/protocol/logger"
)

// TokenService handles LiveKit token generation
type TokenService struct {
	apiKey    string
	apiSecret string
}

// NewTokenService creates a new token service
func NewTokenService(apiKey, apiSecret string) *TokenService {
	return &TokenService{
		apiKey:    apiKey,
		apiSecret: apiSecret,
	}
}

// TokenRequest represents a request to generate a token
type TokenRequest struct {
	Room         string `json:"room"`
	Identity     string `json:"identity"`
	Metadata     string `json:"metadata,omitempty"`
	Canpublish   bool   `json:"canpublish,omitempty"`
	Cansubscribe bool   `json:"cansubscribe,omitempty"`
}

// TokenResponse represents the generated token response
type TokenResponse struct {
	Token string `json:"token"`
	URL   string `json:"url"`
}

// GenerateToken generates a LiveKit access token
func (ts *TokenService) GenerateToken(room, identity string, metadata string) (string, error) {
	if room == "" || identity == "" {
		return "", errors.New("room and identity are required")
	}

	// Create an access token
	at := auth.NewAccessToken(ts.apiKey, ts.apiSecret).
		SetIdentity(identity).
		SetName(identity).
		SetMetadata(metadata)

	// Create video grant
	canPublish := true
	canSubscribe := true
	grant := &auth.VideoGrant{
		RoomJoin:     true,
		Room:         room,
		CanPublish:   &canPublish,
		CanSubscribe: &canSubscribe,
	}
	at.AddGrant(grant)

	// Generate the token
	token, err := at.ToJWT()
	if err != nil {
		logger.Errorw("failed to generate token", err, "room", room, "identity", identity)
		return "", err
	}

	return token, nil
}

// HandleTokenRequest is the HTTP handler for token generation
func (ts *TokenService) HandleTokenRequest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	// Validate request
	if req.Room == "" || req.Identity == "" {
		http.Error(w, "room and identity are required", http.StatusBadRequest)
		return
	}

	// Generate token
	token, err := ts.GenerateToken(req.Room, req.Identity, req.Metadata)
	if err != nil {
		logger.Errorw("failed to generate token", err)
		http.Error(w, "failed to generate token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	resp := TokenResponse{
		Token: token,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
	logger.Infow("generated token", "room", req.Room, "identity", req.Identity)
}
