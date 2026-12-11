package tools

import "github.com/maksflex/mcp/internal/client"

const (
	// NameListPullRequests is the name of the tool for the operation listPullRequests.
	NameListPullRequests = "list_pull_requests"
	// NameGetPullRequest is the name of the tool for the operation getPullRequest.
	NameGetPullRequest = "get_pull_request"
	// InputPullRequest is the name of the input with the id of a pull request.
	InputPullRequest = "pull_request"

	descListPullRequests = "Get the open pull requests of the tracked repositories of one organization by its slug. " +
		"The pull request with the newest change on GitHub comes first. " +
		"A page has 50 pull requests or fewer. " +
		"To get the next page, send the next value as the cursor. " +
		"The token must have the scope pull-requests:read."
	descGetPullRequest = "Get one pull request by its id, with its files and its code changes. " +
		"A large pull request gives a large result. " +
		"When code.status is loading, MaksFlex reads the code from GitHub. " +
		"Call the tool again after 5 seconds. " +
		"The token must have the scope pull-requests:read."

	descPullRequestRepositoryInput = "The id of one repository from list_repositories. Optional. " +
		"Without it, the tool gets the pull requests of all tracked repositories."
	descPullRequestCursorInput = "The next value of the previous page. Optional."
	descPullRequestInput       = "The id of the pull request from list_pull_requests."
)

func listPullRequestsSchema() map[string]any {
	return objectSchema(map[string]any{
		InputOrganization: stringProp(DescOrganizationInput),
		InputRepository:   stringProp(descPullRequestRepositoryInput),
		InputCursor:       withMaxLength(stringProp(descPullRequestCursorInput), client.MaxPullRequestCursorLength),
	}, []string{InputOrganization})
}

func getPullRequestSchema() map[string]any {
	return objectSchema(map[string]any{
		InputOrganization: stringProp(DescOrganizationInput),
		InputPullRequest:  stringProp(descPullRequestInput),
	}, []string{InputOrganization, InputPullRequest})
}
