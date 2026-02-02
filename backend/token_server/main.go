package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/livekit/protocol/auth"
	"github.com/rs/cors"
)

type TokenRequest struct {
	Room     string `json:"room"`
	Identity string `json:"identity"`
	Metadata string `json:"metadata,omitempty"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

var (
	apiKey    string
	apiSecret string
)

func init() {
	apiKey = os.Getenv("LIVEKIT_API_KEY")
	if apiKey == "" {
		apiKey = "devkey"
	}

	apiSecret = os.Getenv("LIVEKIT_API_SECRET")
	if apiSecret == "" {
		apiSecret = "simple-secret-for-testing-1234567890"
	}

	if len(apiSecret) < 32 {
		log.Fatalf("API secret must be at least 32 characters long")
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "OK")
}

func handleToken(w http.ResponseWriter, r *http.Request) {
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

	// Create an access token
	at := auth.NewAccessToken(apiKey, apiSecret).
		SetIdentity(req.Identity).
		SetName(req.Identity).
		SetMetadata(req.Metadata)

	// Create video grant
	canPublish := true
	canSubscribe := true
	grant := &auth.VideoGrant{
		RoomJoin:     true,
		Room:         req.Room,
		CanPublish:   &canPublish,
		CanSubscribe: &canSubscribe,
	}
	at.AddGrant(grant)

	// Generate the token
	token, err := at.ToJWT()
	if err != nil {
		log.Printf("failed to generate token for room=%s identity=%s: %v", req.Room, req.Identity, err)
		http.Error(w, "failed to generate token: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Return response
	resp := TokenResponse{
		Token: token,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
	log.Printf("generated token: room=%s identity=%s", req.Room, req.Identity)
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/api/token", handleToken)

	// Configure CORS
	handler := cors.New(cors.Options{
		AllowOriginFunc: func(origin string) bool {
			return true
		},
		AllowedMethods: []string{"OPTIONS", "POST", "GET"},
		AllowedHeaders: []string{"*"},
		ExposedHeaders: []string{"*"},
		MaxAge:         86400,
	}).Handler(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Token service starting on port %s", port)
	log.Printf("API Key: %s", apiKey)

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
