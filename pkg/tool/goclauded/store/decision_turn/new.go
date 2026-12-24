package decision_turn

import "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"

func New(
	decisionIdentifier uint,
	author constant.Author,
	content string,
) *Turn {
	return &Turn{
		DecisionIdentifier: decisionIdentifier,
		Author:             author,
		Content:            content,
	}
}
