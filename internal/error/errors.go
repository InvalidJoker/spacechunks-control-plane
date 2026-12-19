package error

import (
	"fmt"
	"net/http"
)

type APIError struct {
	Type       string `json:"type"`
	Message    string `json:"message"`
	StatusCode int    `json:"-"`
}

func BadRequest(msg string) *APIError {
	return &APIError{
		Type:       "bad_request",
		Message:    msg,
		StatusCode: http.StatusBadRequest,
	}
}

func NotFound(msg string) *APIError {
	return &APIError{
		Type:       "not_found",
		Message:    msg,
		StatusCode: http.StatusNotFound,
	}
}

func Unimplemented(msg string) *APIError {
	return &APIError{
		Type:       "unimplemented",
		Message:    msg,
		StatusCode: http.StatusNotImplemented,
	}
}

func Conflict(msg string) *APIError {
	return &APIError{
		Type:       "conflict",
		Message:    msg,
		StatusCode: http.StatusConflict,
	}
}

func ResourceExhausted(msg string) *APIError {
	return &APIError{
		Type:       "resource_exhausted",
		Message:    msg,
		StatusCode: http.StatusConflict,
	}
}

func (e APIError) Error() string {
	return fmt.Sprintf("%s: %s", e.Type, e.Message)
}
