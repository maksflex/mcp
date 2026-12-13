package tools

const (
	// NameGetPullRequestChecks is the name of the tool for the operation getPullRequestChecks.
	NameGetPullRequestChecks = "get_pull_request_checks"
	// NameListReviewThreads is the name of the tool for the operation listReviewThreads.
	NameListReviewThreads = "list_review_threads"

	descGetPullRequestChecks = "Get the CI results of the head commit of one pull request. " +
		"The result has the check runs and the commit statuses, with their state and their GitHub link. " +
		"When state is permission_missing, an owner of the GitHub account must accept the new permissions of the MaksFlex app. " +
		"The token must have the scope pull-requests:read."
	descListReviewThreads = "Get the GitHub review threads and the submitted reviews of one pull request. " +
		"Each thread has its file, its line, its side and its comments. " +
		"The result has no pending review. " +
		"The token must have the scope pull-requests:read."
)
