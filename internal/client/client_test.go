package client_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/maksflex/mcp/internal/client"
)

const fakeToken = "mfx_at_AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

type step struct {
	status  int
	body    string
	header  map[string]string
	err     error
	bodyErr error
	took    time.Duration
}

type fakeClock struct{ now time.Time }

func (f *fakeClock) Now() time.Time { return f.now }

type scriptedDoer struct {
	steps []step
	reqs  []*http.Request
	clock *fakeClock
}

func (d *scriptedDoer) Do(req *http.Request) (*http.Response, error) {
	d.reqs = append(d.reqs, req)
	s := d.steps[min(len(d.reqs), len(d.steps))-1]
	d.clock.now = d.clock.now.Add(s.took)
	if s.err != nil {
		return nil, s.err
	}
	resp := &http.Response{
		StatusCode: s.status,
		Header:     http.Header{},
		Body:       io.NopCloser(strings.NewReader(s.body)),
	}
	if s.bodyErr != nil {
		resp.Body = io.NopCloser(io.MultiReader(strings.NewReader(s.body), iotest.ErrReader(s.bodyErr)))
	}
	for k, v := range s.header {
		resp.Header.Set(k, v)
	}
	return resp, nil
}

type recorder struct {
	waits []time.Duration
	clock *fakeClock
}

func (r *recorder) sleep(_ context.Context, d time.Duration) error {
	r.waits = append(r.waits, d)
	r.clock.now = r.clock.now.Add(d)
	return nil
}

func newTestClient(steps ...step) (*client.Client, *scriptedDoer, *recorder) {
	clock := &fakeClock{now: time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)}
	doer := &scriptedDoer{steps: steps, clock: clock}
	rec := &recorder{clock: clock}
	c := client.New(client.Options{
		BaseURL: "https://api.test", Token: fakeToken, UserAgent: "maksflex-mcp/test",
		Doer: doer, Sleep: rec.sleep, Now: clock.Now,
	})
	return c, doer, rec
}

// Covers: AGENT-14, AGENT-18, NFR-AVAIL-5
func TestClient_RetriesReadsTwice(t *testing.T) {
	reads := map[string]func(*client.Client) ([]byte, error){
		"ListOrgs":        func(c *client.Client) ([]byte, error) { return c.ListOrgs(context.Background()) },
		"ListConnections": func(c *client.Client) ([]byte, error) { return c.ListConnections(context.Background(), "acme") },
	}
	for name, read := range reads {
		t.Run(name, func(t *testing.T) { assertRetriesTwice(t, read) })
	}
}

func assertRetriesTwice(t *testing.T, read func(*client.Client) ([]byte, error)) {
	t.Helper()
	c, doer, rec := newTestClient(step{status: 503}, step{status: 502}, step{status: 200, body: `{"ok":true}`})
	body, err := read(c)
	if err != nil || string(body) != `{"ok":true}` {
		t.Fatalf("body = %q, err = %v", body, err)
	}
	if len(doer.reqs) != 1+client.MaxRetries {
		t.Errorf("attempts = %d, want %d", len(doer.reqs), 1+client.MaxRetries)
	}
	for i, base := range []time.Duration{time.Second, 2 * time.Second} {
		if got := rec.waits[i]; got < base || got >= base+client.MaxJitter {
			t.Errorf("wait %d = %v, want %v plus jitter below %v", i, got, base, client.MaxJitter)
		}
	}
}

// Covers: NFR-AVAIL-5
func TestClient_GivesUpAfterTwoRetries(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 504, body: `{"error":"upstream","message":"Try later."}`})
	_, err := c.ListOrgs(context.Background())
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "upstream" {
		t.Fatalf("err = %v, want the API error", err)
	}
	if len(doer.reqs) != 3 {
		t.Errorf("attempts = %d, want 3", len(doer.reqs))
	}
}

