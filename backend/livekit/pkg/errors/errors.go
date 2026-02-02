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

package errors

import (
	"errors"
	"fmt"
)

// ErrorCode represents the type of error that occurred
type ErrorCode int

const (
	// Client errors (4xx)
	ErrInvalidInput ErrorCode = 400
	ErrNotFound     ErrorCode = 404
	ErrConflict     ErrorCode = 409
	ErrRateLimited  ErrorCode = 429

	// Server errors (5xx)
	ErrInternal               ErrorCode = 500
	ErrUnavailable            ErrorCode = 503
	ErrMaxConnectionsExceeded ErrorCode = 507

	// Custom error codes
	ErrAuthenticationFailed ErrorCode = 4001
	ErrAuthorizationFailed  ErrorCode = 4002
	ErrRoomLocked           ErrorCode = 4003
	ErrParticipantLocked    ErrorCode = 4004
	ErrStorageError         ErrorCode = 5001
	ErrCircuitBreakerOpen   ErrorCode = 5002
)

// ErrorWithCode wraps errors with a specific error code
type ErrorWithCode struct {
	Code    ErrorCode
	Message string
	Err     error
}

// Error implements the error interface
func (e *ErrorWithCode) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap returns the wrapped error
func (e *ErrorWithCode) Unwrap() error {
	return e.Err
}

// NewError creates a new ErrorWithCode
func NewError(code ErrorCode, message string) *ErrorWithCode {
	return &ErrorWithCode{
		Code:    code,
		Message: message,
	}
}

// NewErrorWithCause wraps an existing error with code information
func NewErrorWithCause(code ErrorCode, message string, err error) *ErrorWithCode {
	return &ErrorWithCode{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// GetErrorCode extracts the error code from an error
func GetErrorCode(err error) ErrorCode {
	var ewc *ErrorWithCode
	if errors.As(err, &ewc) {
		return ewc.Code
	}
	return ErrInternal
}

// IsRetryable checks if an error is retryable
func IsRetryable(err error) bool {
	code := GetErrorCode(err)
	switch code {
	case ErrRateLimited, ErrUnavailable, ErrInternal:
		return true
	default:
		return false
	}
}

// IsFatal checks if an error should terminate operations
func IsFatal(err error) bool {
	code := GetErrorCode(err)
	switch code {
	case ErrAuthenticationFailed, ErrAuthorizationFailed:
		return true
	default:
		return false
	}
}
