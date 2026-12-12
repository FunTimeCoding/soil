package reshape

import openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"

func prune(schema map[string]any) {
	components, _ := schema[openapiConstant.ComponentsKey].(map[string]any)
	schemas, _ := components[openapiConstant.SchemasKey].(map[string]any)
	reached := map[string]bool{}
	pending := references(schema[openapiConstant.PathsKey])

	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]

		if reached[name] {
			continue
		}

		reached[name] = true
		pending = append(pending, references(schemas[name])...)
	}

	for name := range schemas {
		if !reached[name] {
			delete(schemas, name)
		}
	}
}
