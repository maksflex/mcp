package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
)

const (
	// HeaderIdempotencyKey is the request header that makes a change safe to repeat.
	HeaderIdempotencyKey = "Idempotency-Key"
	// MaxSearchLength is the largest length of the search text that the API accepts.
	MaxSearchLength = 100
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

var (
	errInvalidRepository = inputError("invalid_repository", "The repository must be the id of a repository, in the UUID format.")
	errInvalidCursor     = inputError("invalid_cursor", "The cursor must be the value of the field next of a page.")
	errInvalidSearch     = inputError("invalid_search", "The search text must have "+strconv.Itoa(MaxSearchLength)+" characters at most.")
	errEmptyChange       = inputError("invalid_change", "Set the input tracked, the input shadow or both.")
)

// RepositoryFilter is the optional filter and cursor of a repository list.
type RepositoryFilter struct {
	Search  string
	Tracked *bool
	Cursor  string
}

// RepositoryChange is the change of one repository. Nil fields stay as they are.
type RepositoryChange struct {
	Tracked *bool `json:"tracked,omitempty"`
	Shadow  *bool `json:"shadow,omitempty"`
}

func inputError(code, message string) *APIError {
	return &APIError{Code: code, Message: message}
}

// ListRepositories calls the operation listRepositories and returns the body of the answer.
func (c *Client) ListRepositories(ctx context.Context, slug string, filter RepositoryFilter) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	query, err := filter.values()
	if err != nil {
		return nil, err
	}
	return c.send(ctx, request{method: http.MethodGet, path: repositoriesPath(slug), query: query})
}

// ChangeRepository calls the operation changeRepository with one Idempotency-Key for all attempts.
func (c *Client) ChangeRepository(ctx context.Context, slug, id string, change RepositoryChange) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	if !uuidPattern.MatchString(id) {
		return nil, errInvalidRepository
	}
	if change.Tracked == nil && change.Shadow == nil {
		return nil, errEmptyChange
	}
	body, err := json.Marshal(change)
	if err != nil {
		return nil, errRequestInvalid
	}
	return c.send(ctx, request{
		method: http.MethodPatch,
		path:   repositoriesPath(slug) + "/" + id,
		body:   body,
		key:    c.opts.NewKey(),
	})
}

func (f RepositoryFilter) values() (url.Values, error) {
	query := url.Values{}
	if len([]rune(f.Search)) > MaxSearchLength {
		return nil, errInvalidSearch
	}
	if f.Search != "" {
		query.Set("q", f.Search)
	}
	if f.Tracked != nil {
		query.Set("tracked", strconv.FormatBool(*f.Tracked))
	}
	if f.Cursor == "" {
		return query, nil
	}
	if !uuidPattern.MatchString(f.Cursor) {
		return nil, errInvalidCursor
	}
	query.Set("after", f.Cursor)
	return query, nil
}

func repositoriesPath(slug string) string {
	return "/api/orgs/" + url.PathEscape(slug) + "/repositories"
}
