package tools_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/tools"
)

const membersBody = `{"members":[{"name":"Ana",  "role":"owner","joined_at":"2026-01-02T03:04:05Z"}]}`

// Covers: AGENT-14
func TestTools_ReturnAPIBodyUnchanged(t *testing.T) {
	cases := []struct {
		tool string
		args map[string]any
		body string
	}{
		{tools.NameListOrganizations, nil, `{"orgs":[{"slug":"acme"}],  "landing":"acme"}`},
		{tools.NameGetOrganization, map[string]any{"organization": "acme"}, `{"slug":"acme","show_welcome":false}`},
		{tools.NameListMembers, map[string]any{"organization": "acme"}, membersBody},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			reader := &fakeReader{body: []byte(tc.body)}
			res := call(t, connect(t, reader), tc.tool, tc.args)
			if res.IsError {
				t.Fatalf("unexpected tool error: %s", textOf(t, res))
			}
			if got := textOf(t, res); got != tc.body {
				t.Errorf("text = %q, want %q", got, tc.body)
			}
			structured, err := json.Marshal(res.StructuredContent)
			if err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(t, string(structured), tc.body) {
				t.Errorf("structured content = %s, want %s", structured, tc.body)
			}
		})
	}
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func jsonEqual(t *testing.T, a, b string) bool {
	t.Helper()
	var left, right any
	if json.Unmarshal([]byte(a), &left) != nil || json.Unmarshal([]byte(b), &right) != nil {
		t.Fatal("invalid JSON")
	}
	l, _ := json.Marshal(left)
	r, _ := json.Marshal(right)
	return string(l) == string(r)
}

// Covers: AGENT-14
func TestTools_PassTheSlugToTheAPI(t *testing.T) {
	reader := &fakeReader{body: []byte(`{}`)}
	call(t, connect(t, reader), tools.NameListMembers, map[string]any{"organization": "acme"})
	if reader.slug != "acme" {
		t.Errorf("slug = %q, want acme", reader.slug)
	}
}

// Covers: AGENT-14
func TestTools_APIErrorBecomesToolError(t *testing.T) {
	apiErr := &client.APIError{Status: 403, Code: "missing_scope", Message: "The token needs the scope members:read."}
	res := call(t, connect(t, &fakeReader{err: apiErr}), tools.NameListMembers, map[string]any{"organization": "acme"})
	if !res.IsError {
		t.Fatal("isError = false, want true")
	}
	text := textOf(t, res)
	if !strings.Contains(text, "missing_scope") || !strings.Contains(text, apiErr.Message) {
		t.Errorf("text = %q, want the code and the message", text)
	}
}

// Covers: AGENT-14
func TestTools_BadInputBecomesToolError(t *testing.T) {
	session := connect(t, &fakeReader{body: []byte(`{}`)})
	for _, args := range []map[string]any{nil, {"organization": ""}, {"organization": "  "}} {
		res := call(t, session, tools.NameGetOrganization, args)
		if !res.IsError || !strings.Contains(textOf(t, res), "invalid_input") {
			t.Errorf("args %v: want an invalid_input tool error", args)
		}
	}
}

// Covers: AGENT-14
func TestTools_NonJSONBodyBecomesToolError(t *testing.T) {
	res := call(t, connect(t, &fakeReader{body: []byte("<html>")}), tools.NameListOrganizations, nil)
	if !res.IsError || !strings.Contains(textOf(t, res), "invalid_response") {
		t.Error("want an invalid_response tool error")
	}
}
