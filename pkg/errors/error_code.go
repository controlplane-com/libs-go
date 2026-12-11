package errors

import (
	"errors"
	"net/http"
)

type ErrorCode interface {
	error
	Code() int
}

type errorCode struct {
	error
	ErrorCode    int    `json:"code,omitempty"`
	ErrorReason  string `json:"reason,omitempty"`
	ErrorMessage string `json:"error"`
}

func (e *errorCode) Error() string {
	return e.error.Error()
}

func (e *errorCode) Code() int {
	return e.ErrorCode
}

func (e *errorCode) Reason() string {
	return e.ErrorReason
}

func NewErrorCode(message string, code int) ErrorCode {
	return NewErrorCodeWithReason(message, code, "")
}

// NewErrorCodeWithReason sets a stable reason for clients to match on; empty takes the one of the status.
func NewErrorCodeWithReason(message string, code int, reason string) ErrorCode {
	if reason == "" {
		reason = statusReason(code)
	}
	return &errorCode{
		error:        errors.New(message),
		ErrorMessage: message,
		ErrorCode:    code,
		ErrorReason:  reason,
	}
}

var statusReasons = map[int]string{
	http.StatusBadRequest:          string(ErrKindValidation),
	http.StatusUnauthorized:        string(ErrKindUnauthorized),
	http.StatusForbidden:           string(ErrKindForbidden),
	http.StatusNotFound:            string(ErrKindNotFound),
	http.StatusConflict:            string(ErrKindConflict),
	http.StatusTooManyRequests:     string(ErrKindRateLimited),
	http.StatusInternalServerError: string(ErrKindInternal),
	http.StatusServiceUnavailable:  string(ErrKindUnavailable),
}

func statusReason(code int) string {
	if reason, ok := statusReasons[code]; ok {
		return reason
	}
	if code >= http.StatusInternalServerError {
		return string(ErrKindInternal)
	}
	return string(ErrKindValidation)
}
