package client

import "context"

// GetDependencyUpdates calls the operation getDependencyUpdates and returns the body of the answer.
func (c *Client) GetDependencyUpdates(ctx context.Context, slug, id string) ([]byte, error) {
	return c.getPullRequestPart(ctx, slug, id, "/dependencies")
}
