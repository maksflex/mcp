package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"

	"github.com/maksflex/mcp/internal/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type listRepositoriesArgs struct {
	Organization string `json:"organization"`
	Search       string `json:"search"`
	Tracked      *bool  `json:"tracked"`
	Cursor       string `json:"cursor"`
}

type setTrackingArgs struct {
	Organization string `json:"organization"`
	Repository   string `json:"repository"`
	Tracked      *bool  `json:"tracked"`
	Shadow       *bool  `json:"shadow"`
}

func listRepositoriesHandler(reader Reader) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args listRepositoriesArgs
		if err := decodeArgs(req.Params.Arguments, &args); err != nil {
			return errorResult(err), nil
		}
		slug := strings.TrimSpace(args.Organization)
		if slug == "" {
			return errorResult(errInvalidInput), nil
		}
		filter := client.RepositoryFilter{Search: args.Search, Tracked: args.Tracked, Cursor: args.Cursor}
		return toResult(reader.ListRepositories(ctx, slug, filter))
	}
}

func setTrackingHandler(writer Writer) mcp.ToolHandler {
	return func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		var args setTrackingArgs
		if err := decodeArgs(req.Params.Arguments, &args); err != nil {
			return errorResult(err), nil
		}
		slug := strings.TrimSpace(args.Organization)
		if slug == "" {
			return errorResult(errInvalidInput), nil
		}
		change := client.RepositoryChange{Tracked: args.Tracked, Shadow: args.Shadow}
		return toResult(writer.ChangeRepository(ctx, slug, strings.TrimSpace(args.Repository), change))
	}
}

func decodeArgs(raw json.RawMessage, dst any) error {
	if len(raw) == 0 {
		return nil
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return errInvalidArgs
	}
	return nil
}
