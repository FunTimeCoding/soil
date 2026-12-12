package reshape

import openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"

func singleBodies(schema map[string]any) {
	paths, _ := schema[openapiConstant.PathsKey].(map[string]any)

	for _, p := range paths {
		operations, _ := p.(map[string]any)

		for _, o := range operations {
			operation, _ := o.(map[string]any)
			body, _ := operation[openapiConstant.BodyKey].(map[string]any)
			content, _ := body[openapiConstant.ContentKey].(map[string]any)

			for _, m := range content {
				if media, okay := m.(map[string]any); okay {
					singleBody(media)
				}
			}
		}
	}
}
