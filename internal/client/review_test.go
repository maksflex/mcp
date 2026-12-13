package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/maksflex/mcp/internal/client"
)

type reviewCall func(c *client.Client, slug, id string) ([]byte, error)

var reviewCalls = map[string]struct {
	call   reviewCall
	suffix string
}{
	"checks": {func(c *client.Client, slug, id string) ([]byte, error) {
		return c.GetPullRequestChecks(context.Background(), slug, id)
	}, "/checks"},
	"threads": {func(c *client.Client, slug, id string) ([]byte, error) {
		return c.ListReviewThreads(context.Background(), slug, id)
	}, "/review-threads"},
}

// Covers: GHREV-20
func TestClient_ChecksAndThreadsCallTheirPaths(t *testing.T) {
	for name, tc := range reviewCalls {
		c, doer, _ := newTestClient(step{status: 200, body: `{"state":"ok"}`})
		body, err := tc.call(c, "acme", pullRequestID)
		if err != nil || string(body) != `{"state":"ok"}` {
			t.Fatalf("%s: body = %q, err = %v", name, body, err)
		}
		req := doer.reqs[0]
		want := "/api/orgs/acme/pull-requests/" + pullRequestID + tc.suffix
		if req.Method != http.MethodGet || req.URL.EscapedPath() != want || req.URL.RawQuery != "" {
			t.Errorf("%s: request = %s %s", name, req.Method, req.URL)
		}
	}
}

// Covers: GHREV-20
func TestClient_ChecksAndThreadsCheckInputsBeforeAnyRequest(t *testing.T) {
	cases := map[string][2]string{
		"bad slug": {"../x", pullRequestID},
		"bad id":   {"acme", "1/../2"},
	}
	for name, tc := range reviewCalls {
		for label, in := range cases {
			c, doer, _ := newTestClient(step{status: 200, body: `{}`})
			if _, err := tc.call(c, in[0], in[1]); err == nil || len(doer.reqs) != 0 {
				t.Errorf("%s %s: err = %v, requests = %d, want an error and no request", name, label, err, len(doer.reqs))
			}
		}
	}
}
