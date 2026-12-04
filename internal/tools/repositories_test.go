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

const (
	repositoryID     = "6f1c2f0e-3b1d-4c55-9a52-0d1f3f6f8a10"
	repositoriesBody = `{"repositories":[{"id":"` + repositoryID + `",  "full_name":"acme/api","tracked":true}],"next":null,"total":1,"plan":"free","tracked_count":1,"tracked_limit":5}`
	repositoryBody   = `{"id":"` + repositoryID + `",  "full_name":"acme/api","tracked":false,"shadow":true}`
)

func ptr(b bool) *bool { return &b }

func setArgs(extra map[string]any) map[string]any {
	args := map[string]any{"organization": "acme", "repository": repositoryID}
	for k, v := range extra {
		args[k] = v
	}
	return args
}

func findTool(t *testing.T, name string) *mcp.Tool {
	t.Helper()
	list, err := connect(t, &fakeReader{}).ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(list.Tools, func(tool *mcp.Tool) bool { return tool.Name == name })
	if i < 0 {
		t.Fatalf("the server has no tool %s", name)
	}
	return list.Tools[i]
}

// Covers: RS-10, RS-11
func TestTools_RepositoryToolsReturnAPIBodyUnchanged(t *testing.T) {
	cases := []struct {
		tool string
		args map[string]any
		body string
	}{
		{tools.NameListRepositories, map[string]any{"organization": "acme"}, repositoriesBody},
		{tools.NameSetRepositoryTracking, setArgs(map[string]any{"tracked": false}), repositoryBody},
	}
	for _, tc := range cases {
		t.Run(tc.tool, func(t *testing.T) {
			res := call(t, connect(t, &fakeReader{body: []byte(tc.body)}), tc.tool, tc.args)
			if res.IsError {
				t.Fatalf("unexpected tool error: %s", textOf(t, res))
			}
			if got := textOf(t, res); got != tc.body {
				t.Errorf("text = %q, want %q", got, tc.body)
			}
			if !jsonEqual(t, marshal(t, res.StructuredContent), tc.body) {
				t.Errorf("structured content = %v, want %s", res.StructuredContent, tc.body)
			}
		})
	}
}

// Covers: RS-10
func TestTools_ListRepositoriesPassesFilterAndCursor(t *testing.T) {
	reader := &fakeReader{body: []byte(`{}`)}
	args := map[string]any{"organization": "acme", "search": "api", "tracked": false, "cursor": repositoryID}
	call(t, connect(t, reader), tools.NameListRepositories, args)
	want := client.RepositoryFilter{Search: "api", Tracked: ptr(false), Cursor: repositoryID}
	if reader.op != "ListRepositories" || reader.slug != "acme" {
		t.Errorf("call = %s(%q)", reader.op, reader.slug)
	}
	if reader.filter.Search != want.Search || reader.filter.Cursor != want.Cursor ||
		reader.filter.Tracked == nil || *reader.filter.Tracked {
		t.Errorf("filter = %+v, want %+v", reader.filter, want)
	}
}

// Covers: RS-11
func TestTools_SetRepositoryTrackingPassesTheChange(t *testing.T) {
	reader := &fakeReader{body: []byte(`{}`)}
	call(t, connect(t, reader), tools.NameSetRepositoryTracking, setArgs(map[string]any{"shadow": true}))
	if reader.op != "ChangeRepository" || reader.slug != "acme" || reader.repoID != repositoryID {
		t.Errorf("call = %s(%q, %q)", reader.op, reader.slug, reader.repoID)
	}
	if reader.change.Tracked != nil || reader.change.Shadow == nil || !*reader.change.Shadow {
		t.Errorf("change = %+v, want only shadow true", reader.change)
	}
}

