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

package security

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"regexp"
	"time"

	"github.com/livekit/protocol/logger"
)

// SecurityConfig holds production security settings
type SecurityConfig struct {
	// TLS/SSL
	TLSEnabled    bool
	TLSCertPath   string
	TLSKeyPath    string
	MinTLSVersion string // Default: "1.2"
	CipherSuites  []string

	// Authentication
	RequireAuth        bool
	TokenExpiration    time.Duration
	RefreshTokenExpiry time.Duration
	MaxTokenLifetime   time.Duration

	// Rate Limiting
	RateLimitEnabled  bool
	RequestsPerSecond int
	BurstSize         int

	// CORS
	CORSEnabled      bool
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	AllowCredentials bool
	MaxAge           int

	// Security Headers
	AddSecurityHeaders bool
	StrictTransportSec bool
	ContentSecurityPol string
	FrameOptions       string // DENY, SAMEORIGIN, ALLOW-FROM

	// Logging and Auditing
	AuditLoggingEnabled bool
	LogSensitiveData    bool

	// Password Policy
	MinPasswordLength   int
	RequireUppercase    bool
	RequireNumeric      bool
	RequireSpecialChars bool
	PasswordExpireDays  int

	// Session Management
	SessionTimeout     time.Duration
	MaxSessionsPerUser int
	SecureCookies      bool

	// DDoS Protection
	DDoSProtectionEnabled bool
	MaxConnectionsPerIP   int
	ConnectionTimeout     time.Duration
}

// NewProductionSecurityConfig returns a production-ready security configuration
func NewProductionSecurityConfig() *SecurityConfig {
	return &SecurityConfig{
		// TLS
		TLSEnabled:    true,
		MinTLSVersion: "1.2",
		CipherSuites: []string{
			"TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384",
			"TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256",
			"TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384",
			"TLS_ECDHE_ECDSA_WITH_AES_128_GCM_SHA256",
		},

		// Authentication
		RequireAuth:        true,
		TokenExpiration:    24 * time.Hour,
		RefreshTokenExpiry: 7 * 24 * time.Hour,
		MaxTokenLifetime:   30 * 24 * time.Hour,

		// Rate Limiting
		RateLimitEnabled:  true,
		RequestsPerSecond: 1000,
		BurstSize:         2000,

		// CORS
		CORSEnabled:      true,
		AllowedOrigins:   []string{},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           3600,

		// Security Headers
		AddSecurityHeaders: true,
		StrictTransportSec: true,
		ContentSecurityPol: "default-src 'self'; script-src 'self' 'unsafe-inline'; connect-src *",
		FrameOptions:       "SAMEORIGIN",

		// Logging and Auditing
		AuditLoggingEnabled: true,
		LogSensitiveData:    false,

		// Password Policy
		MinPasswordLength:   12,
		RequireUppercase:    true,
		RequireNumeric:      true,
		RequireSpecialChars: true,
		PasswordExpireDays:  90,

		// Session Management
		SessionTimeout:     30 * time.Minute,
		MaxSessionsPerUser: 5,
		SecureCookies:      true,

		// DDoS Protection
		DDoSProtectionEnabled: true,
		MaxConnectionsPerIP:   100,
		ConnectionTimeout:     5 * time.Minute,
	}
}

// Validator validates security configuration
type Validator struct{}

// NewValidator creates a new security validator
func NewValidator() *Validator {
	return &Validator{}
}

// ValidatePassword validates a password against security policy
func (v *Validator) ValidatePassword(password string, policy *SecurityConfig) error {
	if len(password) < policy.MinPasswordLength {
		return fmt.Errorf("password must be at least %d characters long", policy.MinPasswordLength)
	}

	if policy.RequireUppercase && !regexp.MustCompile(`[A-Z]`).MatchString(password) {
		return fmt.Errorf("password must contain at least one uppercase letter")
	}

	if policy.RequireNumeric && !regexp.MustCompile(`[0-9]`).MatchString(password) {
		return fmt.Errorf("password must contain at least one number")
	}

	if policy.RequireSpecialChars && !regexp.MustCompile(`[!@#$%^&*()_+\-=\[\]{};':"\\|,.<>\/?]`).MatchString(password) {
		return fmt.Errorf("password must contain at least one special character")
	}

	return nil
}

// GenerateSecureToken generates a cryptographically secure token
func (v *Validator) GenerateSecureToken(length int) (string, error) {
	token := make([]byte, length)
	if _, err := rand.Read(token); err != nil {
		logger.Errorw("failed to generate token", err)
		return "", err
	}
	return base64.URLEncoding.EncodeToString(token), nil
}

// IsValidOrigin checks if an origin is allowed
func IsValidOrigin(origin string, allowedOrigins []string) bool {
	if len(allowedOrigins) == 0 {
		return true // No restrictions
	}

	for _, allowed := range allowedOrigins {
		if allowed == "*" {
			return true
		}
		if allowed == origin {
			return true
		}
	}

	return false
}

// GetSecurityHeaders returns recommended security headers
func GetSecurityHeaders(cfg *SecurityConfig) map[string]string {
	headers := make(map[string]string)

	if cfg.AddSecurityHeaders {
		if cfg.StrictTransportSec {
			headers["Strict-Transport-Security"] = "max-age=31536000; includeSubDomains"
		}
		headers["X-Content-Type-Options"] = "nosniff"
		headers["X-Frame-Options"] = cfg.FrameOptions
		headers["X-XSS-Protection"] = "1; mode=block"
		headers["Content-Security-Policy"] = cfg.ContentSecurityPol
		headers["Referrer-Policy"] = "strict-origin-when-cross-origin"
		headers["Permissions-Policy"] = "camera=(), microphone=(), payment=()"
	}

	return headers
}

// KeyRotationPolicy defines API key rotation settings
type KeyRotationPolicy struct {
	Enabled              bool
	RotationIntervalDays int
	MaxKeyAge            time.Duration
	NotifyBefore         time.Duration
	AutoRotate           bool
}

// CertificateRotationPolicy defines certificate rotation settings
type CertificateRotationPolicy struct {
	Enabled              bool
	RotationIntervalDays int
	RenewalThresholdDays int
	AutoRotate           bool
}

// AuditPolicy defines audit settings
type AuditPolicy struct {
	Enabled              bool
	LogAuthEvents        bool
	LogDataModification  bool
	LogAccessEvents      bool
	LogConfigChanges     bool
	LogAPIAccessRequests bool
	RetentionDays        int
	Encryption           bool
}

// NewDefaultAuditPolicy returns default audit policy
func NewDefaultAuditPolicy() *AuditPolicy {
	return &AuditPolicy{
		Enabled:              true,
		LogAuthEvents:        true,
		LogDataModification:  true,
		LogAccessEvents:      true,
		LogConfigChanges:     true,
		LogAPIAccessRequests: true,
		RetentionDays:        90,
		Encryption:           true,
	}
}
