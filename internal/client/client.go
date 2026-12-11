// Package client is a small client for the operations of the MaksFlex API that the tools use.
package client

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const (
	// RequestTimeout is the time limit of one HTTP attempt.
	RequestTimeout = 10 * time.Second
	// MaxBodyBytes is the largest answer body that the client accepts. A larger answer is an error.
	// The answer of getPullRequest can be larger than 4 MiB.
	MaxBodyBytes = 16 << 20
)

// Doer sends an HTTP request. The type *http.Client implements it.
type Doer interface {
	Do(req *http.Request) (*http.Response, error)
}

// Options sets up a Client. Doer and Sleep have defaults for production use.
type Options struct {
	BaseURL   string
	Token     string
	UserAgent string
	Doer      Doer
	Sleep     func(ctx context.Context, d time.Duration) error
	NewKey    func() string
}

// Client calls the operations of the API with an agent token.
type Client struct {
	opts Options
}

// New makes a Client and fills the defaults of the options.
func New(opts Options) *Client {
	if opts.Doer == nil {
		opts.Doer = &http.Client{CheckRedirect: refuseRedirect}
	}
	if opts.Sleep == nil {
		opts.Sleep = sleep
	}
	if opts.NewKey == nil {
		opts.NewKey = newIdempotencyKey
	}
	return &Client{opts: opts}
}

// ListOrgs calls the operation listOrgs and returns the body of the answer.
func (c *Client) ListOrgs(ctx context.Context) ([]byte, error) {
	return c.get(ctx, "/api/orgs")
}

// OpenOrg calls the operation openOrg and returns the body of the answer.
func (c *Client) OpenOrg(ctx context.Context, slug string) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	return c.get(ctx, "/api/orgs/"+url.PathEscape(slug))
}

// ListMembers calls the operation listMembers and returns the body of the answer.
func (c *Client) ListMembers(ctx context.Context, slug string) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	return c.get(ctx, "/api/orgs/"+url.PathEscape(slug)+"/members")
}

// ListConnections calls the operation listConnections and returns the body of the answer.
func (c *Client) ListConnections(ctx context.Context, slug string) ([]byte, error) {
	if !ValidSlug(slug) {
		return nil, errInvalidSlug
	}
	return c.get(ctx, "/api/orgs/"+url.PathEscape(slug)+"/connections")
}

func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	return c.send(ctx, request{method: http.MethodGet, path: path})
}

func (c *Client) send(ctx context.Context, r request) ([]byte, error) {
	for retry := 0; ; retry++ {
		body, err := c.attempt(ctx, r)
		if err == nil || retry >= MaxRetries || ctx.Err() != nil || !retryable(err) {
			return body, err
		}
		if err := c.opts.Sleep(ctx, backoff(retry)); err != nil {
			return nil, err
		}
	}
}

func (c *Client) attempt(ctx context.Context, r request) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, RequestTimeout)
	defer cancel()
	req, err := r.build(ctx, c.opts)
	if err != nil {
		return nil, errRequestInvalid
	}
	resp, err := c.opts.Doer.Do(req)
	if err != nil {
		return nil, errNetwork
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBodyBytes+1))
	if err != nil {
		return nil, errBodyRead
	}
	if resp.StatusCode != http.StatusOK {
		return nil, newAPIError(resp, body)
	}
	if len(body) > MaxBodyBytes {
		return nil, errBodyTooLarge
	}
	return body, nil
}

var (
	errRequestInvalid = errors.New("request_failed: the request is not valid")
	errNetwork        = errors.New("request_failed: the API did not answer in time or the network failed")
	errBodyRead       = errors.New("request_failed: the answer of the API was cut")
	errBodyTooLarge   = errors.New("response_too_large: the answer of the API is larger than " +
		strconv.Itoa(MaxBodyBytes>>20) + " MiB")
)
