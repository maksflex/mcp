package tools

import "errors"

var (
	errInvalidInput = errors.New("invalid_input: the input organization must be the slug of an organization")
	errInvalidBody  = errors.New("invalid_response: the API did not return JSON")
)
