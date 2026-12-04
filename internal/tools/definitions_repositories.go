package tools

import (
	"github.com/maksflex/mcp/internal/client"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// InputSearch is the name of the input with the search text.
	InputSearch = "search"
	// InputTracked is the name of the input with the tracked flag.
	InputTracked = "tracked"
	// InputShadow is the name of the input with the shadow flag.
	InputShadow = "shadow"
	// InputCursor is the name of the input with the cursor of a page.
	InputCursor = "cursor"
	// InputRepository is the name of the input with the id of a repository.
	InputRepository = "repository"

	descListRepositories = "Get the repositories of the GitHub connections of one organization by its slug. " +
		"The result shows the full name, the tracked flag, the shadow flag and the removed flag of each repository. " +
		"The result shows the number of tracked repositories and the limit. " +
		"A page has 100 repositories at most. " +
		"To get the next page, send the field next of the result as the input cursor. " +
		"The token must have the scope repositories:read."
	descSetRepositoryTracking = "Change the tracked flag, the shadow flag or both of one repository. " +
		"Only an owner or an admin of the organization can change a repository. " +
		"The result shows the repository after the change. " +
		"A free organization can track 5 repositories at most. " +
		"The token must have the scope repositories:write."

	descSearchInput     = "A part of the full name of the repository. Use 100 characters at most."
	descTrackedFilter   = "Set to true to get only tracked repositories. Set to false to get only repositories that are not tracked."
	descCursorInput     = "The value of the field next of the previous page."
	descRepositoryInput = "The id of the repository. Get the id from the tool list_repositories."
	descTrackedInput    = "Set to true to track the repository. Set to false to stop the tracking."
	descShadowInput     = "Set to true to put the repository in shadow mode. Set to false to leave shadow mode."
)

func writeTool(name, description string, schema map[string]any) *mcp.Tool {
	notDestructive := false
	return &mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
		Annotations: &mcp.ToolAnnotations{
			ReadOnlyHint:    false,
			DestructiveHint: &notDestructive,
			IdempotentHint:  true,
		},
	}
}

func listRepositoriesSchema() map[string]any {
	return objectSchema(map[string]any{
		InputOrganization: stringProp(DescOrganizationInput),
		InputSearch:       withMaxLength(stringProp(descSearchInput), client.MaxSearchLength),
		InputTracked:      boolProp(descTrackedFilter),
		InputCursor:       stringProp(descCursorInput),
	}, []string{InputOrganization})
}

func setTrackingSchema() map[string]any {
	schema := objectSchema(map[string]any{
		InputOrganization: stringProp(DescOrganizationInput),
		InputRepository:   stringProp(descRepositoryInput),
		InputTracked:      boolProp(descTrackedInput),
		InputShadow:       boolProp(descShadowInput),
	}, []string{InputOrganization, InputRepository})
	schema["anyOf"] = []map[string]any{
		{"required": []string{InputTracked}},
		{"required": []string{InputShadow}},
	}
	return schema
}

func objectSchema(props map[string]any, required []string) map[string]any {
	return map[string]any{
		"type":                 "object",
		"properties":           props,
		"required":             required,
		"additionalProperties": false,
	}
}

func stringProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func boolProp(description string) map[string]any {
	return map[string]any{"type": "boolean", "description": description}
}

func withMaxLength(prop map[string]any, n int) map[string]any {
	prop["maxLength"] = n
	return prop
}
