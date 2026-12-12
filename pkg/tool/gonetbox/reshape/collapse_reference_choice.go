package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"maps"
)

func collapseReferenceChoice(node map[string]any) {
	choices, okay := node[openapiConstant.ChoiceKey].([]any)

	if !okay || len(choices) != 2 {
		return
	}

	var number map[string]any
	referenced := false

	for _, c := range choices {
		branch, isObject := c.(map[string]any)

		if !isObject {
			return
		}

		if branch[openapiConstant.TypeKey] == openapiConstant.NumberType {
			number = branch

			continue
		}

		if len(references(branch)) > 0 {
			referenced = true
		}
	}

	if number == nil || !referenced {
		return
	}

	delete(node, openapiConstant.ChoiceKey)
	maps.Copy(node, number)
}
