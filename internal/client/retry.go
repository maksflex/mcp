package client

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

const (
	// MaxRetries is the number of retries of a failed request.
	MaxRetries = 2
	// BaseBackoff is the wait before the first retry. Each next wait is twice as long.
	BaseBackoff = time.Second
	// MaxJitter is the upper bound of the random time added to each wait.
	MaxJitter = 250 * time.Millisecond
	// MaxRetryAfter is the longest Retry-After value that the client waits for. A larger value ends the retries.
	MaxRetryAfter = 10 * time.Second
)

const (
	maxRetryAfterSeconds = 86400
	maxRetryAfterDigits  = 5
)

// ParseRetryAfter reads a Retry-After value of whole seconds from 0 to 86400.
// Any other value, for example a date, is not valid.
func ParseRetryAfter(value string) (time.Duration, bool) {
	if value == "" || len(value) > maxRetryAfterDigits {
		return 0, false
	}
	for _, char := range value {
		if char < '0' || char > '9' {
			return 0, false
		}
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds > maxRetryAfterSeconds {
		return 0, false
	}
	return time.Duration(seconds) * time.Second, true
}

func retryableStatus(status int) bool {
	switch status {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return true
	}
	return false
}

func retryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return retryableStatus(apiErr.Status)
	}
	return !errors.Is(err, errBodyTooLarge)
}

func retryAfterOf(err error) (time.Duration, bool) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		return 0, false
	}
	return ParseRetryAfter(apiErr.RetryAfter)
}

func retryWait(retry int, err error) (time.Duration, bool) {
	if retry >= MaxRetries || !retryable(err) {
		return 0, false
	}
	wait := BaseBackoff << retry
	if after, ok := retryAfterOf(err); ok {
		if after > MaxRetryAfter {
			return 0, false
		}
		wait = max(wait, after)
	}
	return wait + rand.N(MaxJitter), true
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
