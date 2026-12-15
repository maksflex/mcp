package tools

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type getDependencyUpdatesArgs struct {
	Organization  string `json:"organization"`
	PullRequestID string `json:"pull_request_id"`
}

func dependencyUpdatesHandler(get func(ctx context.Context, slug, id string) ([]byte, error)) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args getDependencyUpdatesArgs
		if err := decodeArgs(req.Params.Arguments, &args); err != nil {
			return errorResult(err), nil
		}
		slug := strings.TrimSpace(args.Organization)
		if slug == "" {
			return errorResult(errInvalidInput), nil
		}
		return toResult(get(ctx, slug, strings.TrimSpace(args.PullRequestID)))
	}
}
