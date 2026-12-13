package tools_test

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"testing"

	"github.com/maksflex/mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const steLintScript = "../../tools/ste-lint/ste-lint.py"

// Covers: AGENT-15, AGENT-18, RS-10, RS-11
func TestTools_ReadOnlyHint(t *testing.T) {
	session := connect(t, &fakeReader{})
	list, err := session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) != 11 {
		t.Fatalf("server has %d tools, want 11", len(list.Tools))
	}
	for _, tool := range list.Tools {
		readOnly := tool.Annotations != nil && tool.Annotations.ReadOnlyHint
		if want := tool.Name != tools.NameSetRepositoryTracking; readOnly != want {
			t.Errorf("tool %s: readOnlyHint = %v, want %v", tool.Name, readOnly, want)
		}
	}
}

// Covers: AGENT-15, AGENT-18, PR-15, GRAPH-34
func TestTools_DescriptionsPassTheLint(t *testing.T) {
	python, err := exec.LookPath("python3")
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal("python3 is required in CI")
		}
		t.Skip("python3 is not installed")
	}
	for name, text := range descriptionTexts(tools.Definitions()) {
		t.Run(name, func(t *testing.T) {
			cmd := exec.Command(python, "-I", steLintScript, "--disable", "synonym-rotation")
			cmd.Stdin = bytes.NewBufferString(text)
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Errorf("ste-lint failed for %q: %v\n%s", text, err, out)
			}
		})
	}
}

func descriptionTexts(defs []*mcp.Tool) map[string]string {
	texts := map[string]string{}
	for _, def := range defs {
		texts[def.Name] = def.Description
		schema, _ := def.InputSchema.(map[string]any)
		props, _ := schema["properties"].(map[string]any)
		for input, prop := range props {
			if desc, ok := prop.(map[string]any)["description"].(string); ok {
				texts[def.Name+"."+input] = desc
			}
		}
	}
	return texts
}
