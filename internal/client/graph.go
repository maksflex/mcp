package client

import (
	"context"
	"net/http"
)

// GetChangeGraph calls the operation getChangeGraph and returns the body of the answer.
func (c *Client) GetChangeGraph(ctx context.Context, slug, id string) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	if !uuidPattern.MatchString(id) {
		return nil, errInvalidPullRequest
	}
	return c.send(ctx, request{method: http.MethodGet, path: pullRequestsPath(slug) + "/" + id + "/graph"})
}
