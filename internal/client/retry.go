package client

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/http"
	"time"
)

const (
	// MaxRetries is the number of retries of a failed request.
	MaxRetries = 2
	// BaseBackoff is the wait before the first retry. Each next wait is twice as long.
	BaseBackoff = time.Second
	// MaxJitter is the upper bound of the random time added to each wait.
	MaxJitter = 250 * time.Millisecond
)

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

func backoff(retry int) time.Duration {
	return BaseBackoff<<retry + rand.N(MaxJitter)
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
