package errors

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"testing"
)

func TestToHTTPStatus(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{
			name:     "nil error",
			err:      nil,
			expected: http.StatusOK,
		},
		{
			name:     "validation error",
			err:      Validation("invalid"),
			expected: http.StatusBadRequest,
		},
		{
			name:     "not found error",
			err:      NotFound("user", "123"),
			expected: http.StatusNotFound,
		},
		{
			name:     "conflict error",
			err:      Conflict("duplicate"),
			expected: http.StatusConflict,
		},
		{
			name:     "unauthorized error",
			err:      Unauthorized("invalid token"),
			expected: http.StatusUnauthorized,
		},
		{
			name:     "forbidden error",
			err:      Forbidden("access denied"),
			expected: http.StatusForbidden,
		},
		{
			name:     "internal error",
			err:      Internal("failed", nil),
			expected: http.StatusInternalServerError,
		},
		{
			name:     "unavailable error",
			err:      Unavailable("down"),
			expected: http.StatusServiceUnavailable,
		},
		{
			name:     "rate limited error",
			err:      RateLimited("slow down"),
			expected: http.StatusTooManyRequests,
		},
		{
			name:     "legacy ErrorCode",
			err:      NewErrorCode("custom", http.StatusTeapot),
			expected: http.StatusTeapot,
		},
		{
			name:     "unknown error type",
			err:      errors.New("something went wrong"),
			expected: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToHTTPStatus(tt.err)
			if result != tt.expected {
				t.Errorf("ToHTTPStatus() = %d, expected %d", result, tt.expected)
			}
		})
	}
}

func TestToErrorCode(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		expectedCode int
		expectedMsg  string
	}{
		{
			name:         "domain error",
			err:          Validation("invalid input"),
			expectedCode: http.StatusBadRequest,
			expectedMsg:  "invalid input",
		},
		{
			name:         "legacy ErrorCode passthrough",
			err:          NewErrorCode("legacy error", http.StatusConflict),
			expectedCode: http.StatusConflict,
			expectedMsg:  "legacy error",
		},
		{
			name:         "regular error",
			err:          errors.New("unknown error"),
			expectedCode: http.StatusInternalServerError,
			expectedMsg:  "unknown error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ToErrorCode(tt.err)
			if result.Code() != tt.expectedCode {
				t.Errorf("ToErrorCode().Code() = %d, expected %d", result.Code(), tt.expectedCode)
			}
			if result.Error() != tt.expectedMsg {
				t.Errorf("ToErrorCode().Error() = %s, expected %s", result.Error(), tt.expectedMsg)
			}
		})
	}
}

func TestToErrorCodeNil(t *testing.T) {
	result := ToErrorCode(nil)
	if result != nil {
		t.Errorf("ToErrorCode(nil) should return nil, got %v", result)
	}
}

func TestToErrorCodeReason(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected string
	}{
		{name: "domain error with a reason", err: Validation("bad code").WithReason("code_incorrect"), expected: `{"code":400,"reason":"code_incorrect","error":"bad code"}`},
		{name: "domain error takes its kind", err: RateLimited("slow down"), expected: `{"code":429,"reason":"rate_limited","error":"slow down"}`},
		{name: "legacy error code takes its status", err: NewErrorCode("nope", http.StatusForbidden), expected: `{"code":403,"reason":"forbidden","error":"nope"}`},
		{name: "legacy error code with a reason", err: NewErrorCodeWithReason("nope", http.StatusForbidden, "target_account_not_paying"), expected: `{"code":403,"reason":"target_account_not_paying","error":"nope"}`},
		{name: "wrapped domain error keeps its status and reason", err: fmt.Errorf("move: %w", Forbidden("no").WithReason("target_account_not_paying")), expected: `{"code":403,"reason":"target_account_not_paying","error":"move: no"}`},
		{name: "unmapped status", err: NewErrorCode("bad gateway", http.StatusBadGateway), expected: `{"code":502,"reason":"internal","error":"bad gateway"}`},
		{name: "plain error", err: errors.New("boom"), expected: `{"code":500,"reason":"internal","error":"boom"}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := json.Marshal(ToErrorCode(tt.err))
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != tt.expected {
				t.Errorf("got %s, want %s", body, tt.expected)
			}
		})
	}
}
