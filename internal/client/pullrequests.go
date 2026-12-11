package client

import (
	"context"
	"net/http"
	"net/url"
)

// MaxPullRequestCursorLength is the largest length of a pull request cursor that the API accepts.
const MaxPullRequestCursorLength = 200

var (
	errInvalidPullRequest = inputError("invalid_pull_request", "The pull request must be the id of a pull request, in the UUID format.")
	errCursorTooLong      = inputError("invalid_cursor", "The cursor must be the value of the field next of a page.")
)

// PullRequestFilter is the optional repository filter and cursor of a pull request list.
type PullRequestFilter struct {
	Repository string
	Cursor     string
}

// ListPullRequests calls the operation listPullRequests and returns the body of the answer.
func (c *Client) ListPullRequests(ctx context.Context, slug string, filter PullRequestFilter) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	query, err := filter.values()
	if err != nil {
		return nil, err
	}
	return c.send(ctx, request{method: http.MethodGet, path: pullRequestsPath(slug), query: query})
}

// GetPullRequest calls the operation getPullRequest and returns the body of the answer.
func (c *Client) GetPullRequest(ctx context.Context, slug, id string) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	if !uuidPattern.MatchString(id) {
		return nil, errInvalidPullRequest
	}
	return c.get(ctx, pullRequestsPath(slug)+"/"+id)
}

func (f PullRequestFilter) values() (url.Values, error) {
	query := url.Values{}
	if f.Repository != "" {
		if !uuidPattern.MatchString(f.Repository) {
			return nil, errInvalidRepository
		}
		query.Set("repository", f.Repository)
	}
	if len([]rune(f.Cursor)) > MaxPullRequestCursorLength {
		return nil, errCursorTooLong
	}
	if f.Cursor != "" {
		query.Set("after", f.Cursor)
	}
	return query, nil
}

func pullRequestsPath(slug string) string {
	return "/api/orgs/" + url.PathEscape(slug) + "/pull-requests"
}
