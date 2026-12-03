package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

// APIError is an error answer of the API.
type APIError struct {
	Status     int
	Code       string
	Message    string
	RetryAfter string
}

// Error returns the API code and message.
func (e *APIError) Error() string {
	text := e.Code + ": " + e.Message
	if e.RetryAfter != "" {
		text += " Retry after " + e.RetryAfter + " seconds."
	}
	return text
}

func newAPIError(resp *http.Response, body []byte) *APIError {
	apiErr := &APIError{
		Status:     resp.StatusCode,
		Code:       fmt.Sprintf("http_%d", resp.StatusCode),
		Message:    strings.ToLower(http.StatusText(resp.StatusCode)),
		RetryAfter: resp.Header.Get("Retry-After"),
	}
	var parsed struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(body, &parsed) != nil || parsed.Error == "" {
		return apiErr
	}
	apiErr.Code = parsed.Error
	apiErr.Message = parsed.Message
	return apiErr
}
