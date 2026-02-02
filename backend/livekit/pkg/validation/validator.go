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

package validation

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/livekit/livekit-server/pkg/errors"
)

// Validator provides input validation utilities
type Validator struct {
	roomNameRegex   *regexp.Regexp
	identityRegex   *regexp.Regexp
	metadataMaxSize int
	roomNameMaxLen  int
	identityMaxLen  int
}

// NewValidator creates a new validator with default rules
func NewValidator() *Validator {
	return &Validator{
		roomNameRegex:   regexp.MustCompile(`^[a-zA-Z0-9_\-]+$`),
		identityRegex:   regexp.MustCompile(`^[a-zA-Z0-9_\-\.@]+$`),
		metadataMaxSize: 10000, // 10KB
		roomNameMaxLen:  256,
		identityMaxLen:  256,
	}
}

// ValidateRoomName validates room name format
func (v *Validator) ValidateRoomName(name string) error {
	if name == "" {
		return errors.NewError(errors.ErrInvalidInput, "room name is required")
	}

	if len(name) > v.roomNameMaxLen {
		return errors.NewErrorWithCause(
			errors.ErrInvalidInput,
			fmt.Sprintf("room name exceeds maximum length of %d", v.roomNameMaxLen),
			nil,
		)
	}

	if !v.roomNameRegex.MatchString(name) {
		return errors.NewError(errors.ErrInvalidInput,
			"room name contains invalid characters (only alphanumeric, dash, underscore allowed)")
	}

	return nil
}

// ValidateIdentity validates participant identity format
func (v *Validator) ValidateIdentity(identity string) error {
	if identity == "" {
		return errors.NewError(errors.ErrInvalidInput, "identity is required")
	}

	if len(identity) > v.identityMaxLen {
		return errors.NewErrorWithCause(
			errors.ErrInvalidInput,
			fmt.Sprintf("identity exceeds maximum length of %d", v.identityMaxLen),
			nil,
		)
	}

	if !v.identityRegex.MatchString(identity) {
		return errors.NewError(errors.ErrInvalidInput,
			"identity contains invalid characters")
	}

	return nil
}

// ValidateMetadata validates metadata size and content
func (v *Validator) ValidateMetadata(metadata string) error {
	if len(metadata) > v.metadataMaxSize {
		return errors.NewErrorWithCause(
			errors.ErrInvalidInput,
			fmt.Sprintf("metadata exceeds maximum size of %d bytes", v.metadataMaxSize),
			nil,
		)
	}

	// Basic check for null bytes
	if strings.Contains(metadata, "\x00") {
		return errors.NewError(errors.ErrInvalidInput, "metadata contains null bytes")
	}

	return nil
}

// ValidateNumParticipants validates participant count limits
func (v *Validator) ValidateNumParticipants(current, maxAllowed int) error {
	if current >= maxAllowed {
		return errors.NewError(errors.ErrMaxConnectionsExceeded,
			fmt.Sprintf("room at maximum capacity (%d/%d)", current, maxAllowed))
	}

	return nil
}

// ValidateBitrate validates bitrate values
func (v *Validator) ValidateBitrate(bitrate uint32, maxAllowed uint32) error {
	if bitrate > maxAllowed {
		return errors.NewError(errors.ErrInvalidInput,
			fmt.Sprintf("bitrate %d exceeds maximum of %d", bitrate, maxAllowed))
	}

	return nil
}

// ValidateRoomDimensions validates video dimensions
func (v *Validator) ValidateRoomDimensions(width, height uint32) error {
	if width == 0 || height == 0 {
		return errors.NewError(errors.ErrInvalidInput, "width and height must be greater than 0")
	}

	if width > 7680 || height > 4320 { // 8K max
		return errors.NewError(errors.ErrInvalidInput, "dimensions exceed maximum of 7680x4320")
	}

	return nil
}

// ValidateEmptyField checks if a required field is empty
func (v *Validator) ValidateEmptyField(field, fieldName string) error {
	if strings.TrimSpace(field) == "" {
		return errors.NewError(errors.ErrInvalidInput, fmt.Sprintf("%s is required", fieldName))
	}
	return nil
}

// SanitizeString removes potentially dangerous characters
func (v *Validator) SanitizeString(input string) string {
	// Remove control characters
	sanitized := strings.Map(func(r rune) rune {
		if r < 32 && r != '\n' && r != '\r' && r != '\t' {
			return -1
		}
		return r
	}, input)

	return strings.TrimSpace(sanitized)
}
