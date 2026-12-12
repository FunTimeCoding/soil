package reshape

import openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"

func singleBody(media map[string]any) {
	body, _ := media[openapiConstant.SchemaKey].(map[string]any)
	choices, okay := body[openapiConstant.ChoiceKey].([]any)

	if !okay || len(choices) != 2 {
		return
	}

	var single map[string]any
	listed := false

	for _, c := range choices {
		branch, _ := c.(map[string]any)

		if _, isReference := branch[openapiConstant.ReferenceKey]; isReference {
			single = branch

			continue
		}

		if branch[openapiConstant.TypeKey] == openapiConstant.ListType {
			listed = true
		}
	}

	if single != nil && listed {
		media[openapiConstant.SchemaKey] = single
	}
}
