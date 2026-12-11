package tools_test

import (
	"strings"
	"testing"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	pullRequestID    = "0b7a2c3e-5d41-4f6b-8c0e-2a9d1e7f4b33"
	pullRequestsBody = `{"pull_requests":[{"id":"` + pullRequestID + `",  "number":7,"title":"Fix the race"}],"next":null,"total":1}`
	pullRequestBody  = `{"id":"` + pullRequestID + `",  "number":7,"code":{"status":"available","files":[]}}`
)

const (
	wantListPullRequests = "Get the open pull requests of the tracked repositories of one organization by its slug. " +
		"The pull request with the newest change on GitHub comes first. " +
		"A page has 50 pull requests or fewer. " +
		"To get the next page, send the next value as the cursor. " +
		"The token must have the scope pull-requests:read."
	wantGetPullRequest = "Get one pull request by its id, with its files and its code changes. " +
		"A large pull request gives a large result. " +
		"When code.status is loading, MaksFlex reads the code from GitHub. " +
		"Call the tool again after 5 seconds. " +
		"The token must have the scope pull-requests:read."
)

func getArgs() map[string]any {
	return map[string]any{"organization": "acme", "pull_request": pullRequestID}
}

// Covers: PR-15
func TestListPullRequests_ReturnsTheAPIBody(t *testing.T) {
	reader := &fakeReader{body: []byte(pullRequestsBody)}
	args := map[string]any{"organization": "acme", "repository": repositoryID, "cursor": "abc"}
	res := call(t, connect(t, reader), tools.NameListPullRequests, args)
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", textOf(t, res))
	}
	if got := textOf(t, res); got != pullRequestsBody {
		t.Errorf("text = %q, want %q", got, pullRequestsBody)
	}
	if !jsonEqual(t, marshal(t, res.StructuredContent), pullRequestsBody) {
		t.Errorf("structured content = %v, want %s", res.StructuredContent, pullRequestsBody)
	}
	want := client.PullRequestFilter{Repository: repositoryID, Cursor: "abc"}
	if reader.op != "ListPullRequests" || reader.slug != "acme" || reader.prFilter != want {
		t.Errorf("call = %s(%q, %+v)", reader.op, reader.slug, reader.prFilter)
	}
}

// Covers: PR-15
func TestGetPullRequest_ReturnsTheAPIBody(t *testing.T) {
	reader := &fakeReader{body: []byte(pullRequestBody)}
	res := call(t, connect(t, reader), tools.NameGetPullRequest, getArgs())
	if res.IsError {
		t.Fatalf("unexpected tool error: %s", textOf(t, res))
	}
	if got := textOf(t, res); got != pullRequestBody {
		t.Errorf("text = %q, want %q", got, pullRequestBody)
	}
	if !jsonEqual(t, marshal(t, res.StructuredContent), pullRequestBody) {
		t.Errorf("structured content = %v, want %s", res.StructuredContent, pullRequestBody)
	}
	if reader.op != "GetPullRequest" || reader.slug != "acme" || reader.repoID != pullRequestID {
		t.Errorf("call = %s(%q, %q)", reader.op, reader.slug, reader.repoID)
	}
}

// Covers: PR-15
func TestGetPullRequest_APIErrorBecomesAToolError(t *testing.T) {
	apiErr := &client.APIError{Status: 503, Code: "busy", Message: "MaksFlex is busy.", RetryAfter: "5"}
	res := call(t, connect(t, &fakeReader{err: apiErr}), tools.NameGetPullRequest, getArgs())
	text := textOf(t, res)
	if !res.IsError || !strings.Contains(text, "busy") || !strings.Contains(text, "Retry after 5 seconds") {
		t.Errorf("text = %q, want a tool error with the code and the retry time", text)
	}
}

// Covers: PR-15
func TestListPullRequests_APIErrorBecomesAToolError(t *testing.T) {
	apiErr := &client.APIError{Status: 403, Code: "missing_scope", Message: "The token needs the scope pull-requests:read."}
	res := call(t, connect(t, &fakeReader{err: apiErr}), tools.NameListPullRequests, map[string]any{"organization": "acme"})
	text := textOf(t, res)
	if !res.IsError || !strings.Contains(text, "missing_scope") || !strings.Contains(text, apiErr.Message) {
		t.Errorf("text = %q, want a tool error with the code and the message", text)
	}
}

// Covers: PR-15
func TestTools_DescriptionsEqualTheDesign(t *testing.T) {
	list, get := findTool(t, tools.NameListPullRequests), findTool(t, tools.NameGetPullRequest)
	if list.Description != wantListPullRequests {
		t.Errorf("list_pull_requests description = %q", list.Description)
	}
	if get.Description != wantGetPullRequest {
		t.Errorf("get_pull_request description = %q", get.Description)
	}
	texts := descriptionTexts([]*mcp.Tool{list, get})
	inputs := map[string]string{
		"list_pull_requests.repository":   "The id of one repository from list_repositories. Optional. Without it, the tool gets the pull requests of all tracked repositories.",
		"list_pull_requests.cursor":       "The next value of the previous page. Optional.",
		"list_pull_requests.organization": tools.DescOrganizationInput,
		"get_pull_request.pull_request":   "The id of the pull request from list_pull_requests.",
	}
	for name, want := range inputs {
		if texts[name] != want {
			t.Errorf("%s = %q, want %q", name, texts[name], want)
		}
	}
	if len(texts) != 2+len(inputs)+1 {
		t.Errorf("the tools have %d texts, want %d: no input outside the design", len(texts), 2+len(inputs)+1)
	}
}

// Covers: PR-15, GRAPH-34
func TestTools_AreReadOnly(t *testing.T) {
	for _, name := range []string{tools.NameListPullRequests, tools.NameGetPullRequest, tools.NameGetChangeGraph} {
		tool := findTool(t, name)
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s has no readOnlyHint", name)
		}
	}
}

// Covers: PR-15
func TestTools_PullRequestToolsCheckInputsBeforeTheCall(t *testing.T) {
	bad := []struct {
		tool string
		args map[string]any
	}{
		{tools.NameListPullRequests, nil},
		{tools.NameListPullRequests, map[string]any{"organization": "acme", "code": "false"}},
		{tools.NameGetPullRequest, nil},
		{tools.NameGetPullRequest, map[string]any{"organization": "acme", "pull_request": pullRequestID, "code": "false"}},
	}
	for _, tc := range bad {
		reader := &fakeReader{body: []byte(`{}`)}
		res := call(t, connect(t, reader), tc.tool, tc.args)
		if !res.IsError || !strings.Contains(textOf(t, res), "invalid_input") || reader.op != "" {
			t.Errorf("%s %v: want an invalid_input tool error and no call", tc.tool, tc.args)
		}
	}
}
