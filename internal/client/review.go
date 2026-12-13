package client

import (
	"context"
	"net/http"
)

// GetPullRequestChecks calls the operation getPullRequestChecks and returns the body of the answer.
func (c *Client) GetPullRequestChecks(ctx context.Context, slug, id string) ([]byte, error) {
	return c.getPullRequestPart(ctx, slug, id, "/checks")
}

// ListReviewThreads calls the operation listReviewThreads and returns the body of the answer.
func (c *Client) ListReviewThreads(ctx context.Context, slug, id string) ([]byte, error) {
	return c.getPullRequestPart(ctx, slug, id, "/review-threads")
}

func (c *Client) getPullRequestPart(ctx context.Context, slug, id, suffix string) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	if !uuidPattern.MatchString(id) {
		return nil, errInvalidPullRequest
	}
	return c.send(ctx, request{method: http.MethodGet, path: pullRequestsPath(slug) + "/" + id + suffix})
}