// Covers: NFR-AVAIL-5
func TestClient_RetriesNetworkErrors(t *testing.T) {
	c, doer, _ := newTestClient(step{err: errors.New("connection reset")}, step{status: 200, body: `{}`})
	if _, err := c.ListOrgs(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(doer.reqs) != 2 {
		t.Errorf("attempts = %d, want 2", len(doer.reqs))
	}
}

// Covers: NFR-AVAIL-5
func TestClient_DoesNotRetryOtherStatuses(t *testing.T) {
	for _, status := range []int{401, 403, 404, 429, 500} {
		c, doer, _ := newTestClient(step{status: status, body: `{"error":"x","message":"y"}`})
		if _, err := c.OpenOrg(context.Background(), "acme"); err == nil {
			t.Fatalf("status %d: want an error", status)
		}
		if len(doer.reqs) != 1 {
			t.Errorf("status %d: attempts = %d, want 1", status, len(doer.reqs))
		}
	}
}

// Covers: NFR-AVAIL-5
func TestClient_StopsWhenTheContextEnds(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c, doer, _ := newTestClient(step{err: context.Canceled})
	if _, err := c.ListOrgs(ctx); err == nil {
		t.Fatal("want an error")
	}
	if len(doer.reqs) != 1 {
		t.Errorf("attempts = %d, want 1", len(doer.reqs))
	}
}

// Covers: AGENT-14, AGENT-18
func TestClient_SendsTokenAndBuildsPath(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{}`})
	if _, err := c.ListMembers(context.Background(), "acme-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListConnections(context.Background(), "acme-1"); err != nil {
		t.Fatal(err)
	}
	if got := doer.reqs[1].URL.EscapedPath(); got != "/api/orgs/acme-1/connections" {
		t.Errorf("connections path = %q", got)
	}
	req := doer.reqs[0]
	if got := req.URL.EscapedPath(); got != "/api/orgs/acme-1/members" {
		t.Errorf("path = %q", got)
	}
	if req.Header.Get("Authorization") != "Bearer "+fakeToken {
		t.Error("the request has no bearer token")
	}
	if req.Header.Get("User-Agent") != "maksflex-mcp/test" {
		t.Errorf("user agent = %q", req.Header.Get("User-Agent"))
	}
	if _, ok := req.Context().Deadline(); !ok {
		t.Error("the request has no timeout")
	}
}

// Covers: AGENT-14
func TestClient_ErrorShowsRetryAfterAndHandlesPlainBodies(t *testing.T) {
	c, _, _ := newTestClient(step{status: 429, body: `{"error":"rate_limited","message":"Slow down."}`, header: map[string]string{"Retry-After": "7"}})
	_, err := c.ListOrgs(context.Background())
	if err == nil || err.Error() != "rate_limited: Slow down. Retry after 7 seconds." {
		t.Errorf("err = %v", err)
	}
	c, _, _ = newTestClient(step{status: 500, body: "<html>"})
	if _, err = c.ListOrgs(context.Background()); err == nil || err.Error() != "http_500: internal server error" {
		t.Errorf("err = %v", err)
	}
}

// Covers: AGENT-14, AGENT-18
func TestClient_RejectsBadSlugBeforeAnyRequest(t *testing.T) {
	bad := []string{"", ".", "..", "a/b", "%2e%2e", "ab", "A-corp", "a b c", "a\nb", "acme\x00", "a.b.c", strings.Repeat("a", 40)}
	for _, slug := range bad {
		c, doer, _ := newTestClient(step{status: 200, body: `{}`})
		_, err1 := c.OpenOrg(context.Background(), slug)
		_, err2 := c.ListMembers(context.Background(), slug)
		_, err3 := c.ListConnections(context.Background(), slug)
		if err1 == nil || err2 == nil || err3 == nil || len(doer.reqs) != 0 {
			t.Errorf("slug %q: want errors and no request, got %v %v %v %d", slug, err1, err2, err3, len(doer.reqs))
		}
	}
	for _, slug := range []string{"acme", "acme-1", "a-b", "123", strings.Repeat("a", 39)} {
		if !client.ValidSlug(slug) {
			t.Errorf("slug %q: want valid", slug)
		}
	}
}
