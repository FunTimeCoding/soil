package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/constant"
)

func fix(schema map[string]any) {
	components, _ := schema[openapiConstant.ComponentsKey].(map[string]any)
	schemas, _ := components[openapiConstant.SchemasKey].(map[string]any)

	for _, s := range schemas {
		if object, okay := s.(map[string]any); okay {
			fixObject(object)
		}
	}

	for name, required := range constant.Required {
		if object, okay := schemas[name].(map[string]any); okay {
			object[openapiConstant.RequiredKey] = required
		}
	}
}
