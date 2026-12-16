package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/constant"
)

func dropNullChoice(property map[string]any) {
	dropNullEnum(property)
	inner, _ := property[openapiConstant.PropertiesKey].(map[string]any)

	if value, okay := inner[constant.ValueKey].(map[string]any); okay {
		dropNullEnum(value)
	}
}
