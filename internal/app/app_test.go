package app_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Covers: AGENT-13
func TestConfig_NoTokenExits2(t *testing.T) {
	code, stderr := exitCode(t, nil)
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if strings.TrimSpace(stderr) != "Set MAKSFLEX_TOKEN to an agent token." {
		t.Errorf("stderr = %q", stderr)
	}
}

// Covers: AGENT-13
func TestConfig_HTTPURLExits2(t *testing.T) {
	code, stderr := exitCode(t, map[string]string{"MAKSFLEX_TOKEN": fakeToken, "MAKSFLEX_API_URL": "http://example.com"})
	if code != 2 {
		t.Errorf("exit code = %d, want 2", code)
	}
	if strings.Contains(stderr, fakeToken) {
		t.Error("stderr holds the token")
	}
}

// Covers: AGENT-13
func TestConfig_LocalhostIsAllowed(t *testing.T) {
	r := start(t, map[string]string{"MAKSFLEX_TOKEN": fakeToken, "MAKSFLEX_API_URL": "http://localhost:8080"})
	list, err := r.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	slices.Sort(names)
	want := "get_change_graph,get_dependency_updates,get_organization,get_pull_request,get_pull_request_checks,list_connections,list_members,list_organizations,list_pull_requests,list_repositories,list_review_threads,set_repository_tracking"
	if got := strings.Join(names, ","); got != want {
		t.Errorf("tools = %s, want %s", got, want)
	}
}

func apiStub(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if req.Header.Get("Authorization") != "Bearer "+fakeToken {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"token_invalid","message":"The token is not valid."}`))
			return
		}
		_, _ = w.Write([]byte(`{"orgs":[{"slug":"acme","name":"Acme","kind":"team","role":"admin"}],"landing":"acme"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func callTools(t *testing.T, r *running, count int) []string {
	t.Helper()
	var texts []string
	calls := []*mcp.CallToolParams{
		{Name: "list_organizations"},
		{Name: "get_organization", Arguments: map[string]any{"organization": "acme"}},
		{Name: "list_members", Arguments: map[string]any{"organization": "acme"}},
		{Name: "list_connections", Arguments: map[string]any{"organization": "acme"}},
	}
	for _, params := range calls[:count] {
		res, err := r.session.CallTool(context.Background(), params)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range res.Content {
			texts = append(texts, c.(*mcp.TextContent).Text)
		}
	}
	return texts
}

// Covers: AGENT-15
func TestServer_TokenNotInOutput(t *testing.T) {
	srv := apiStub(t)
	dead := httptest.NewServer(http.NotFoundHandler())
	dead.Close()
	badToken := strings.Replace(fakeToken, "A", "B", 5)
	cases := map[string]struct {
		env   map[string]string
		calls int
	}{
		"valid token":   {map[string]string{"MAKSFLEX_TOKEN": fakeToken, "MAKSFLEX_API_URL": srv.URL}, 4},
		"invalid token": {map[string]string{"MAKSFLEX_TOKEN": badToken, "MAKSFLEX_API_URL": srv.URL}, 4},
		"no network":    {map[string]string{"MAKSFLEX_TOKEN": fakeToken, "MAKSFLEX_API_URL": dead.URL}, 1},
	}
	for name, tc := range cases {
		env := tc.env
		t.Run(name, func(t *testing.T) {
			r := start(t, env)
			texts := callTools(t, r, tc.calls)
			outputs := append(texts, r.stdout.String(), r.stderr.String())
			for _, out := range outputs {
				if strings.Contains(out, env["MAKSFLEX_TOKEN"]) {
					t.Errorf("output holds the token: %q", out)
				}
			}
		})
	}
}
