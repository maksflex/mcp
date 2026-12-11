package client_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/maksflex/mcp/internal/client"
)

const repoID = "6f1c2f0e-3b1d-4c55-9a52-0d1f3f6f8a10"

func ptrBool(b bool) *bool { return &b }

func newKeyedClient(keys []string, steps ...step) (*client.Client, *scriptedDoer) {
	clock := &fakeClock{now: time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)}
	doer := &scriptedDoer{steps: steps, clock: clock}
	next := 0
	c := client.New(client.Options{
		BaseURL: "https://api.test", Token: fakeToken, UserAgent: "maksflex-mcp/test",
		Doer: doer, Sleep: (&recorder{clock: clock}).sleep, Now: clock.Now,
		NewKey: func() string { next++; return keys[next-1] },
	})
	return c, doer
}

// Covers: RS-10
func TestClient_ListRepositoriesBuildsTheQuery(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{}`})
	filter := client.RepositoryFilter{Search: "a b&c", Tracked: ptrBool(false), Cursor: repoID}
	if _, err := c.ListRepositories(context.Background(), "acme", filter); err != nil {
		t.Fatal(err)
	}
	req := doer.reqs[0]
	if req.Method != http.MethodGet || req.URL.EscapedPath() != "/api/orgs/acme/repositories" {
		t.Errorf("request = %s %s", req.Method, req.URL.EscapedPath())
	}
	q := req.URL.Query()
	if q.Get("q") != "a b&c" || q.Get("tracked") != "false" || q.Get("after") != repoID {
		t.Errorf("query = %v", q)
	}
	if _, err := c.ListRepositories(context.Background(), "acme", client.RepositoryFilter{}); err != nil {
		t.Fatal(err)
	}
	if got := doer.reqs[1].URL.RawQuery; got != "" {
		t.Errorf("empty filter gave the query %q", got)
	}
}

// Covers: RS-10, RS-11
func TestClient_RepositoryCallsCheckInputsBeforeAnyRequest(t *testing.T) {
	long := strings.Repeat("a", client.MaxSearchLength+1)
	calls := map[string]func(*client.Client) error{
		"bad slug list": func(c *client.Client) error {
			_, err := c.ListRepositories(context.Background(), "A", client.RepositoryFilter{})
			return err
		},
		"long search": func(c *client.Client) error {
			_, err := c.ListRepositories(context.Background(), "acme", client.RepositoryFilter{Search: long})
			return err
		},
		"bad cursor": func(c *client.Client) error {
			_, err := c.ListRepositories(context.Background(), "acme", client.RepositoryFilter{Cursor: "../x"})
			return err
		},
		"bad slug change": func(c *client.Client) error {
			_, err := c.ChangeRepository(context.Background(), "a/b", repoID, client.RepositoryChange{Tracked: ptrBool(true)})
			return err
		},
		"bad id": func(c *client.Client) error {
			_, err := c.ChangeRepository(context.Background(), "acme", "../1", client.RepositoryChange{Tracked: ptrBool(true)})
			return err
		},
		"empty change": func(c *client.Client) error {
			_, err := c.ChangeRepository(context.Background(), "acme", repoID, client.RepositoryChange{})
			return err
		},
	}
	for name, run := range calls {
		c, doer, _ := newTestClient(step{status: 200, body: `{}`})
		if err := run(c); err == nil || len(doer.reqs) != 0 {
			t.Errorf("%s: err = %v, requests = %d, want an error and no request", name, err, len(doer.reqs))
		}
	}
}

// Covers: RS-11
func TestClient_ChangeRepositorySendsPatchWithBody(t *testing.T) {
	c, doer := newKeyedClient([]string{"key-1"}, step{status: 200, body: `{"id":"x"}`})
	body, err := c.ChangeRepository(context.Background(), "acme", repoID, client.RepositoryChange{Shadow: ptrBool(false)})
	if err != nil || string(body) != `{"id":"x"}` {
		t.Fatalf("body = %q, err = %v", body, err)
	}
	req := doer.reqs[0]
	sent, _ := io.ReadAll(req.Body)
	if req.Method != http.MethodPatch || req.URL.EscapedPath() != "/api/orgs/acme/repositories/"+repoID {
		t.Errorf("request = %s %s", req.Method, req.URL.EscapedPath())
	}
	if string(sent) != `{"shadow":false}` || req.Header.Get("Content-Type") != "application/json" {
		t.Errorf("body = %s, content type = %q", sent, req.Header.Get("Content-Type"))
	}
	if req.Header.Get("Authorization") != "Bearer "+fakeToken || req.Header.Get("Origin") != "" {
		t.Error("want the bearer token and no Origin header")
	}
}

// Covers: NFR-BASE-2, RS-11
func TestClient_ChangeRepositoryReusesOneKeyOnRetry(t *testing.T) {
	c, doer := newKeyedClient([]string{"key-1", "key-2"},
		step{status: 503}, step{err: io.ErrUnexpectedEOF}, step{status: 200, body: `{}`})
	change := client.RepositoryChange{Tracked: ptrBool(true)}
	if _, err := c.ChangeRepository(context.Background(), "acme", repoID, change); err != nil {
		t.Fatal(err)
	}
	if len(doer.reqs) != 3 {
		t.Fatalf("attempts = %d, want 3", len(doer.reqs))
	}
	for i, req := range doer.reqs {
		if got := req.Header.Get(client.HeaderIdempotencyKey); got != "key-1" {
			t.Errorf("attempt %d: key = %q, want key-1", i, got)
		}
		sent, _ := io.ReadAll(req.Body)
		if string(sent) != `{"tracked":true}` {
			t.Errorf("attempt %d: body = %q", i, sent)
		}
	}
	if _, err := c.ChangeRepository(context.Background(), "acme", repoID, change); err != nil {
		t.Fatal(err)
	}
	if got := doer.reqs[3].Header.Get(client.HeaderIdempotencyKey); got != "key-2" {
		t.Errorf("second call key = %q, want key-2", got)
	}
}

// Covers: NFR-BASE-2
func TestClient_DefaultKeyIsValidAndUnique(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{}`})
	change := client.RepositoryChange{Tracked: ptrBool(true)}
	for range 2 {
		if _, err := c.ChangeRepository(context.Background(), "acme", repoID, change); err != nil {
			t.Fatal(err)
		}
	}
	first, second := doer.reqs[0].Header.Get(client.HeaderIdempotencyKey), doer.reqs[1].Header.Get(client.HeaderIdempotencyKey)
	if first == second || len(first) < 16 || len(first) > 255 {
		t.Errorf("keys = %q and %q, want two different keys of 16 to 255 characters", first, second)
	}
	for _, r := range first {
		if r < 0x21 || r > 0x7e {
			t.Errorf("key %q has a character that is not visible ASCII", first)
		}
	}
}

// Covers: RS-11
func TestClient_ChangeRepositoryDoesNotRetryConflicts(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 409, body: `{"error":"tracked_limit_reached","message":"The limit is reached."}`})
	_, err := c.ChangeRepository(context.Background(), "acme", repoID, client.RepositoryChange{Tracked: ptrBool(true)})
	if err == nil || !strings.HasPrefix(err.Error(), "tracked_limit_reached: ") || len(doer.reqs) != 1 {
		t.Errorf("err = %v, attempts = %d", err, len(doer.reqs))
	}
}

// Covers: AGENT-13
func TestClient_GetHasNoIdempotencyKey(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{}`})
	if _, err := c.ListRepositories(context.Background(), "acme", client.RepositoryFilter{}); err != nil {
		t.Fatal(err)
	}
	if got := doer.reqs[0].Header.Get(client.HeaderIdempotencyKey); got != "" {
		t.Errorf("a read has the key %q", got)
	}
}
