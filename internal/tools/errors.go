package tools

import (
	"errors"
	"net/http"

	"github.com/maksflex/mcp/internal/client"
)

var (
	errInvalidInput = errors.New("invalid_input: the input organization must be the slug of an organization")
	errInvalidBody  = errors.New("invalid_response: the API did not return JSON")
	errInvalidArgs  = errors.New("invalid_input: an input has an unknown name or a wrong type. See the schema of the tool")
)

var conflictTexts = map[string]string{
	"tracked_limit_reached": "The organization has the most tracked repositories that its plan allows. " +
		"Stop the tracking of another repository, then try again.",
	"repository_removed": "The repository left the GitHub installation. MaksFlex cannot track it.",
}

func errorText(err error) string {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
		return err.Error()
	}
	text, ok := conflictTexts[apiErr.Code]
	if !ok {
		return err.Error()
	}
	return apiErr.Code + ": " + text
}
