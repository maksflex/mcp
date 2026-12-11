package tools

import (
	"context"
	"strings"

	"github.com/maksflex/mcp/internal/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listPullRequestsArgs struct {
	Organization string `json:"organization"`
	Repository   string `json:"repository"`
	Cursor       string `json:"cursor"`
}

type getPullRequestArgs struct {
	Organization string `json:"organization"`
	PullRequest  string `json:"pull_request"`
}

func listPullRequestsHandler(reader Reader) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args listPullRequestsArgs
		if err := decodeArgs(req.Params.Arguments, &args); err != nil {
			return errorResult(err), nil
		}
		slug := strings.TrimSpace(args.Organization)
		if slug == "" {
			return errorResult(errInvalidInput), nil
		}
		filter := client.PullRequestFilter{Repository: strings.TrimSpace(args.Repository), Cursor: args.Cursor}
		return toResult(reader.ListPullRequests(ctx, slug, filter))
	}
}

func pullRequestHandler(get func(ctx context.Context, slug, id string) ([]byte, error)) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args getPullRequestArgs
		if err := decodeArgs(req.Params.Arguments, &args); err != nil {
			return errorResult(err), nil
		}
		slug := strings.TrimSpace(args.Organization)
		if slug == "" {
			return errorResult(errInvalidInput), nil
		}
		return toResult(get(ctx, slug, strings.TrimSpace(args.PullRequest)))
	}
}
