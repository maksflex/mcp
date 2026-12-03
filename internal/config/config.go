// Package config reads the settings of the server from the environment.
package config

import (
	"fmt"
	"net/url"
	"strings"
)

const (
	// EnvToken is the name of the variable that holds the agent token.
	EnvToken = "MAKSFLEX_TOKEN"
	// EnvAPIURL is the name of the variable that holds the API base URL.
	EnvAPIURL = "MAKSFLEX_API_URL"
	// DefaultAPIURL is the API base URL when EnvAPIURL is not set.
	DefaultAPIURL = "https://app.maksflex.com"
	// ExitCodeConfig is the exit code of the process for a wrong configuration.
	ExitCodeConfig = 2
)

// Error is a configuration error. Its text is safe to show to a user.
type Error struct {
	Message string
}

// Error returns the message.
func (e *Error) Error() string { return e.Message }

// ErrNoToken means that MAKSFLEX_TOKEN is empty.
var ErrNoToken = &Error{Message: "Set MAKSFLEX_TOKEN to an agent token."}

// Config holds the validated settings.
type Config struct {
	Token  string
	APIURL string
}

var plainHTTPHosts = map[string]bool{
	"localhost": true,
	"127.0.0.1": true,
	"::1":       true,
}

// Load reads and validates the settings with the given lookup function.
func Load(getenv func(string) string) (Config, error) {
	token := strings.TrimSpace(getenv(EnvToken))
	if token == "" {
		return Config{}, ErrNoToken
	}
	raw := strings.TrimSpace(getenv(EnvAPIURL))
	if raw == "" {
		raw = DefaultAPIURL
	}
	apiURL, err := validateAPIURL(raw)
	if err != nil {
		return Config{}, err
	}
	return Config{Token: token, APIURL: apiURL}, nil
}

func validateAPIURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return "", &Error{Message: fmt.Sprintf("%s must be a full URL, for example %s.", EnvAPIURL, DefaultAPIURL)}
	}
	if u.User != nil {
		return "", &Error{Message: fmt.Sprintf("%s must not contain a user name or a password.", EnvAPIURL)}
	}
	if u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", &Error{Message: fmt.Sprintf("%s must not contain a query or a fragment.", EnvAPIURL)}
	}
	if !schemeAllowed(u) {
		return "", &Error{Message: fmt.Sprintf("%s must use HTTPS. Plain HTTP works only for localhost.", EnvAPIURL)}
	}
	return strings.TrimRight(u.String(), "/"), nil
}

func schemeAllowed(u *url.URL) bool {
	switch u.Scheme {
	case "https":
		return true
	case "http":
		return plainHTTPHosts[strings.ToLower(u.Hostname())]
	}
	return false
}
