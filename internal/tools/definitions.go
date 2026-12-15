// Package tools defines the MCP tools and connects them to the API.
package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

const (
	// NameListOrganizations is the name of the tool for the operation listOrgs.
	NameListOrganizations = "list_organizations"
	// NameGetOrganization is the name of the tool for the operation openOrg.
	NameGetOrganization = "get_organization"
	// NameListMembers is the name of the tool for the operation listMembers.
	NameListMembers = "list_members"
	// NameListConnections is the name of the tool for the operation listConnections.
	NameListConnections = "list_connections"
	// NameListRepositories is the name of the tool for the operation listRepositories.
	NameListRepositories = "list_repositories"
	// NameSetRepositoryTracking is the name of the tool for the operation changeRepository.
	NameSetRepositoryTracking = "set_repository_tracking"

	// InputOrganization is the name of the input that holds the slug.
	InputOrganization = "organization"
	// DescOrganizationInput is the description of the input organization.
	DescOrganizationInput = "The slug of the organization, for example acme."

	descListOrganizations = "Get the organization of the agent token. " +
		"The result shows the slug, the name and the role of the token creator. " +
		"Use the slug in the other tools."
	descGetOrganization = "Get one organization by its slug. " +
		"The result shows the slug, the name, the kind and the role of the token creator. " +
		"The token must have the scope org:read."
	descListMembers = "Get the members of one organization by its slug. " +
		"The result shows the name, the role and the join date of each member. " +
		"The token must have the scope members:read."
	descListConnections = "Get the GitHub connections of one organization by its slug. " +
		"The result shows the account name, the account type and the status of each connection. " +
		"The token must have the scope connections:read."
)

// Definitions returns all tools with their descriptions and schemas.
func Definitions() []*mcp.Tool {
	return []*mcp.Tool{
		readTool(NameListOrganizations, descListOrganizations, noInputSchema()),
		readTool(NameGetOrganization, descGetOrganization, slugInputSchema()),
		readTool(NameListMembers, descListMembers, slugInputSchema()),
		readTool(NameListConnections, descListConnections, slugInputSchema()),
		readTool(NameListRepositories, descListRepositories, listRepositoriesSchema()),
		writeTool(NameSetRepositoryTracking, descSetRepositoryTracking, setTrackingSchema()),
		readTool(NameListPullRequests, descListPullRequests, listPullRequestsSchema()),
		readTool(NameGetPullRequest, descGetPullRequest, getPullRequestSchema()),
		readTool(NameGetChangeGraph, descGetChangeGraph, getChangeGraphSchema()),
		readTool(NameGetPullRequestChecks, descGetPullRequestChecks, getPullRequestSchema()),
		readTool(NameListReviewThreads, descListReviewThreads, getPullRequestSchema()),
		readTool(NameGetDependencyUpdates, descGetDependencyUpdates, getDependencyUpdatesSchema()),
	}
}

func readTool(name, description string, schema map[string]any) *mcp.Tool {
	return &mcp.Tool{
		Name:        name,
		Description: description,
		InputSchema: schema,
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true},
	}
}

func noInputSchema() map[string]any {
	return map[string]any{
		"type":                 "object",
		"additionalProperties": false,
	}
}

func slugInputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			InputOrganization: map[string]any{
				"type":        "string",
				"description": DescOrganizationInput,
			},
		},
		"required":             []string{InputOrganization},
		"additionalProperties": false,
	}
}
