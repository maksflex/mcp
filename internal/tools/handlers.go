package tools

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/maksflex/mcp/internal/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Reader is the read access to the API that the tools need.
type Reader interface {
	ListOrgs(ctx context.Context) ([]byte, error)
	OpenOrg(ctx context.Context, slug string) ([]byte, error)
	ListMembers(ctx context.Context, slug string) ([]byte, error)
	ListConnections(ctx context.Context, slug string) ([]byte, error)
	ListRepositories(ctx context.Context, slug string, filter client.RepositoryFilter) ([]byte, error)
	ListPullRequests(ctx context.Context, slug string, filter client.PullRequestFilter) ([]byte, error)
	GetPullRequest(ctx context.Context, slug, id string) ([]byte, error)
	GetChangeGraph(ctx context.Context, slug, id string) ([]byte, error)
	GetPullRequestChecks(ctx context.Context, slug, id string) ([]byte, error)
	ListReviewThreads(ctx context.Context, slug, id string) ([]byte, error)
	GetDependencyUpdates(ctx context.Context, slug, id string) ([]byte, error)
}

// Writer is the write access to the API that the tools need.
type Writer interface {
	ChangeRepository(ctx context.Context, slug, id string, change client.RepositoryChange) ([]byte, error)
}

// API is the access to the API that all tools need.
type API interface {
	Reader
	Writer
}

// Register adds all tools to the server.
func Register(server *mcp.Server, api API) {
	reader := api
	defs := Definitions()
	server.AddTool(defs[0], func(ctx context.Context, _ *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		return toResult(reader.ListOrgs(ctx))
	})
	server.AddTool(defs[1], slugHandler(reader.OpenOrg))
	server.AddTool(defs[2], slugHandler(reader.ListMembers))
	server.AddTool(defs[3], slugHandler(reader.ListConnections))
	server.AddTool(defs[4], listRepositoriesHandler(reader))
	server.AddTool(defs[5], setTrackingHandler(api))
	server.AddTool(defs[6], listPullRequestsHandler(reader))
	server.AddTool(defs[7], pullRequestHandler(reader.GetPullRequest))
	server.AddTool(defs[8], pullRequestHandler(reader.GetChangeGraph))
	server.AddTool(defs[9], pullRequestHandler(reader.GetPullRequestChecks))
	server.AddTool(defs[10], pullRequestHandler(reader.ListReviewThreads))
	server.AddTool(defs[11], dependencyUpdatesHandler(reader.GetDependencyUpdates))
}

func slugHandler(call func(ctx context.Context, slug string) ([]byte, error)) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		slug, err := slugFrom(req.Params.Arguments)
		if err != nil {
			return errorResult(err), nil
		}
		return toResult(call(ctx, slug))
	}
}

func slugFrom(raw json.RawMessage) (string, error) {
	var args struct {
		Organization string `json:"organization"`
	}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &args); err != nil {
			return "", errInvalidInput
		}
	}
	slug := strings.TrimSpace(args.Organization)
	if slug == "" {
		return "", errInvalidInput
	}
	return slug, nil
}

func toResult(body []byte, err error) (*mcp.CallToolResult, error) {
	if err != nil {
		return errorResult(err), nil
	}
	if !json.Valid(body) {
		return errorResult(errInvalidBody), nil
	}
	return &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: string(body)}},
		StructuredContent: json.RawMessage(body),
	}, nil
}

func errorResult(err error) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: errorText(err)}},
	}
}
