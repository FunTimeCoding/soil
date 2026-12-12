package reshape

import openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"

func subset(schema map[string]any) {
	paths, _ := schema[openapiConstant.PathsKey].(map[string]any)

	for path := range paths {
		if !kept(path) {
			delete(paths, path)
		}
	}
}