// Covers: RS-10, RS-11
func TestTools_RepositoryToolsMapAPIErrorsToToolErrors(t *testing.T) {
	apiErr := &client.APIError{Status: 403, Code: "missing_scope", Message: "The token needs the scope repositories:write."}
	argsOf := map[string]map[string]any{
		tools.NameListRepositories:      {"organization": "acme"},
		tools.NameSetRepositoryTracking: setArgs(map[string]any{"tracked": true}),
	}
	for tool, args := range argsOf {
		res := call(t, connect(t, &fakeReader{err: apiErr}), tool, args)
		text := textOf(t, res)
		if !res.IsError || !strings.Contains(text, "missing_scope") || !strings.Contains(text, apiErr.Message) {
			t.Errorf("%s: text = %q, want a tool error with the code and the message", tool, text)
		}
	}
}

// Covers: RS-11
func TestTools_SetRepositoryTrackingMapsConflicts(t *testing.T) {
	cases := map[string]string{
		"tracked_limit_reached": "Stop the tracking of another repository",
		"repository_removed":    "left the GitHub installation",
	}
	for code, want := range cases {
		apiErr := &client.APIError{Status: 409, Code: code, Message: "Raw API text."}
		res := call(t, connect(t, &fakeReader{err: apiErr}), tools.NameSetRepositoryTracking, setArgs(map[string]any{"tracked": true}))
		text := textOf(t, res)
		if !res.IsError || !strings.HasPrefix(text, code+": ") || !strings.Contains(text, want) {
			t.Errorf("code %s: text = %q, want a clear tool error", code, text)
		}
	}
}

// Covers: RS-10, RS-11
func TestTools_RepositoryToolsCheckInputsBeforeTheCall(t *testing.T) {
	bad := []struct {
		tool string
		args map[string]any
	}{
		{tools.NameListRepositories, nil},
		{tools.NameListRepositories, map[string]any{"organization": " "}},
		{tools.NameListRepositories, map[string]any{"organization": "acme", "tracked": "yes"}},
		{tools.NameListRepositories, map[string]any{"organization": "acme", "extra": 1}},
		{tools.NameSetRepositoryTracking, nil},
		{tools.NameSetRepositoryTracking, map[string]any{"organization": "", "repository": repositoryID, "tracked": true}},
		{tools.NameSetRepositoryTracking, setArgs(map[string]any{"tracked": "true"})},
		{tools.NameSetRepositoryTracking, setArgs(map[string]any{"tracked": true, "extra": 1})},
	}
	for _, tc := range bad {
		reader := &fakeReader{body: []byte(`{}`)}
		res := call(t, connect(t, reader), tc.tool, tc.args)
		if !res.IsError || !strings.Contains(textOf(t, res), "invalid_input") || reader.op != "" {
			t.Errorf("%s %v: want an invalid_input tool error and no call", tc.tool, tc.args)
		}
	}
}

// Covers: RS-10, RS-11, AGENT-15
func TestTools_RepositoryToolDescriptionsAndHints(t *testing.T) {
	list := findTool(t, tools.NameListRepositories)
	if !strings.HasSuffix(list.Description, "The token must have the scope repositories:read.") {
		t.Errorf("list_repositories description = %q", list.Description)
	}
	if list.Annotations == nil || !list.Annotations.ReadOnlyHint {
		t.Error("list_repositories has no readOnlyHint")
	}
	set := findTool(t, tools.NameSetRepositoryTracking)
	if !strings.HasSuffix(set.Description, "The token must have the scope repositories:write.") {
		t.Errorf("set_repository_tracking description = %q", set.Description)
	}
	if set.Annotations == nil || set.Annotations.ReadOnlyHint {
		t.Error("set_repository_tracking must not be read only")
	}
}

// Covers: RS-11
func TestTools_SchemasHaveNoTopLevelCombinators(t *testing.T) {
	for _, tool := range tools.Definitions() {
		var schema map[string]any
		if err := json.Unmarshal([]byte(marshal(t, tool.InputSchema)), &schema); err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"anyOf", "oneOf", "allOf", "not"} {
			if _, ok := schema[key]; ok {
				t.Errorf("tool %s: the input schema has %s at the top level", tool.Name, key)
			}
		}
	}
}
