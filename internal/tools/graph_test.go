package tools_test

import (
	"strings"
	"testing"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/tools"
)

const (
	graphBuildingBody = `{"state":"building"}`
	graphReadyBody    = `{"state":"ready","graph":{"schema_version":"1","forest":[{"id":"t1","children":[]}],` +
		`"headline":"The race is in Run.","findings":[{"type":"race","count":1}],"check_version":"3","labels_state":"off"}}`
)

func graphResult(t *testing.T, reader *fakeReader) (text string, isError bool) {
	t.Helper()
	res := call(t, connect(t, reader), tools.NameGetChangeGraph, getArgs())
	return textOf(t, res), res.IsError
}

// Covers: GRAPH-34
func TestGetChangeGraph_ReturnsTheAPIBody(t *testing.T) {
	reader := &fakeReader{body: []byte(graphReadyBody)}
	res := call(t, connect(t, reader), tools.NameGetChangeGraph, getArgs())
	if res.IsError || textOf(t, res) != graphReadyBody {
		t.Fatalf("text = %q, error = %v", textOf(t, res), res.IsError)
	}
	if !jsonEqual(t, marshal(t, res.StructuredContent), graphReadyBody) {
		t.Errorf("structured content = %v", res.StructuredContent)
	}
	if reader.op != "GetChangeGraph" || reader.slug != "acme" || reader.repoID != pullRequestID {
		t.Errorf("call = %s(%q, %q)", reader.op, reader.slug, reader.repoID)
	}
}

// Covers: GRAPH-34
func TestGetChangeGraph_BuildingIsNotAnError(t *testing.T) {
	text, isError := graphResult(t, &fakeReader{body: []byte(graphBuildingBody)})
	if isError || text != graphBuildingBody {
		t.Errorf("text = %q, error = %v, want the body and no tool error", text, isError)
	}
}

// Covers: GRAPH-34
func TestGetChangeGraph_APIErrorBecomesAToolError(t *testing.T) {
	apiErr := &client.APIError{Status: 404, Code: "pull_request_not_found", Message: "The pull request does not exist."}
	text, isError := graphResult(t, &fakeReader{err: apiErr})
	if !isError || !strings.Contains(text, "pull_request_not_found") || !strings.Contains(text, apiErr.Message) {
		t.Errorf("text = %q, error = %v, want a tool error with the code and the message", text, isError)
	}
}

// Covers: GRAPH-46, CHECK-18
func TestGetChangeGraph_KeepsForestFindingsAndCheckVersion(t *testing.T) {
	text, _ := graphResult(t, &fakeReader{body: []byte(graphReadyBody)})
	for _, part := range []string{`"forest"`, `"findings"`, `"check_version":"3"`, `"headline"`, `"labels_state":"off"`} {
		if !strings.Contains(text, part) {
			t.Errorf("result has no %s: %s", part, text)
		}
	}
}

// Covers: GRAPH-26
func TestGetChangeGraph_DescriptionNamesTheAIMark(t *testing.T) {
	desc := findTool(t, tools.NameGetChangeGraph).Description
	for _, part := range []string{"text from an AI", "call the tool again after 2 seconds", "pull-requests:read"} {
		if !strings.Contains(desc, part) {
			t.Errorf("description %q has no %q", desc, part)
		}
	}
}

// Covers: GRAPH-34
func TestGetChangeGraph_ChecksInputsBeforeTheCall(t *testing.T) {
	for _, args := range []map[string]any{nil, {"organization": " "}, {"organization": "acme", "x": "1"}} {
		reader := &fakeReader{body: []byte(`{}`)}
		res := call(t, connect(t, reader), tools.NameGetChangeGraph, args)
		if !res.IsError || !strings.Contains(textOf(t, res), "invalid_input") || reader.op != "" {
			t.Errorf("%v: want an invalid_input tool error and no call", args)
		}
	}
}
