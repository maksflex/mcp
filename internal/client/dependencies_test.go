package client_test

import (
	"context"
	"net/http"
	"testing"
)

// Covers: DEP-17
func TestClient_GetDependencyUpdatesCallsItsPath(t *testing.T) {
	c, doer, _ := newTestClient(step{status: 200, body: `{"state":"none"}`})
	body, err := c.GetDependencyUpdates(context.Background(), "acme", pullRequestID)
	if err != nil || string(body) != `{"state":"none"}` {
		t.Fatalf("body = %q, err = %v", body, err)
	}
	req := doer.reqs[0]
	want := "/api/orgs/acme/pull-requests/" + pullRequestID + "/dependencies"
	if req.Method != http.MethodGet || req.URL.EscapedPath() != want || req.URL.RawQuery != "" {
		t.Errorf("request = %s %s", req.Method, req.URL)
	}
}

// Covers: DEP-17
func TestClient_GetDependencyUpdatesChecksInputsBeforeAnyRequest(t *testing.T) {
	cases := map[string][2]string{
		"bad slug": {"../x", pullRequestID},
		"bad id":   {"acme", "1/../2"},
	}
	for label, in := range cases {
		c, doer, _ := newTestClient(step{status: 200, body: `{}`})
		if _, err := c.GetDependencyUpdates(context.Background(), in[0], in[1]); err == nil || len(doer.reqs) != 0 {
			t.Errorf("%s: err = %v, requests = %d, want an error and no request", label, err, len(doer.reqs))
		}
	}
}
