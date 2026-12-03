package client_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/maksflex/mcp/internal/client"
)

// Covers: AGENT-13, AGENT-15
func TestClient_DoesNotFollowRedirects(t *testing.T) {
	var leaked atomic.Bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		leaked.Store(req.Header.Get("Authorization") != "")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(target.Close)
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, target.URL+req.URL.Path, http.StatusFound)
	}))
	t.Cleanup(api.Close)

	c := client.New(client.Options{BaseURL: api.URL, Token: fakeToken, UserAgent: "maksflex-mcp/test"})
	_, err := c.ListOrgs(context.Background())
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusFound {
		t.Fatalf("err = %v, want the API error of status 302", err)
	}
	if leaked.Load() {
		t.Error("the client followed the redirect and sent the token")
	}
}
