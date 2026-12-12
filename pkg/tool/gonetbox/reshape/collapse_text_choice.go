package reshape

import openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"

func collapseTextChoice(property map[string]any) {
	choices, okay := property[openapiConstant.ChoiceKey].([]any)

	if !okay || len(choices) == 0 {
		return
	}

	for _, c := range choices {
		branch, isObject := c.(map[string]any)

		if !isObject || branch[openapiConstant.TypeKey] != openapiConstant.TextType {
			return
		}
	}

	delete(property, openapiConstant.ChoiceKey)
	property[openapiConstant.TypeKey] = openapiConstant.TextType
}
