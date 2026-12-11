package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/maksflex/mcp/internal/client"
)

// Covers: GRAPH-34
func TestClient_GetChangeGraphCallsTheGraphPathWithTheShortTimeLimit(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{"state":"building"}`})
	if _, err := c.GetChangeGraph(context.Background(), "acme", pullRequestID); err != nil {
		t.Fatal(err)
	}
	req := doer.reqs[0]
	if req.Method != http.MethodGet || req.URL.EscapedPath() != "/api/orgs/acme/pull-requests/"+pullRequestID+"/graph" || req.URL.RawQuery != "" {
		t.Errorf("request = %s %s", req.Method, req.URL)
	}
	assertAttemptLimit(t, req, client.RequestTimeout)
}

// Covers: GRAPH-34
func TestClient_GetChangeGraphChecksInputsBeforeAnyRequest(t *testing.T) {
	cases := map[string][2]string{
		"bad slug": {"../x", pullRequestID},
		"bad id":   {"acme", "1/../2"},
	}
	for name, in := range cases {
		c, doer, _ := newTestClient(step{status: 200, body: `{}`})
		if _, err := c.GetChangeGraph(context.Background(), in[0], in[1]); err == nil || len(doer.reqs) != 0 {
			t.Errorf("%s: err = %v, requests = %d, want an error and no request", name, err, len(doer.reqs))
		}
	}
}
