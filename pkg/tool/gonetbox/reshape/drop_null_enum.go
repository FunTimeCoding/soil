package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"slices"
)

func dropNullEnum(object map[string]any) {
	if choices, okay := object[openapiConstant.EnumKey].([]any); okay {
		object[openapiConstant.EnumKey] = slices.DeleteFunc(
			choices,
			func(c any) bool { return c == nil },
		)
	}
}
