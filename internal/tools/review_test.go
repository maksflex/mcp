package tools_test

import (
	"strings"
	"testing"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/tools"
)

const (
	checksBody = `{"state":"ok","items":[{"name":"build","kind":"check_run","state":"passed","conclusion":"success",` +
		`"url":"https://github.com/acme/app/runs/1","started_at":null,"completed_at":null}],` +
		`"counts":{"passed":1},"truncated":false,"synced_at":"2026-12-13T10:00:00Z"}`
	threadsBody = `{"state":"ok",  "threads":[{"id":"PRRT_1","side":"head","line":null,"comments":[]}],` +
		`"reviews":[],"truncated":false,"synced_at":"2026-12-13T10:00:00Z"}`
)

var reviewTools = []struct {
	name string
	op   string
	body string
	desc string
}{
	{tools.NameGetPullRequestChecks, "GetPullRequestChecks", checksBody,
		"Get the CI results of the head commit of one pull request. " +
			"The result has the check runs and the commit statuses, with their state and their GitHub link. " +
			"When state is permission_missing, an owner of the GitHub account must accept the new permissions of the MaksFlex app. " +
			"The token must have the scope pull-requests:read."},
	{tools.NameListReviewThreads, "ListReviewThreads", threadsBody,
		"Get the GitHub review threads and the submitted reviews of one pull request. " +
			"Each thread has its file, its line, its side and its comments. " +
			"The result has no pending review. " +
			"The token must have the scope pull-requests:read."},
}

// Covers: GHREV-20
func TestTools_ChecksAndThreadsDescriptions(t *testing.T) {
	for _, tc := range reviewTools {
		tool := findTool(t, tc.name)
		if tool.Description != tc.desc {
			t.Errorf("%s: description = %q, want %q", tc.name, tool.Description, tc.desc)
		}
		if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
			t.Errorf("%s: readOnlyHint is not true", tc.name)
		}
	}
}

// Covers: GHREV-20
func TestTools_ChecksReturnsTheBody(t *testing.T) {
	assertReviewBody(t, reviewTools[0])
}

// Covers: GHREV-20
func TestTools_ThreadsReturnsTheBody(t *testing.T) {
	assertReviewBody(t, reviewTools[1])
}

func assertReviewBody(t *testing.T, tc struct{ name, op, body, desc string }) {
	t.Helper()
	reader := &fakeReader{body: []byte(tc.body)}
	res := call(t, connect(t, reader), tc.name, getArgs())
	if res.IsError || textOf(t, res) != tc.body {
		t.Fatalf("text = %q, error = %v", textOf(t, res), res.IsError)
	}
	if !jsonEqual(t, marshal(t, res.StructuredContent), tc.body) {
		t.Errorf("structured content = %v", res.StructuredContent)
	}
	if reader.op != tc.op || reader.slug != "acme" || reader.repoID != pullRequestID {
		t.Errorf("call = %s(%q, %q)", reader.op, reader.slug, reader.repoID)
	}
}

// Covers: GHREV-20
func TestTools_ChecksAndThreadsAPIErrorBecomesAToolError(t *testing.T) {
	apiErr := &client.APIError{Status: 404, Code: "pull_request_not_found", Message: "The pull request does not exist."}
	for _, tc := range reviewTools {
		res := call(t, connect(t, &fakeReader{err: apiErr}), tc.name, getArgs())
		text := textOf(t, res)
		if !res.IsError || !strings.Contains(text, "pull_request_not_found") {
			t.Errorf("%s: text = %q, error = %v, want a tool error", tc.name, text, res.IsError)
		}
	}
}

// Covers: GHREV-20
func TestTools_ChecksAndThreadsCheckInputsBeforeTheCall(t *testing.T) {
	for _, tc := range reviewTools {
		for _, args := range []map[string]any{nil, {"organization": " "}, {"organization": "acme", "x": "1"}} {
			reader := &fakeReader{body: []byte(`{}`)}
			res := call(t, connect(t, reader), tc.name, args)
			if !res.IsError || !strings.Contains(textOf(t, res), "invalid_input") || reader.op != "" {
				t.Errorf("%s %v: want an invalid_input tool error and no call", tc.name, args)
			}
		}
	}
}
