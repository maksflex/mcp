package client_test

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/maksflex/mcp/internal/client"
)

const pullRequestID = "0b7a2c3e-5d41-4f6b-8c0e-2a9d1e7f4b33"

// Covers: PR-15
func TestClient_ListPullRequestsBuildsTheQuery(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{}`}, step{status: 200, body: `{}`})
	filter := client.PullRequestFilter{Repository: repoID, Cursor: "a b&c"}
	if _, err := c.ListPullRequests(context.Background(), "acme", filter); err != nil {
		t.Fatal(err)
	}
	req := doer.reqs[0]
	if req.Method != http.MethodGet || req.URL.EscapedPath() != "/api/orgs/acme/pull-requests" {
		t.Errorf("request = %s %s", req.Method, req.URL.EscapedPath())
	}
	if q := req.URL.Query(); q.Get("repository") != repoID || q.Get("after") != "a b&c" {
		t.Errorf("query = %v", q)
	}
	if _, err := c.ListPullRequests(context.Background(), "acme", client.PullRequestFilter{}); err != nil {
		t.Fatal(err)
	}
	if got := doer.reqs[1].URL.RawQuery; got != "" {
		t.Errorf("empty filter gave the query %q", got)
	}
}

// Covers: PR-15
func TestClient_GetPullRequestSendsOnlyThePathAndNeverTheCodeFlag(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{}`})
	if _, err := c.GetPullRequest(context.Background(), "acme", pullRequestID); err != nil {
		t.Fatal(err)
	}
	req := doer.reqs[0]
	if req.URL.EscapedPath() != "/api/orgs/acme/pull-requests/"+pullRequestID || req.URL.RawQuery != "" {
		t.Errorf("request URL = %s", req.URL)
	}
}

// Covers: PR-15
func TestClient_PullRequestCallsCheckInputsBeforeAnyRequest(t *testing.T) {
	long := strings.Repeat("a", client.MaxPullRequestCursorLength+1)
	calls := map[string]func(*client.Client) error{
		"bad slug list": func(c *client.Client) error {
			_, err := c.ListPullRequests(context.Background(), "A", client.PullRequestFilter{})
			return err
		},
		"bad repository": func(c *client.Client) error {
			_, err := c.ListPullRequests(context.Background(), "acme", client.PullRequestFilter{Repository: "x"})
			return err
		},
		"long cursor": func(c *client.Client) error {
			_, err := c.ListPullRequests(context.Background(), "acme", client.PullRequestFilter{Cursor: long})
			return err
		},
		"bad slug get": func(c *client.Client) error {
			_, err := c.GetPullRequest(context.Background(), "../x", pullRequestID)
			return err
		},
		"bad id": func(c *client.Client) error {
			_, err := c.GetPullRequest(context.Background(), "acme", "1/../2")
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

// Covers: PR-15
func TestClient_GetPullRequestBusyKeepsTheRetryAfterTime(t *testing.T) {
	busy := step{status: 503, body: `{"error":"busy","message":"MaksFlex is busy."}`, header: map[string]string{"Retry-After": "5"}}
	c, doer, _ := newTestClient(busy)
	_, err := c.GetPullRequest(context.Background(), "acme", pullRequestID)
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.Code != "busy" || apiErr.RetryAfter != "5" {
		t.Fatalf("err = %v, want the code busy and the retry time 5", err)
	}
	if len(doer.reqs) != 1+client.MaxRetries {
		t.Errorf("requests = %d, want %d", len(doer.reqs), 1+client.MaxRetries)
	}
}

// Covers: PR-15
func TestClient_BodyLimitIs16MiB(t *testing.T) {
	if client.MaxBodyBytes != 16<<20 {
		t.Errorf("MaxBodyBytes = %d, want 16 MiB", client.MaxBodyBytes)
	}
}

// Covers: PR-15
func TestClient_LargePullRequestIsReadUpToTheLimit(t *testing.T) {
	text := func(n int) string { return `{"x":"` + strings.Repeat("a", n-8) + `"}` }
	c, _, _ := newTestClient(step{status: 200, body: text(client.MaxBodyBytes)})
	body, err := c.GetPullRequest(context.Background(), "acme", pullRequestID)
	if err != nil || len(body) != client.MaxBodyBytes {
		t.Fatalf("err = %v, length = %d, want the full body", err, len(body))
	}
	c, doer, _ := newTestClient(step{status: 200, body: text(client.MaxBodyBytes + 1)})
	_, err = c.GetPullRequest(context.Background(), "acme", pullRequestID)
	if err == nil || !strings.HasPrefix(err.Error(), "response_too_large:") || len(doer.reqs) != 1 {
		t.Errorf("err = %v, requests = %d, want response_too_large and no retry", err, len(doer.reqs))
	}
}
