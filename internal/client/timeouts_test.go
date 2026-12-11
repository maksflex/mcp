package client_test

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/maksflex/mcp/internal/client"
)

const timeoutText = "request_timeout: the API did not answer in time. Call the tool again."

func getPR(c *client.Client) ([]byte, error) {
	return c.GetPullRequest(context.Background(), "acme", pullRequestID)
}

// Covers: AGENT-20
func TestGetPullRequest_SlowAnswerWithinTheCodeReadTimeout(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{"ok":true}`, took: 50 * time.Second})
	body, err := getPR(c)
	if err != nil || string(body) != `{"ok":true}` {
		t.Fatalf("body = %q, err = %v", body, err)
	}
	assertAttemptLimit(t, doer.reqs[0], client.CodeReadTimeout)
}

func assertAttemptLimit(t *testing.T, req interface{ Context() context.Context }, want time.Duration) {
	t.Helper()
	deadline, ok := req.Context().Deadline()
	left := time.Until(deadline)
	if !ok || left > want || left < want-time.Second {
		t.Errorf("time limit of the attempt = %v, want about %v", left, want)
	}
}

// Covers: AGENT-20
func TestGetPullRequest_TimeoutIsNotRetried(t *testing.T) {
	c, doer, rec := newTestClient(step{err: context.DeadlineExceeded, took: client.CodeReadTimeout})
	_, err := getPR(c)
	if err == nil || err.Error() != timeoutText {
		t.Errorf("err = %v, want %q", err, timeoutText)
	}
	if len(doer.reqs) != 1 || len(rec.waits) != 0 {
		t.Errorf("attempts = %d, waits = %v, want 1 attempt and no wait", len(doer.reqs), rec.waits)
	}
}

type dialTimeout struct{}

func (dialTimeout) Error() string   { return "dial tcp: i/o timeout" }
func (dialTimeout) Timeout() bool   { return true }
func (dialTimeout) Temporary() bool { return true }

// Covers: AGENT-20
func TestGetPullRequest_OtherTimeoutsAreNotRetried(t *testing.T) {
	cases := map[string]step{
		"net timeout":       {err: &net.OpError{Op: "dial", Net: "tcp", Err: dialTimeout{}}},
		"body read timeout": {status: 200, body: `{"ok":`, bodyErr: context.DeadlineExceeded},
	}
	for name, s := range cases {
		c, doer, rec := newTestClient(s)
		_, err := getPR(c)
		if err == nil || err.Error() != timeoutText || len(doer.reqs) != 1 || len(rec.waits) != 0 {
			t.Errorf("%s: err = %v, attempts = %d, waits = %v, want %q after 1 attempt", name, err, len(doer.reqs), rec.waits, timeoutText)
		}
	}
}

// Covers: AGENT-20, NFR-AVAIL-5
func TestGetPullRequest_RetriesANetworkError(t *testing.T) {
	c, doer, rec := newTestClient(step{err: errors.New("connection refused")}, step{status: 200, body: `{}`})
	if _, err := getPR(c); err != nil {
		t.Fatal(err)
	}
	if len(doer.reqs) != 2 {
		t.Errorf("attempts = %d, want 2", len(doer.reqs))
	}
	assertWaits(t, rec.waits, time.Second)
}

// Covers: AGENT-20, NFR-AVAIL-5
func TestListPullRequests_RetriesATimeout(t *testing.T) {
	c, doer, rec := newTestClient(step{err: context.DeadlineExceeded, took: client.RequestTimeout}, step{status: 200, body: `{}`})
	if _, err := c.ListPullRequests(context.Background(), "acme", client.PullRequestFilter{}); err != nil {
		t.Fatal(err)
	}
	if len(doer.reqs) != 2 {
		t.Errorf("attempts = %d, want 2", len(doer.reqs))
	}
	assertWaits(t, rec.waits, time.Second)
	assertAttemptLimit(t, doer.reqs[0], client.RequestTimeout)
}

// Covers: AGENT-21
func TestClient_NoWaitThatEndsAfterTheCallLimit(t *testing.T) {
	slowBusy := busy("5")
	slowBusy.took = 55 * time.Second
	c, doer, rec := newTestClient(slowBusy)
	_, err := getPR(c)
	want := "busy: The server is busy. Try again. Retry after 5 seconds."
	if err == nil || err.Error() != want {
		t.Errorf("err = %v, want %q", err, want)
	}
	if len(doer.reqs) != 2 {
		t.Errorf("attempts = %d, want 2", len(doer.reqs))
	}
	assertWaits(t, rec.waits, 5*time.Second)
	spent := rec.clock.now.Sub(time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC))
	if spent < 115*time.Second || spent >= client.CallTimeLimit {
		t.Errorf("call time = %v, want about 115s and less than the call limit", spent)
	}
}

// Covers: AGENT-21
func TestClient_AttemptGetsTheRestOfTheCallTime(t *testing.T) {
	slowBusy := busy("10")
	slowBusy.took = 55 * time.Second
	c, doer, _ := newTestClient(slowBusy, step{status: 200, body: `{}`})
	if _, err := getPR(c); err != nil {
		t.Fatal(err)
	}
	assertAttemptLimit(t, doer.reqs[1], client.CallTimeLimit-55*time.Second-client.MaxRetryAfter)
}

// Covers: AGENT-19, AGENT-20, AGENT-21
func TestClient_LimitValues(t *testing.T) {
	limits := map[string][2]time.Duration{
		"MaxRetryAfter":   {client.MaxRetryAfter, 10 * time.Second},
		"CodeReadTimeout": {client.CodeReadTimeout, 60 * time.Second},
		"CallTimeLimit":   {client.CallTimeLimit, 120 * time.Second},
		"RequestTimeout":  {client.RequestTimeout, 10 * time.Second},
	}
	for name, limit := range limits {
		if limit[0] != limit[1] {
			t.Errorf("%s = %v, want %v", name, limit[0], limit[1])
		}
	}
}

// Covers: AGENT-19, AGENT-20, AGENT-21
func TestClient_ErrorTexts(t *testing.T) {
	apiBusy := `{"error":"busy","message":"The server is busy. Try again."}`
	cases := map[string]struct {
		step step
		want string
	}{
		"valid Retry-After":  {busy("5"), "busy: The server is busy. Try again. Retry after 5 seconds."},
		"no Retry-After":     {step{status: 503, body: apiBusy}, "busy: The server is busy. Try again."},
		"bad Retry-After":    {busy("5.5"), "busy: The server is busy. Try again."},
		"code read timeout":  {step{err: context.DeadlineExceeded}, timeoutText},
		"other network fail": {step{err: errors.New("connection reset")}, "request_failed: the API did not answer in time or the network failed"},
	}
	for name, tc := range cases {
		c, _, _ := newTestClient(tc.step)
		_, err := getPR(c)
		if err == nil || err.Error() != tc.want {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
	}
}
