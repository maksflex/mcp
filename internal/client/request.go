package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"io"
	"net/http"
	"net/url"
)

type request struct {
	method string
	path   string
	query  url.Values
	body   []byte
	key    string
}

func (r request) build(ctx context.Context, opts Options) (*http.Request, error) {
	target := opts.BaseURL + r.path
	if len(r.query) > 0 {
		target += "?" + r.query.Encode()
	}
	var body io.Reader
	if r.body != nil {
		body = bytes.NewReader(r.body)
	}
	req, err := http.NewRequestWithContext(ctx, r.method, target, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+opts.Token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", opts.UserAgent)
	if r.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if r.key != "" {
		req.Header.Set(HeaderIdempotencyKey, r.key)
	}
	return req, nil
}

func newIdempotencyKey() string {
	return rand.Text()
}
