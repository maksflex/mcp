package tools_test

import (
	"context"
	"testing"

	"github.com/maksflex/mcp/internal/client"
	"github.com/maksflex/mcp/internal/tools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeReader struct {
	body []byte
	err  error
	slug string
	op   string

	filter   client.RepositoryFilter
	prFilter client.PullRequestFilter
	repoID   string
	change   client.RepositoryChange
}

func (f *fakeReader) ListOrgs(context.Context) ([]byte, error) {
	f.op = "ListOrgs"
	return f.body, f.err
}

func (f *fakeReader) OpenOrg(_ context.Context, slug string) ([]byte, error) {
	f.op, f.slug = "OpenOrg", slug
	return f.body, f.err
}

func (f *fakeReader) ListMembers(_ context.Context, slug string) ([]byte, error) {
	f.op, f.slug = "ListMembers", slug
	return f.body, f.err
}

func (f *fakeReader) ListConnections(_ context.Context, slug string) ([]byte, error) {
	f.op, f.slug = "ListConnections", slug
	return f.body, f.err
}

func (f *fakeReader) ListRepositories(_ context.Context, slug string, filter client.RepositoryFilter) ([]byte, error) {
	f.op, f.slug, f.filter = "ListRepositories", slug, filter
	return f.body, f.err
}

func (f *fakeReader) ListPullRequests(_ context.Context, slug string, filter client.PullRequestFilter) ([]byte, error) {
	f.op, f.slug, f.prFilter = "ListPullRequests", slug, filter
	return f.body, f.err
}

func (f *fakeReader) GetPullRequest(_ context.Context, slug, id string) ([]byte, error) {
	f.op, f.slug, f.repoID = "GetPullRequest", slug, id
	return f.body, f.err
}

func (f *fakeReader) ChangeRepository(_ context.Context, slug, id string, change client.RepositoryChange) ([]byte, error) {
	f.op, f.slug, f.repoID, f.change = "ChangeRepository", slug, id, change
	return f.body, f.err
}

func connect(t *testing.T, reader tools.API) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "0"}, nil)
	tools.Register(server, reader)
	serverSide, clientSide := mcp.NewInMemoryTransports()
	ctx := context.Background()
	serverSession, err := server.Connect(ctx, serverSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "0"}, nil)
	session, err := client.Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}

func call(t *testing.T, session *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func textOf(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if len(res.Content) != 1 {
		t.Fatalf("content has %d items, want 1", len(res.Content))
	}
	text, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("content is %T, want text", res.Content[0])
	}
	return text.Text
}

func (f *fakeReader) GetChangeGraph(_ context.Context, slug, id string) ([]byte, error) {
	f.op, f.slug, f.repoID = "GetChangeGraph", slug, id
	return f.body, f.err
}

func (f *fakeReader) GetPullRequestChecks(_ context.Context, slug, id string) ([]byte, error) {
	f.op, f.slug, f.repoID = "GetPullRequestChecks", slug, id
	return f.body, f.err
}

func (f *fakeReader) ListReviewThreads(_ context.Context, slug, id string) ([]byte, error) {
	f.op, f.slug, f.repoID = "ListReviewThreads", slug, id
	return f.body, f.err
}

func (f *fakeReader) GetDependencyUpdates(_ context.Context, slug, id string) ([]byte, error) {
	f.op, f.slug, f.repoID = "GetDependencyUpdates", slug, id
	return f.body, f.err
}
