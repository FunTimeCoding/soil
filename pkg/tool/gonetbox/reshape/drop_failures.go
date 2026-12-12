package reshape

import (
	openapiConstant "github.com/funtimecoding/soil/pkg/openapi/constant"
	"strings"
)

func dropFailures(schema map[string]any) {
	paths, _ := schema[openapiConstant.PathsKey].(map[string]any)

	for _, p := range paths {
		operations, _ := p.(map[string]any)

		for _, o := range operations {
			operation, _ := o.(map[string]any)
			responses, _ := operation[openapiConstant.ResponsesKey].(map[string]any)

			for code := range responses {
				if !strings.HasPrefix(code, openapiConstant.SuccessPrefix) {
					delete(responses, code)
				}
			}
		}
	}
}
