package tools

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func getChangeGraphHandler(reader Reader) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args getPullRequestArgs
		if err := decodeArgs(req.Params.Arguments, &args); err != nil {
			return errorResult(err), nil
		}
		slug := strings.TrimSpace(args.Organization)
		if slug == "" {
			return errorResult(errInvalidInput), nil
		}
		return toResult(reader.GetChangeGraph(ctx, slug, strings.TrimSpace(args.PullRequest)))
	}
}
