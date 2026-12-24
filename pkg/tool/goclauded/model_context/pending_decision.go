package model_context

import (
	"github.com/funtimecoding/soil/pkg/tool/goclauded/constant"
	"github.com/funtimecoding/soil/pkg/tool/goclauded/store/decision"
)

func pendingDecision(d *decision.Decision) map[string]any {
	result := map[string]any{
		"identifier":         d.Identifier,
		constant.PromptField: d.Prompt,
		"state":              d.State,
	}

	if d.Input != "" {
		result[constant.InputField] = d.Input
		result[constant.InputKindField] = d.InputKind
	}

	var replies []string

	for _, v := range d.Turns {
		if v.Author == constant.AuthorUser {
			replies = append(replies, v.Content)
		}
	}

	if replies != nil {
		result["replies"] = replies
	}

	return result
}
