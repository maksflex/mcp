package tools_test

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const connectionsBody = `{"connections":[{"id":"c1",  "account_login":"acme-inc","account_type":"Organization","status":"active"}]}`

func connectionArgs() map[string]any { return map[string]any{"organization": "acme"} }

// Covers: AGENT-18
func TestTools_ListConnectionsReturnsAPIBodyUnchanged(t *testing.T) {
	reader := &fakeReader{body: []byte(connectionsBody)}
	res := call(t, connect(t, reader), tools.NameListConnections, connectionArgs())
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", textOf(t, res))
	}
	if got := textOf(t, res); got != connectionsBody {
		t.Errorf("text = %q, want %q", got, connectionsBody)
	}
	structured, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	if !jsonEqual(t, string(structured), connectionsBody) {
		t.Errorf("structured content = %s, want %s", structured, connectionsBody)
	}
	if reader.op != "ListConnections" || reader.slug != "acme" {
		t.Errorf("call = %s(%q), want ListConnections(\"acme\")", reader.op, reader.slug)
	}
}

// Covers: AGENT-18
func TestTools_ListConnectionsDescriptionAndHint(t *testing.T) {
	const want = "Get the GitHub connections of one organization by its slug. " +
		"The result shows the account name, the account type and the status of each connection. " +
		"The token must have the scope connections:read."
	list, err := connect(t, &fakeReader{}).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(list.Tools, func(tool *mcp.Tool) bool { return tool.Name == tools.NameListConnections })
	if i < 0 {
		t.Fatal("the server has no tool list_connections")
	}
	tool := list.Tools[i]
	if tool.Description != want {
		t.Errorf("description = %q, want %q", tool.Description, want)
	}
	if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
		t.Error("list_connections has no readOnlyHint")
	}
}

// Covers: AGENT-18
func TestTools_ListConnectionsAPIErrorBecomesToolError(t *testing.T) {
	apiErr := &client.APIError{Status: 403, Code: "missing_scope", Message: "The token needs the scope connections:read."}
	res := call(t, connect(t, &fakeReader{err: apiErr}), tools.NameListConnections, connectionArgs())
	if !res.IsError {
		t.Fatal("isError = false, want true")
	}
	text := textOf(t, res)
	if !strings.Contains(text, "missing_scope") || !strings.Contains(text, apiErr.Message) {
		t.Errorf("text = %q, want the code and the message", text)
	}
}

// Covers: AGENT-18
func TestTools_ListConnectionsNeedsSlug(t *testing.T) {
	reader := &fakeReader{body: []byte(`{}`)}
	session := connect(t, reader)
	for _, args := range []map[string]any{nil, {"organization": ""}, {"organization": "  "}} {
		res := call(t, session, tools.NameListConnections, args)
		if !res.IsError || !strings.Contains(textOf(t, res), "invalid_input") {
			t.Errorf("args %v: want an invalid_input tool error", args)
		}
	}
	if reader.slug != "" {
		t.Errorf("the reader got the slug %q, want no call", reader.slug)
	}
}
