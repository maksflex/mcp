package client_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/maksflex/mcp/internal/client"
)

const busyBody = `{"error":"busy","message":"The server is busy. Try again."}`

func busy(retryAfter string) step {
	return step{status: 503, body: busyBody, header: map[string]string{"Retry-After": retryAfter}}
}

func assertWaits(t *testing.T, got []time.Duration, bases ...time.Duration) {
	t.Helper()
	if len(got) != len(bases) {
		t.Fatalf("waits = %v, want %d waits", got, len(bases))
	}
	for i, base := range bases {
		if got[i] < base || got[i] >= base+client.MaxJitter {
			t.Errorf("wait %d = %v, want %v plus jitter below %v", i, got[i], base, client.MaxJitter)
		}
	}
}

func listShort(c *client.Client) ([]byte, error) { return c.ListMembers(context.Background(), "acme") }

// Covers: AGENT-19
func TestClient_WaitsForRetryAfter(t *testing.T) {
	c, doer, rec := newTestClient(busy("5"), step{status: 200, body: `{"ok":true}`})
	body, err := c.GetPullRequest(context.Background(), "acme", pullRequestID)
	if err != nil || string(body) != `{"ok":true}` {
		t.Fatalf("body = %q, err = %v", body, err)
	}
	assertWaits(t, rec.waits, 5*time.Second)
	if len(doer.reqs) != 2 {
		t.Errorf("attempts = %d, want 2", len(doer.reqs))
	}
}

// Covers: AGENT-19
func TestClient_BusyThreeTimesKeepsTheWaitInTheError(t *testing.T) {
	c, doer, rec := newTestClient(busy("5"))
	_, err := c.ListPullRequests(context.Background(), "acme", client.PullRequestFilter{})
	want := "busy: The server is busy. Try again. Retry after 5 seconds."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if len(doer.reqs) != 3 {
		t.Errorf("attempts = %d, want 3", len(doer.reqs))
	}
	assertWaits(t, rec.waits, 5*time.Second, 5*time.Second)
}

// Covers: AGENT-19
func TestClient_BackoffLongerThanRetryAfter(t *testing.T) {
	c, _, rec := newTestClient(busy("1"), busy("1"), step{status: 200, body: `{}`})
	if _, err := listShort(c); err != nil {
		t.Fatal(err)
	}
	assertWaits(t, rec.waits, time.Second, 2*time.Second)
}

// Covers: AGENT-19
func TestClient_RetryAfterAtTheLimitRetries(t *testing.T) {
	c, _, rec := newTestClient(busy("10"), step{status: 200, body: `{}`})
	if _, err := listShort(c); err != nil {
		t.Fatal(err)
	}
	assertWaits(t, rec.waits, client.MaxRetryAfter)
}

// Covers: AGENT-19
func TestClient_RetryAfterOverTheLimitDoesNotRetry(t *testing.T) {
	c, doer, rec := newTestClient(busy("11"))
	_, err := listShort(c)
	want := "busy: The server is busy. Try again. Retry after 11 seconds."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if len(doer.reqs) != 1 || len(rec.waits) != 0 {
		t.Errorf("attempts = %d, waits = %v, want 1 attempt and no wait", len(doer.reqs), rec.waits)
	}
}

// Covers: AGENT-19
func TestClient_RetryAfterDateCountsAsNoHeader(t *testing.T) {
	date := step{status: 503, body: busyBody, header: map[string]string{"Retry-After": "Wed, 21 Oct 2026 07:28:00 GMT"}}
	c, doer, rec := newTestClient(date)
	_, err := listShort(c)
	want := "busy: The server is busy. Try again."
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || err.Error() != want || apiErr.RetryAfter != "" {
		t.Errorf("err = %v, want %q and no RetryAfter", err, want)
	}
	if len(doer.reqs) != 3 {
		t.Errorf("attempts = %d, want 3", len(doer.reqs))
	}
	assertWaits(t, rec.waits, time.Second, 2*time.Second)
}

// Covers: AGENT-19
func TestClient_DoesNotRetryRateLimit(t *testing.T) {
	limited := step{status: 429, body: `{"error":"rate_limited","message":"Slow down."}`, header: map[string]string{"Retry-After": "60"}}
	c, doer, _ := newTestClient(limited)
	_, err := listShort(c)
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || err.Error() != "rate_limited: Slow down. Retry after 60 seconds." {
		t.Errorf("err = %v", err)
	}
	if len(doer.reqs) != 1 {
		t.Errorf("attempts = %d, want 1", len(doer.reqs))
	}
}

// Covers: AGENT-19
func TestRetryAfter_ReadsOnlyWholeSeconds(t *testing.T) {
	valid := map[string]time.Duration{"0": 0, "5": 5 * time.Second, "86400": 86400 * time.Second}
	for value, want := range valid {
		if got, ok := client.ParseRetryAfter(value); !ok || got != want {
			t.Errorf("%q: got %v, %v, want %v", value, got, ok, want)
		}
	}
	for _, value := range []string{"", "-1", "86401", "5.5", "+5", " 5", "Wed, 21 Oct 2026 07:28:00 GMT"} {
		if got, ok := client.ParseRetryAfter(value); ok {
			t.Errorf("%q: got %v, want not valid", value, got)
		}
	}
}
