package client

import "regexp"

var slugPattern = regexp.MustCompile(`^[a-z0-9-]{3,39}$`)

var errInvalidSlug = &APIError{
	Code:    "invalid_slug",
	Message: "The slug must have 3 to 39 characters: a to z, 0 to 9 and a hyphen.",
}

// ValidSlug reports whether s has the shape of an organization slug.
func ValidSlug(s string) bool {
	return slugPattern.MatchString(s)
}
