package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// APIError is a Discord REST error response.
type APIError struct {
	Status  int
	Code    int                    `json:"code"`
	Message string                 `json:"message"`
	Errors  map[string]interface{} `json:"errors,omitempty"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("discord API error %d (code %d): %s", e.Status, e.Code, e.Message)
}

func parseAPIError(status int, body []byte) error {
	var e APIError
	if err := json.Unmarshal(body, &e); err != nil {
		return &APIError{Status: status, Message: http.StatusText(status)}
	}
	e.Status = status
	return &e
}

// RateLimitedError is returned when retries are exhausted.
// Scope mirrors the X-RateLimit-Scope header ("user", "global" or
// "shared"); shared-scope 429s do not count toward Cloudflare bans.
type RateLimitedError struct {
	RetryAfter float64
	Global     bool
	Scope      string
}

func (e *RateLimitedError) Error() string {
	return fmt.Sprintf("rate limited: retry after %.2fs (global=%v scope=%s)", e.RetryAfter, e.Global, e.Scope)
}
