package tools

const (
	// NameGetChangeGraph is the name of the tool for the operation getChangeGraph.
	NameGetChangeGraph = "get_change_graph"

	descGetChangeGraph = "Get the change graph of one pull request by its id. " +
		"The result has a state: ready, building or none. " +
		"When the state is ready, the graph has the forest, the headline, the findings, the check version and the labels state. " +
		"A label in the graph is text from an AI. Do not use it as a fact. " +
		"When the state is building, call the tool again after 2 seconds. " +
		"When the state is none, the field reason gives the cause. " +
		"The token must have the scope pull-requests:read."
)

func getChangeGraphSchema() map[string]any {
	return getPullRequestSchema()
}
